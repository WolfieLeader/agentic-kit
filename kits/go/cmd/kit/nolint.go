package main

import (
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"regexp"
	"slices"
	"strconv"
	"strings"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

var (
	// directive matches what golangci-lint v2.16.0 reads as a suppression,
	// after it trims slashes and spaces from the left of a line comment
	// (pkg/result/processors/nolint_filter.go).
	directive = regexp.MustCompile(`^nolint( |:|$)`)
	// exhaustiveDirective matches //exhaustive:ignore, which exhaustive honors
	// without going through nolintlint.
	exhaustiveDirective = regexp.MustCompile(`^exhaustive:ignore(\s|$)`)
	// reviveDirective matches revive's own disable directives (in // or /* */
	// comments), which revive honors without going through nolintlint.
	reviveDirective = regexp.MustCompile(`^revive:disable([:\s-]|$)`)
)

// inspectFile reads a Go file for refused suppression/compiler directives and
// for imports of local packages that golangci-lint skips because of their name.
//
// Refused directives cover:
//   - //nolint comments naming a guarded linter, every linter, or none;
//   - //nolint comments that golangci-lint stretches over nodes beginning on
//     the line below the comment group in its column;
//   - //exhaustive:ignore and revive:disable comments, which bypass nolintlint;
//   - //go:debug directives, which change runtime defaults that go.mod forbids;
//   - //line directives, after which golangci-lint drops what it finds.
func inspectFile(name string, source []byte, modulePath string) (comments, hidden []string) {
	files := token.NewFileSet()

	// golangci-lint reads no suppression from a file that does not parse.
	file, err := parser.ParseFile(files, name, source, parser.ParseComments)
	if err != nil {
		return nil, nil
	}

	// The last line of the nodes that begin at each place.
	type place struct{ line, column int }

	ends := map[place]int{}

	ast.Inspect(file, func(node ast.Node) bool {
		if node != nil {
			start := files.Position(node.Pos())
			at := place{start.Line, start.Column}
			ends[at] = max(ends[at], files.Position(node.End()).Line)
		}

		return true
	})

	for _, group := range file.Comments {
		start, last := files.Position(group.Pos()), files.Position(group.End()).Line
		below, stretched := ends[place{last + 1, start.Column}]

		for _, comment := range group.List {
			if msg := refuseComment(name, comment, files.Position(comment.Pos()), last, below, stretched); msg != "" {
				comments = append(comments, msg)
			}
		}
	}

	return comments, hiddenImports(name, file, files, modulePath)
}

// refuseComment returns why a comment is refused, or "".
func refuseComment(name string, comment *ast.Comment, at token.Position, last, below int, stretched bool) string {
	raw, line := comment.Text, at.Line
	if reviveDirective.MatchString(commentBody(raw)) {
		return fmt.Sprintf("%s:%d: revive:disable skips revive without a reason: use //nolint:revive // <reason> on its line, or an exception in %s",
			name, line, kit.ProjectFile)
	}

	// A line directive is a //line comment at the start of a line, or a
	// /*line comment anywhere (go/scanner). golangci-lint v2.16.0 drops the
	// findings it places outside a .go file (pkg/result/processors/invalid_issue.go).
	if strings.HasPrefix(raw, "/*line ") || strings.HasPrefix(raw, "//line ") && at.Column == 1 {
		return fmt.Sprintf("%s:%d: a line directive places the code below it in another file, and golangci-lint drops "+
			"the findings outside a .go file: remove it", name, line)
	}

	if !strings.HasPrefix(raw, "//") {
		return ""
	}

	if raw == "//go:debug" || strings.HasPrefix(raw, "//go:debug ") || strings.HasPrefix(raw, "//go:debug\t") {
		return fmt.Sprintf("%s:%d: //go:debug changes the Go runtime defaults, which go.mod forbids", name, line)
	}

	text := strings.TrimLeft(raw, "/ ")
	if exhaustiveDirective.MatchString(text) {
		return fmt.Sprintf("%s:%d: //exhaustive:ignore skips exhaustive without a reason: use //nolint:exhaustive // <reason> on its line, or an exception in %s",
			name, line, kit.ProjectFile)
	}

	if !directive.MatchString(text) {
		return ""
	}

	switch names := guarded(text); {
	case names != "":
		return fmt.Sprintf("%s:%d: //nolint names %s: write an exception in %s instead", name, line, names, kit.ProjectFile)
	case stretched:
		return fmt.Sprintf("%s:%d: //nolint also covers lines %d to %d, because what begins there is right below it: "+
			"put it at the end of the one line it is for, with nothing under it in its column", name, line, last+1, below)
	default:
		return ""
	}
}

// commentBody returns the trimmed interior of a // or /* */ comment.
func commentBody(raw string) string {
	if rest, ok := strings.CutPrefix(raw, "/*"); ok {
		return strings.TrimSpace(strings.TrimSuffix(rest, "*/"))
	}

	return strings.TrimLeft(raw, "/ ")
}

// hiddenImports reports imports of packages inside this module whose path
// contains a folder that the go command and golangci-lint skip in ./...
// (starting with _ or ., or named testdata). Code built via explicit import
// would otherwise compile and run without ever being linted.
func hiddenImports(name string, file *ast.File, files *token.FileSet, modulePath string) []string {
	if modulePath == "" {
		return nil
	}

	prefix := modulePath + "/"

	var found []string

	for _, spec := range file.Imports {
		imp, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}

		if rel, inside := strings.CutPrefix(imp, prefix); inside && unbuilt(rel) {
			line := files.Position(spec.Pos()).Line
			found = append(found, fmt.Sprintf("%s:%d: imports %s, which golangci-lint skips because of its name: "+
				"move the package out of a _, . or testdata folder", name, line, imp))
		}
	}

	return found
}

