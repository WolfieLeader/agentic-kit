// Package shutdown reports common graceful-shutdown bugs in Go services:
//
//  1. signal.Notify or signal.NotifyContext listing os.Interrupt / SIGINT
//     without SIGTERM (containers and orchestrators send SIGTERM).
//  2. (*http.Server).Shutdown called with context.Background() or context.TODO()
//     instead of a bounded context.WithTimeout.
//  3. (*http.Server).Close called outside tests in a function that does not
//     also drain with Shutdown.
package shutdown

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/WolfieLeader/agentic-kit/kits/go/analyzers/internal/typeutil"
)

// Analyzer reports graceful-shutdown defects in non-test Go code.
var Analyzer = &analysis.Analyzer{
	Name:     "shutdown",
	Doc:      "report signal handlers missing SIGTERM, unbounded http.Server.Shutdown, and hard http.Server.Close",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	return typeutil.RunInspect(pass, func(insp *inspector.Inspector) {
		nodes := []ast.Node{
			(*ast.File)(nil),
			(*ast.CallExpr)(nil),
		}

		insp.WithStack(nodes, func(n ast.Node, push bool, stack []ast.Node) bool {
			if !push {
				return false
			}

			if f, isFile := n.(*ast.File); isFile {
				return !typeutil.IsGenerated(f) && !typeutil.IsTestFile(pass, f)
			}

			call, isCall := n.(*ast.CallExpr)
			if !isCall {
				return true
			}

			fn := typeutil.CalleeFunc(pass.TypesInfo, call)
			if fn == nil {
				return true
			}

			switch {
			case typeutil.IsFunc(fn, "os/signal", "Notify") || typeutil.IsFunc(fn, "os/signal", "NotifyContext"):
				checkSignalNotify(pass, call)
			case typeutil.IsMethod(fn, "net/http", "Server", "Shutdown"):
				checkServerShutdown(pass, call)
			case typeutil.IsMethod(fn, "net/http", "Server", "Close"):
				checkServerClose(pass, call, stack)
			}

			return true
		})
	})
}

func checkSignalNotify(pass *analysis.Pass, call *ast.CallExpr) {
	// First arg is chan<- os.Signal (Notify) or context.Context (NotifyContext).
	if len(call.Args) <= 1 {
		return
	}

	var hasInt, hasTerm bool

	for _, arg := range call.Args[1:] {
		if isSignal(pass.TypesInfo, arg, "os", "Interrupt") ||
			isSignal(pass.TypesInfo, arg, "syscall", "SIGINT") ||
			isSignalSuffix(pass.TypesInfo, arg, "unix", "SIGINT") {
			hasInt = true
		}

		if isSignal(pass.TypesInfo, arg, "syscall", "SIGTERM") ||
			isSignalSuffix(pass.TypesInfo, arg, "unix", "SIGTERM") {
			hasTerm = true
		}
	}

	if hasInt && !hasTerm {
		pass.Reportf(call.Pos(), "signal handler listens for SIGINT/Interrupt without syscall.SIGTERM; containers send SIGTERM")
	}
}

func checkServerShutdown(pass *analysis.Pass, call *ast.CallExpr) {
	if len(call.Args) != 1 {
		return
	}

	argCall, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if !ok {
		return
	}

	if typeutil.IsContextRoot(pass.TypesInfo, argCall) {
		pass.Reportf(call.Args[0].Pos(), "http.Server.Shutdown called with unbounded context; pass a context.WithTimeout")
	}
}

func checkServerClose(pass *analysis.Pass, call *ast.CallExpr, stack []ast.Node) {
	// Allow Close() when the enclosing function also calls Shutdown() (e.g.
	// fallback hard-close after a timed-out graceful drain).
	enclosing := enclosingFunc(stack)
	if enclosing != nil && callsServerShutdown(pass.TypesInfo, enclosing) {
		return
	}

	pass.Reportf(call.Pos(), "http.Server.Close immediately terminates active connections; prefer Shutdown with a timeout")
}

func enclosingFunc(stack []ast.Node) ast.Node {
	for _, n := range slices.Backward(stack) {
		switch n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			return n
		}
	}

	return nil
}

func callsServerShutdown(info *types.Info, root ast.Node) bool {
	found := false

	ast.Inspect(root, func(n ast.Node) bool {
		if found {
			return false
		}

		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		if typeutil.IsMethod(typeutil.CalleeFunc(info, call), "net/http", "Server", "Shutdown") {
			found = true

			return false
		}

		return true
	})

	return found
}

func isSignal(info *types.Info, expr ast.Expr, pkgPath, name string) bool {
	sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}

	obj := info.Uses[sel.Sel]

	return obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == pkgPath
}

func isSignalSuffix(info *types.Info, expr ast.Expr, pkgSuffix, name string) bool {
	sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}

	obj := info.Uses[sel.Sel]
	if obj == nil || obj.Pkg() == nil {
		return false
	}

	p := obj.Pkg().Path()

	return p == pkgSuffix || slices.Contains([]string{"golang.org/x/sys/" + pkgSuffix}, p)
}
