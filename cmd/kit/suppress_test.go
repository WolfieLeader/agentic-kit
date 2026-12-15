package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// TestJudges: each judge finds the comments the tool would read and nothing
// else. want holds the lines, from 1, that the judge finds.
func TestJudges(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		judge   judge
		content string
		want    []int
	}{
		{"a Markdown disable comment", markdownIgnore, "# app\n\n<!-- rumdl-disable MD001 -->\n", []int{3}},
		{"a Markdown disable comment that breaks the line", markdownIgnore, "# app\n\n<!--\nrumdl-disable MD001 -->\n", []int{3}},
		{"a Markdown disable comment in a blockquote", markdownIgnore, "> <!--\n> markdownlint-disable -->\n", []int{1}},
		{"a Markdown disable comment after a no-break space", markdownIgnore, "<!--\u00a0rumdl-disable -->\n", []int{1}},
		{"a Markdown disable comment after a byte order mark", markdownIgnore, "<!--\ufeffrumdl-disable -->\n", []int{1}},
		{"prettier-ignore, which rumdl reads", markdownIgnore, "<!-- prettier-ignore -->\n| a |\n", []int{1}},
		{"a second comment on the line", markdownIgnore, "<!-- note --> <!-- rumdl-configure-file {} -->\n", []int{1}},
		{"a Markdown disable comment in a code block", markdownIgnore, "```html\n<!-- rumdl-disable -->\n```\n", nil},
		{"a Markdown disable comment in a code span", markdownIgnore, "Write `<!-- rumdl-disable -->` to turn rules off.\n", nil},
		{"an ordinary comment", markdownIgnore, "<!--\nTODO: more -->\n", nil},
		{"an enable comment", markdownIgnore, "<!-- rumdl-enable -->\n", nil},

		{"a shellcheck directive with codes and a reason", shellcheckIgnore, "# shellcheck disable=SC2086 # split on purpose\n", nil},
		{"a second disable in the directive", shellcheckIgnore, "# shellcheck disable=SC1000 disable=all # why\n", []int{1}},
		{"a shellcheck directive without a reason", shellcheckIgnore, "# shellcheck disable=SC2086\n", []int{1}},

		{"a squawk ignore with rules and a reason", squawkIgnore, "-- squawk-ignore ban-drop-column -- the column is unused\n", []int{1}},
		{"a squawk ignore in a block comment", squawkIgnore, "/* squawk-ignore-file */\n", []int{1}},
		{"a comment that names squawk", squawkIgnore, "-- squawk lints this file\n", nil},
		{"a comment that turns squawk's transaction off", squawkIgnore, "-- squawk-disable-assume-in-transaction\n", []int{1}},
		{"the same in a block comment", squawkIgnore, "/* squawk-disable-assume-in-transaction */\n", []int{1}},

		{"a hadolint ignore", dockerComment, "FROM scratch\n# hadolint ignore=DL3007\n", []int{2}},
		{"a hadolint shell comment", dockerComment, "  # hadolint shell=pwsh\nFROM scratch\n", []int{1}},
		{"a comment that names hadolint", dockerComment, "# built for hadolint's tests\nFROM scratch\n", nil},
		{"a check directive", dockerComment, "# Check=skip=all\nFROM scratch\n", []int{1}},
		{"a comment that names a check", dockerComment, "FROM scratch\n# check the user below\n", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			found := tt.judge(strings.Split(tt.content, "\n"))

			var lines []int
			for _, i := range slices.Sorted(maps.Keys(found)) {
				lines = append(lines, i+1)
			}

			if !slices.Equal(lines, tt.want) {
				t.Errorf("judge found lines %v, want %v: %v", lines, tt.want, found)
			}
		})
	}
}
