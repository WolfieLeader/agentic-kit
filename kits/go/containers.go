package kit

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// testcontainersPath is the module of testcontainers-go, the kit's pick for
// tests that need a database (picks.yaml, sql-tests).
const testcontainersPath = "github.com/testcontainers/testcontainers-go"

// digest ends an image reference pinned by digest.
var digest = regexp.MustCompile(`@sha256:[0-9a-f]{64}$`)

// reaperOff matches a setting that turns Ryuk, testcontainers' reaper, off.
// testcontainers-go v0.45.0 turns it off when TESTCONTAINERS_RYUK_DISABLED is
// exactly "true" (internal/config/config.go:165-167), or when ryuk.disabled
// in ~/.testcontainers.properties is 1, true, yes or on in any case
// (magiconair/properties v1.8.9, properties.go:213-216). A file of the
// repository can set either: a workflow, a script, a test, or a properties
// file a CI step copies.
var reaperOff = regexp.MustCompile(`TESTCONTAINERS_RYUK_DISABLED["']?[ \t]*[:=,][ \t]*["']?true\b|` +
	`ryuk\.disabled[ \t]*[=: \t][ \t]*["']?(?i:1|true|yes|on)\b`)

// containers checks the tests that start containers. Every image is pinned by
// digest, so each run tests the image the last one did, and nothing turns
// the reaper off, which removes a run's containers when its tests are killed.
func containers(r *step.Repo, packages []goPackage) ([]string, error) {
	var found []string

	for _, p := range packages {
		var parsed []*ast.File

		files := token.NewFileSet()

		for _, name := range slices.Concat(p.sources(), p.testFiles()) {
			rel := path.Join(p.Dir, name)

			source, err := r.ReadModule(rel)
			if err != nil {
				return nil, err
			}

			file, err := parser.ParseFile(files, rel, source, parser.SkipObjectResolution)
			if err != nil {
				return nil, fmt.Errorf("parse %s: %w", rel, err)
			}

			parsed = append(parsed, file)
		}

		constants := constants(parsed)

		for _, file := range parsed {
			found = append(found, images(file, files, constants)...)
		}
	}

	for _, name := range r.Files {
		if slices.Contains(strings.Split(name, "/"), "testdata") {
			continue
		}

		data, err := r.Read(name)
		if err != nil {
			return nil, err
		}

		for i, line := range strings.Split(string(data), "\n") {
			if reaperOff.MatchString(line) {
				found = append(found, fmt.Sprintf("%s:%d: it turns Ryuk off, and a run that is killed leaves its containers running: remove the setting", name, i+1))
			}
		}
	}

	return found, nil
}

// images returns the images a file starts that are not pinned by digest: the
// Image of a container request, the image of testcontainers.WithImage, and
// the image of testcontainers.Run or a module's Run.
func images(file *ast.File, files *token.FileSet, constants map[string]string) []string {
	modules := map[string]bool{}

	for _, spec := range file.Imports {
		path := strings.Trim(spec.Path.Value, `"`)
		if path == testcontainersPath || strings.HasPrefix(path, testcontainersPath+"/modules/") {
			modules[imported(file, path)] = true
		}
	}

	if len(modules) == 0 {
		return nil
	}

	root := imported(file, testcontainersPath)

	var found []string

	check := func(image ast.Expr) {
		pos := files.Position(image.Pos())

		switch value, known := constant(image, constants); {
		case !known:
			found = append(found, fmt.Sprintf("%s:%d: the image is not a string constant, so nothing can tell whether it is pinned: write it as name:tag@sha256:<digest>", pos.Filename, pos.Line))
		case !digest.MatchString(value):
			found = append(found, fmt.Sprintf("%s:%d: image %q is not pinned by digest, so two runs can test two images: write it as name:tag@sha256:<digest>", pos.Filename, pos.Line, value))
		}
	}

	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CompositeLit:
			if request(n.Type, root) {
				for _, elt := range n.Elts {
					if kv, isKV := elt.(*ast.KeyValueExpr); isKV && isIdentNamed(kv.Key, "Image") {
						check(kv.Value)
					}
				}
			}
		case *ast.CallExpr:
			sel, isSel := n.Fun.(*ast.SelectorExpr)
			if !isSel {
				return true
			}

			x, isIdent := sel.X.(*ast.Ident)

			switch {
			case !isIdent:
			case sel.Sel.Name == "WithImage" && x.Name == root && len(n.Args) == 1:
				check(n.Args[0])
			case sel.Sel.Name == "Run" && modules[x.Name] && len(n.Args) >= 2:
				check(n.Args[1])
			}
		}

		return true
	})

	return found
}

// request reports whether a composite literal's type is testcontainers'
// ContainerRequest, the struct with the Image field.
func request(typ ast.Expr, root string) bool {
	sel, isSel := typ.(*ast.SelectorExpr)

	return isSel && isIdentNamed(sel.X, root) && sel.Sel.Name == "ContainerRequest"
}

// isIdentNamed reports whether an expression is the name given.
func isIdentNamed(expr ast.Expr, name string) bool {
	ident, isIdent := expr.(*ast.Ident)

	return isIdent && name != "" && ident.Name == name
}

// constant returns the value of a string literal, or of a name the package
// declares with one.
func constant(expr ast.Expr, constants map[string]string) (string, bool) {
	switch e := expr.(type) {
	case *ast.BasicLit:
		value, err := strconv.Unquote(e.Value)

		return value, err == nil && e.Kind == token.STRING
	case *ast.Ident:
		value, known := constants[e.Name]

		return value, known
	default:
		return "", false
	}
}

// constants returns the names the files declare at their top with a string
// literal.
func constants(files []*ast.File) map[string]string {
	values := map[string]string{}

	for _, file := range files {
		for _, decl := range file.Decls {
			gen, isGen := decl.(*ast.GenDecl)
			if !isGen || gen.Tok != token.CONST && gen.Tok != token.VAR {
				continue
			}

			for _, spec := range gen.Specs {
				value, isValue := spec.(*ast.ValueSpec)
				if !isValue || len(value.Names) != len(value.Values) {
					continue
				}

				for i, ident := range value.Names {
					if lit, isLit := value.Values[i].(*ast.BasicLit); isLit && lit.Kind == token.STRING {
						values[ident.Name], _ = strconv.Unquote(lit.Value)
					}
				}
			}
		}
	}

	return values
}
