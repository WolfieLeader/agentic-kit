package kit

import (
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"
)

const moduleProxy = "https://proxy.golang.org/"

// TestPathsResolve asks the Go module proxy for every third-party import
// path in picks.yaml. A path that belongs to no module is a typo, and a ban
// on a typo bans nothing. It needs the network, so it runs only when
// KIT_ONLINE is set.
func TestPathsResolve(t *testing.T) {
	t.Parallel()

	if os.Getenv("KIT_ONLINE") == "" {
		t.Skip("set KIT_ONLINE=1 to check every path against the Go module proxy")
	}

	k := load(t)
	client := &http.Client{Timeout: 30 * time.Second}

	var paths []string

	for i := range k.Picks {
		p := &k.Picks[i]

		for _, imp := range slices.Concat(p.Imports, p.Covers, p.Keep) {
			paths = append(paths, strings.TrimSuffix(imp, "$"))
		}
	}

	for _, imp := range thirdParty(paths) {
		t.Run(imp, func(t *testing.T) {
			t.Parallel()

			if !resolves(t, client, imp) {
				t.Errorf("%s is in no module the proxy knows", imp)
			}
		})
	}
}

// resolves reports whether the import path, or a parent of it, is a module
// the proxy has a version of.
func resolves(t *testing.T, client *http.Client, imp string) bool {
	t.Helper()

	for module := imp; module != ""; module = parent(module) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, moduleProxy+escape(module)+"/@latest", http.NoBody)
		if err != nil {
			t.Fatalf("build the request for %s: %v", module, err)
		}

		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("ask the proxy for %s: %v", module, err)
		}

		if err := resp.Body.Close(); err != nil {
			t.Fatalf("close the response for %s: %v", module, err)
		}

		if resp.StatusCode == http.StatusOK {
			return true
		}
	}

	return false
}

// parent returns the import path without its last element, or "".
func parent(imp string) string {
	before, _, found := strings.CutLast(imp, "/")
	if !found {
		return ""
	}

	return before
}

// escape writes a module path the way the proxy wants it: an upper-case
// letter becomes "!" and the lower-case letter.
func escape(module string) string {
	var out strings.Builder

	for _, r := range module {
		if unicode.IsUpper(r) {
			out.WriteByte('!')
		}

		out.WriteRune(unicode.ToLower(r))
	}

	return out.String()
}
