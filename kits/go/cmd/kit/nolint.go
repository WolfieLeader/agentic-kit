package main

import (
	"fmt"
	"go/scanner"
	"go/token"
	"regexp"
	"slices"
	"strings"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

var (
	// directive matches what golangci-lint v2.15.0 reads as a suppression,
	// after it trims slashes and spaces from the left of a comment
	// (pkg/result/processors/nolint_filter.go).
	directive = regexp.MustCompile(`^nolint( |:|$)`)
	// generated matches the marker of a generated file, which the kit's
	// configurations do not lint.
	generated = regexp.MustCompile(`^// Code generated .* DO NOT EDIT\.$`)
)

// suppressions returns the //nolint comments of a Go file that go around the
// project file: one that names a guarded linter, and one that names every
// linter or none. nolintlint reports the last two, but a comment that names
// nolintlint would hide that report.
func suppressions(name string, source []byte) []string {
	var (
		scan     scanner.Scanner
		found    []string
		fileSet  = token.NewFileSet()
		file     = fileSet.AddFile(name, fileSet.Base(), len(source))
		inHeader = true
	)

	// A file that does not parse is the compiler's to report: no error handler.
	scan.Init(file, source, nil, scanner.ScanComments)

	for {
		pos, tok, text := scan.Scan()

		switch {
		case tok == token.EOF:
			return found
		case tok == token.PACKAGE:
			inHeader = false
		case tok == token.COMMENT && inHeader && generated.MatchString(text):
			return nil
		case tok == token.COMMENT:
			if names := guarded(text); names != "" {
				found = append(found, fmt.Sprintf("%s:%d: //nolint names %s", name, fileSet.Position(pos).Line, names))
			}
		}
	}
}

// guarded returns what a comment suppresses that it may not, or "". It reads
// the comment the way golangci-lint does.
func guarded(comment string) string {
	text := strings.TrimLeft(comment, "/ ")
	if !directive.MatchString(text) {
		return ""
	}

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
