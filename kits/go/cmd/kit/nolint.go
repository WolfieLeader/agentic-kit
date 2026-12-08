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
// project file: one that names a guarded linter, one that names every linter
// or none, and one on a line of its own. nolintlint reports the second kind,
// but a comment that names nolintlint would hide that report. The third kind
// is not for one line: golangci-lint stretches it over whatever starts on
// the next line, a whole function or, above the package clause, the file.
func suppressions(name string, source []byte) []string {
	var (
		scan     scanner.Scanner
		found    []string
		fileSet  = token.NewFileSet()
		file     = fileSet.AddFile(name, fileSet.Base(), len(source))
		inHeader = true
		codeLine int // the line of the last token that is not a comment
	)

	// A file that does not parse is the compiler's to report: no error handler.
	scan.Init(file, source, nil, scanner.ScanComments)

	for {
		pos, tok, text := scan.Scan()
		line := fileSet.Position(pos).Line

		switch {
		case tok == token.EOF:
			return found
		case tok == token.COMMENT && inHeader && generated.MatchString(text):
			return nil
		case tok != token.COMMENT:
			// The scanner ends a line of code with a semicolon of its own,
			// placed where a comment at the end of that line begins.
			inHeader = inHeader && tok != token.PACKAGE
			codeLine = line
		case !suppresses(text):
		case guarded(text) != "":
			found = append(found, fmt.Sprintf("%s:%d: //nolint names %s", name, line, guarded(text)))
		case codeLine != line:
			found = append(found, fmt.Sprintf("%s:%d: //nolint is on a line of its own", name, line))
		}
	}
}

// suppresses reports whether golangci-lint reads a comment as a suppression.
func suppresses(comment string) bool {
	return directive.MatchString(strings.TrimLeft(comment, "/ "))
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
