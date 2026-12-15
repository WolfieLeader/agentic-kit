package step

import "testing"

// TestOverrides: the variables that change what a tool checks go, and the
// one that only says where golangci-lint keeps its cache stays.
func TestOverrides(t *testing.T) {
	t.Parallel()

	for variable, want := range map[string]bool{
		"GOFLAGS=-run=^$":                  true,
		"GOLANGCI_DIFF_PROCESSOR_PATCH=x":  true,
		"GOLANGCI_LINT_CACHEPROG=./answer": true,
		"GOLANGCI_LINT_CACHE=/tmp/cache":   false,
		"HADOLINT_NOFAIL=1":                true,
		"PATH=/usr/bin":                    false,
	} {
		if got := Overrides(variable); got != want {
			t.Errorf("Overrides(%q) = %v, want %v", variable, got, want)
		}
	}
}
