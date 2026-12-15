package sql

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// TestSquawkIgnore: squawk's ignore comments and its transaction switch are
// found, and other comments are not. want holds the lines, from 1.
func TestSquawkIgnore(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		content string
		want    []int
	}{
		{"a squawk ignore with rules and a reason", "-- squawk-ignore ban-drop-column -- the column is unused\n", []int{1}},
		{"a squawk ignore in a block comment", "/* squawk-ignore-file */\n", []int{1}},
		{"a comment that names squawk", "-- squawk lints this file\n", nil},
		{"a comment that turns squawk's transaction off", "-- squawk-disable-assume-in-transaction\n", []int{1}},
		{"the same in a block comment", "/* squawk-disable-assume-in-transaction */\n", []int{1}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			found := squawkIgnore(strings.Split(tt.content, "\n"))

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