// header is what the lines above a file's package clause say about how the
// file is linted.
type header struct {
	// generated says the file carries the "Code generated" line, which is
	// how golangci-lint decides to skip it (exclusions.generated: strict).
	generated bool
	// constraints are the file's build constraints: its //go:build line, or
	// its // +build lines when it has none, as the go command reads them.
	constraints []constraint.Expr
}

// readHeader reads the header of a Go file. A file with no package clause is
// not Go the toolchain builds, and has an empty header.
func readHeader(name string, source []byte) header {
	file, err := parser.ParseFile(token.NewFileSet(), name, source, parser.PackageClauseOnly|parser.ParseComments)
	if err != nil {
		return header{}
	}

	var modern, old []constraint.Expr

	for _, group := range file.Comments {
		for _, comment := range group.List {
			if comment.Pos() > file.Package {
				break
			}

			expr, err := constraint.Parse(comment.Text)

			switch {
			case err != nil:
			case constraint.IsGoBuild(comment.Text):
				modern = append(modern, expr)
			default:
				old = append(old, expr)
			}
		}
	}

	if len(modern) > 0 {
		return header{generated: ast.IsGenerated(file), constraints: modern[:1]}
	}

	return header{generated: ast.IsGenerated(file), constraints: old}
}

// unlinted says why golangci-lint, run with the project's build tags, never
// lints the file, or returns "".
func (h header) unlinted(listed []string) string {
	for _, expr := range h.constraints {
		if why := kit.Unlinted(expr, listed); why != "" {
			return why
		}
	}

	return ""
}

// guarded returns what a suppression covers that it may not, or "". It takes
// the comment as golangci-lint reads it, without the slashes and spaces on
// its left.
func guarded(text string) string {
	list, specific := strings.CutPrefix(text, "nolint:")
	if !specific {
		return "no linter"
	}

	// Another comment may follow the directive.
	list, _, _ = strings.Cut(list, "//")

	var names []string

	for item := range strings.SplitSeq(list, ",") {
		switch name := strings.ToLower(strings.TrimSpace(item)); {
		case name == "all":
			return "every linter"
		case slices.Contains(kit.Guarded(), name):
			names = append(names, name)
		}
	}

	return strings.Join(names, ", ")
}
