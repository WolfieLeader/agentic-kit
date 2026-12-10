// Package pgxrowsaffected reports discarding the CommandTag or sql.Result
// returned by an UPDATE or DELETE query.
//
// In PostgreSQL, an UPDATE or DELETE matching zero rows succeeds with nil
// error. Discarding the result with `_, err := ...` hides missing-row bugs
// and stale-version race losses.
package pgxrowsaffected

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/WolfieLeader/agentic-kit/kits/go/analyzers/internal/typeutil"
)

// Analyzer reports discarded pgconn.CommandTag or sql.Result on UPDATE/DELETE writes.
var Analyzer = &analysis.Analyzer{
	Name:     "pgxrowsaffected",
	Doc:      "report discarding CommandTag or sql.Result on UPDATE/DELETE queries",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var writeMethodPrefixes = []string{
	"Update", "Delete", "Remove", "Revoke", "Archive",
}

func run(pass *analysis.Pass) (any, error) {
	return typeutil.RunInspect(pass, func(insp *inspector.Inspector) {
		insp.WithStack([]ast.Node{(*ast.File)(nil), (*ast.AssignStmt)(nil)}, func(n ast.Node, push bool, _ []ast.Node) bool {
			if !push {
				return false
			}

			if f, isFile := n.(*ast.File); isFile {
				return !typeutil.IsGenerated(f) && !typeutil.IsTestFile(pass, f)
			}

			if assign, isAssign := n.(*ast.AssignStmt); isAssign {
				checkAssign(pass, assign)
			}

			return true
		})
	})
}

func checkAssign(pass *analysis.Pass, assign *ast.AssignStmt) {
	if len(assign.Lhs) < 2 || len(assign.Rhs) != 1 {
		return
	}

	blank, ok := ast.Unparen(assign.Lhs[0]).(*ast.Ident)
	if !ok || blank.Name != "_" {
		return
	}

	call, ok := ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
	if !ok {
		return
	}

	resultKind := firstReturnResultKind(pass.TypesInfo, call)
	if resultKind != "" && isUpdateOrDeleteCall(pass.TypesInfo, call) {
		pass.Reportf(blank.Pos(), "discarding %s from UPDATE/DELETE; check RowsAffected() to detect 0-row writes", resultKind)
	}
}

func firstReturnResultKind(info *types.Info, call *ast.CallExpr) string {
	t := info.TypeOf(call)
	tuple, ok := t.(*types.Tuple)
	if !ok || tuple.Len() < 2 {
		return ""
	}

	first := tuple.At(0).Type()
	switch {
	case typeutil.IsNamedType(first, "database/sql", "Result"):
		return "sql.Result"
	case typeutil.IsNamedTypeSuffix(first, "pgconn", "CommandTag"):
		return "pgconn.CommandTag"
	default:
		return ""
	}
}

func isUpdateOrDeleteCall(info *types.Info, call *ast.CallExpr) bool {
	if fn := typeutil.CalleeFunc(info, call); fn != nil {
		if slices.ContainsFunc(writeMethodPrefixes, func(prefix string) bool {
			return strings.HasPrefix(fn.Name(), prefix)
		}) {
			return true
		}
	}

	for _, arg := range call.Args {
		tv, ok := info.Types[arg]
		if !ok || tv.Value == nil || tv.Value.Kind() != constant.String {
			continue
		}

		if startsWithUpdateOrDelete(constant.StringVal(tv.Value)) {
			return true
		}
	}

	return false
}

func startsWithUpdateOrDelete(sql string) bool {
	s := strings.TrimSpace(sql)
	for {
		switch {
		case strings.HasPrefix(s, "--"):
			_, rest, found := strings.Cut(s, "\n")
			if !found {
				return false
			}

			s = strings.TrimSpace(rest)
		case strings.HasPrefix(s, "/*"):
			_, rest, found := strings.Cut(s, "*/")
			if !found {
				return false
			}

			s = strings.TrimSpace(rest)
		default:
			upper := strings.ToUpper(s)

			return strings.HasPrefix(upper, "UPDATE ") || strings.HasPrefix(upper, "UPDATE\t") ||
				strings.HasPrefix(upper, "UPDATE\n") ||
				strings.HasPrefix(upper, "DELETE ") || strings.HasPrefix(upper, "DELETE\t") ||
				strings.HasPrefix(upper, "DELETE\n")
		}
	}
}
