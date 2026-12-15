package kit

import "testing"

// TestGuarded reads suppressions the way golangci-lint does, after it trims
// the slashes and spaces on their left, and names what each may not cover.
func TestGuarded(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]string{
		"nolint:gosec // The checksum is not a security measure.": "",
		"nolint:depguard // The vendor needs it.":                 "depguard",
		"nolint:gosec, Forbidigo,DEPGUARD // Reasons.":            "forbidigo, depguard",
		"nolint:nolintlint // No reasons here.":                   "nolintlint",
		"nolint:gosec,all // Everything.":                         "every linter",
		"nolint":                                                  "no linter",
		"nolint // Reasons.":                                      "no linter",
		"nolint:gosec // not depguard":                            "",
	} {
		if got := guarded(text); got != want {
			t.Errorf("guarded(%q) = %q, want %q", text, got, want)
		}
	}
}
