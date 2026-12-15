// Package jsonduration reports time.Duration struct fields with a json tag
// that lacks an explicit format option (e.g. format:nano or format:iso8601),
// in packages where a file imports encoding/json/v2.
//
// encoding/json/v2 has no default representation for time.Duration: without
// a format option, marshaling and unmarshaling fail at run time (Go 1.27.5
// src/encoding/json/v2/arshal_time.go:49-62 and 81-94). encoding/json (v1)
// sets FormatDurationAsNano (DefaultV1Flags, internal/jsonflags/flags.go:51-64)
// and writes nanoseconds, so there the field works and the message would be
// false. The gate is the package, not the file, because a struct is often
// declared in one file and marshaled in another.
package jsonduration

import (
	"go/ast"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/WolfieLeader/agentic-kit/kits/go/analyzers/internal/typeutil"
)

// Analyzer reports JSON-tagged time.Duration fields missing a format option.
var Analyzer = &analysis.Analyzer{
	Name:     "jsonduration",
	Doc:      "report time.Duration struct fields with a json tag missing a format: option in packages importing encoding/json/v2",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	return typeutil.RunInspect(pass, func(insp *inspector.Inspector) {
		if !slices.ContainsFunc(pass.Files, func(f *ast.File) bool { return typeutil.ImportsPath(f, "encoding/json/v2") }) {
			return
		}

		insp.WithStack([]ast.Node{(*ast.File)(nil), (*ast.StructType)(nil)}, func(n ast.Node, push bool, _ []ast.Node) bool {
			if !push {
				return false
			}

			if f, isFile := n.(*ast.File); isFile {
				return !typeutil.IsGenerated(f)
			}

			if st, isStruct := n.(*ast.StructType); isStruct && st.Fields != nil {
				checkFields(pass, st.Fields.List)
			}

			return true
		})
	})
}

func checkFields(pass *analysis.Pass, fields []*ast.Field) {
	for _, field := range fields {
		if !typeutil.IsExportedField(field) {
			continue
		}

		if !typeutil.IsNamedOrPtr(pass.TypesInfo.TypeOf(field.Type), "time", "Duration") {
			continue
		}

		_, opts, hasJSON := typeutil.JSONTag(field)
		if hasJSON && !typeutil.HasTagOption(opts, "format") {
			pass.Reportf(field.Tag.Pos(), `time.Duration JSON field lacks explicit format option (e.g. json:"...,format:nano" or format:iso8601); encoding/json/v2 fails at run time without one`)
		}
	}
}
