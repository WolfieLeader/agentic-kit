package docker

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// TestDockerComment: the comments that turn hadolint's or BuildKit's checks
// off are found, and other comments are not. want holds the lines, from 1.
func TestDockerComment(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		content string
		want    []int
	}{
		{"a hadolint ignore", "FROM scratch\n# hadolint ignore=DL3007\n", []int{2}},
		{"a hadolint shell comment", "  # hadolint shell=pwsh\nFROM scratch\n", []int{1}},
		{"a comment that names hadolint", "# built for hadolint's tests\nFROM scratch\n", nil},
		{"a check directive", "# Check=skip=all\nFROM scratch\n", []int{1}},
		{"a comment that names a check", "FROM scratch\n# check the user below\n", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			found := dockerComment(strings.Split(tt.content, "\n"))

			var lines []int
			for _, i := range slices.Sorted(maps.Keys(found)) {
				lines = append(lines, i+1)
			}

			if !slices.Equal(lines, tt.want) {
				t.Errorf("found lines %v, want %v: %v", lines, tt.want, found)
			}
		})
	}
}
