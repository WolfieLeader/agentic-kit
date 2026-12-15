package kit

import "testing"

// TestHolds pins what a layout pattern names: a folder exactly, or with /*
// each folder directly under one, and with under the folders below too, as a
// slice holds its packages.
func TestHolds(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		pattern, dir string
		under        bool
		root         string
		holds        bool
	}{
		{".", ".", false, ".", true},
		{".", "internal", false, "", false},
		{".", "internal", true, ".", true},
		{"cmd/*", "cmd/app", false, "cmd/app", true},
		{"cmd/*", "cmd", false, "", false},
		{"cmd/*", "cmd/app/flags", false, "", false},
		{"cmd/*", "cmd/app/flags", true, "cmd/app", true},
		{"cmd/*", "cmdx/app", true, "", false},
		{"internal/store", "internal/store", false, "internal/store", true},
		{"internal/store", "internal/store/pg", false, "", false},
		{"internal/store", "internal/store/pg", true, "internal/store", true},
		{"internal/store", "internal/storex", true, "", false},
		{"*", "tools", false, "tools", true},
		{"*", ".", false, "", false},
	} {
		if root, holds := Holds(tt.pattern, tt.dir, tt.under); root != tt.root || holds != tt.holds {
			t.Errorf("Holds(%q, %q, %v) = %q, %v; want %q, %v", tt.pattern, tt.dir, tt.under, root, holds, tt.root, tt.holds)
		}
	}
}
