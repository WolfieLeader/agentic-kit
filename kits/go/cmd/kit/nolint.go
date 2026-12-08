package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"slices"
	"strings"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

// directive matches what golangci-lint v2.15.0 reads as a suppression, after
// it trims slashes and spaces from the left of a comment
// (pkg/result/processors/nolint_filter.go).
var directive = regexp.MustCompile(`^nolint( |:|$)`)

// suppressions returns the //nolint comments of a Go file that the check
// refuses, each with what to do instead.
//
// One kind goes around the project file: it names a guarded linter, every
// linter or none. nolintlint reports the last two, but a comment that names
// nolintlint would hide that report.
//
// The other kind covers more than the lines it stands on. golangci-lint
// stretches a suppression over every node of the syntax tree that begins on
// the line below the comment group, in the group's column: a function under
// a comment above it, the file under one above the package clause, a closure
// that happens to begin under a comment at the end of a line, and the next
// import under an aligned one. This reads the file the way golangci-lint
// does, so it refuses exactly those.
func suppressions(name string, source []byte) []string {
	files := token.NewFileSet()

	// golangci-lint reads no suppression from a file that does not parse, and
	// does not lint a generated one.
	file, err := parser.ParseFile(files, name, source, parser.ParseComments)
	if err != nil || ast.IsGenerated(file) {
		return nil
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

	var found []string

	for _, group := range file.Comments {
		start, last := files.Position(group.Pos()), files.Position(group.End()).Line
		below, stretched := ends[place{last + 1, start.Column}]

		for _, comment := range group.List {
			text := strings.TrimLeft(comment.Text, "/ ")
			if !directive.MatchString(text) {
				continue
			}

			line := files.Position(comment.Pos()).Line

			switch names := guarded(text); {
			case names != "":
				found = append(found, fmt.Sprintf("%s:%d: //nolint names %s: write an exception in %s instead", name, line, names, kit.ProjectFile))
			case stretched:
				found = append(found, fmt.Sprintf("%s:%d: //nolint also covers lines %d to %d, because what begins there is right below it: "+
					"put it at the end of the one line it is for, with nothing under it in its column", name, line, last+1, below))
			}
		}
	}

	return found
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
