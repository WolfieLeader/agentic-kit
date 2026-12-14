package guard

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestReadmeSecretNames keeps the secret file lists in README.md equal to
// the ones the guard uses: each list is the line that starts with its
// label, after the first ": ".
func TestReadmeSecretNames(t *testing.T) {
	t.Parallel()

	b, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}

	code := regexp.MustCompile("`([^`]+)`")

	for label, want := range map[string][]string{
		"Names:":                       secretNames,
		"Names alone or with a suffix": secretStems,
		"Endings:":                     secretExts,
		"Paths ending in:":             secretSuffixes,
		"Folders in the home folder:":  homeSecrets,
		"Templates, which pass:":       safeSuffixes,
		"Also ":                        sshPublic,
	} {
		var got []string

		for line := range strings.Lines(string(b)) {
			if strings.HasPrefix(line, "- "+label) {
				_, list, _ := strings.Cut(line, ": ")
				for _, m := range code.FindAllStringSubmatch(list, -1) {
					got = append(got, m[1])
				}
			}
		}

		if !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(want))) {
			t.Errorf("README %q lists %q, want %q", label, got, want)
		}
	}
}
