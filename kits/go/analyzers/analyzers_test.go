package analyzers_test

import (
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/WolfieLeader/agentic-kit/kits/go/analyzers"
)

func TestAllAnalyzersValid(t *testing.T) {
	t.Parallel()

	all := analyzers.All()
	if err := analysis.Validate(all); err != nil {
		t.Fatalf("analysis.Validate(All()): %v", err)
	}

	var names []string
	for _, a := range all {
		if slices.Contains(names, a.Name) {
			t.Errorf("duplicate analyzer name %q", a.Name)
		}

		names = append(names, a.Name)
	}

	for _, want := range []string{"scannererr", "sqlrowserr", "timeequal", "txscope"} {
		if !slices.Contains(names, want) {
			t.Errorf("All() is missing %q (got %v)", want, names)
		}
	}
}
