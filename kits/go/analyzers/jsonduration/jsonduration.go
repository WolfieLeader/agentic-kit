// Package jsonduration reports time.Duration struct fields with a json tag
// that lacks an explicit format option (e.g. format:nano or format:iso8601).
//
// In encoding/json/v2 (Go 1.27), marshaling or unmarshaling time.Duration
// without an explicit format option fails at run time.
package jsonduration

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/WolfieLeader/agentic-kit/kits/go/analyzers/internal/typeutil"
)

// Analyzer reports JSON-tagged time.Duration fields missing a format option.
var Analyzer = &analysis.Analyzer{
	Name:     "jsonduration",
	Doc:      "report time.Duration struct fields with a json tag missing a format: option",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	return typeutil.RunInspect(pass, func(insp *inspector.Inspector) {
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
			pass.Reportf(field.Tag.Pos(), `time.Duration JSON field lacks explicit format option (e.g. json:"...,format:nano" or format:iso8601)`)
		}
	}
}
