package kit

import (
	"fmt"
	"go/ast"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// goleakPath is the goroutine leak detector the kit picks (picks.yaml).
const goleakPath = "go.uber.org/goleak"

// leaks checks that a package that starts goroutines calls
// goleak.VerifyTestMain in a test file the unit lane builds, so a goroutine a
// test leaves running fails the package instead of piling up in production.
// A goroutine starts with a go statement, or with a Go method that takes one
// function, as sync.WaitGroup and errgroup.Group have. Generated files are
// the generator's.
func leaks(r *step.Repo, packages []goPackage) ([]string, error) {
	var found []string

	for _, p := range packages {
		start, err := startsGoroutine(r, p)
		if err != nil {
			return nil, err
		}

		if start == "" {
			continue
		}

		verified, err := verifiesLeaks(r, p)
		if err != nil {
			return nil, err
		}

		if !verified {
			found = append(found, fmt.Sprintf("%s: starts a goroutine, and no test file without a build tag calls goleak.VerifyTestMain: "+
				"add func TestMain(m *testing.M) { goleak.VerifyTestMain(m) } to one, beside a test of the package (%s)", start, goleakPath))
		}
	}

	return found, nil
}

// startsGoroutine returns where the package first starts a goroutine, or "".
func startsGoroutine(r *step.Repo, p goPackage) (string, error) {
	for _, name := range p.sources() {
		file, files, err := parseGo(r, p.Dir, name)
		if err != nil {
			return "", err
		}

		if ast.IsGenerated(file) {
			continue
		}

		var at ast.Node

		ast.Inspect(file, func(n ast.Node) bool {
			if at != nil {
				return false
			}

			switch n := n.(type) {
			case *ast.GoStmt:
				at = n
			case *ast.CallExpr:
				if sel, isSel := n.Fun.(*ast.SelectorExpr); isSel && sel.Sel.Name == "Go" && len(n.Args) == 1 && function(n.Args[0]) {
					at = n
				}
			}

			return at == nil
		})

		if at != nil {
			pos := files.Position(at.Pos())

			return fmt.Sprintf("%s:%d", pos.Filename, pos.Line), nil
		}
	}

	return "", nil
}

// function reports whether an argument can be a function: a function literal,
// a name, a selector or a call, and not a literal of another kind.
func function(arg ast.Expr) bool {
	switch arg.(type) {
	case *ast.FuncLit, *ast.Ident, *ast.SelectorExpr, *ast.CallExpr, *ast.IndexExpr:
		return true
	default:
		return false
	}
}

// verifiesLeaks reports whether a test file the unit lane builds calls
// goleak.VerifyTestMain.
func verifiesLeaks(r *step.Repo, p goPackage) (bool, error) {
	for _, name := range p.testFiles() {
		file, _, err := parseGo(r, p.Dir, name)
		if err != nil {
			return false, err
		}

		local := imported(file, goleakPath)
		if local == "" {
			continue
		}

		calls := false

		ast.Inspect(file, func(n ast.Node) bool {
			if sel, isSel := n.(*ast.SelectorExpr); isSel && sel.Sel.Name == "VerifyTestMain" {
				if x, isIdent := sel.X.(*ast.Ident); isIdent && x.Name == local {
					calls = true
				}
			}

			return !calls
		})

		if calls {
			return true, nil
		}
	}

	return false, nil
}
