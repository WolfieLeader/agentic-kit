package guard

import (
	"os"
	"regexp"
	"testing"
)

// TestAttributionMatchesHook keeps the guard's AI attribution pattern
// equal to the commit-msg hook's, so commits and pull requests refuse the
// same lines.
func TestAttributionMatchesHook(t *testing.T) {
	t.Parallel()

	src, err := os.ReadFile("../kits/cmd/kit/hooks.go")
	if err != nil {
		t.Fatal(err)
	}

	m := regexp.MustCompile("commitAITrailer\\s*= regexp.MustCompile\\(`([^`]*)`\\)").FindSubmatch(src)
	if m == nil {
		t.Fatal("kits/cmd/kit/hooks.go has no commitAITrailer pattern")
	}

	if got, want := aiAttribution.String(), string(m[1]); got != want {
		t.Errorf("aiAttribution is %q, want the hook's %q", got, want)
	}
}
