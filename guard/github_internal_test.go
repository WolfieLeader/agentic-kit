package guard

import "testing"

func TestAIAttributionPattern(t *testing.T) {
	t.Parallel()

	cases := []struct {
		text string
		want bool
	}{
		{"Co-Authored-By: Claude <noreply@anthropic.com>", true},
		{"co-authored-by: OpenAI Codex <codex@openai.com>", true},
		{"Co-Authored-By: GitHub Copilot <copilot@github.com>", true},
		{"Co-Authored-By: Gemini <gemini@google.com>", true},
		{"Co-Authored-By: Cursor <cursor@cursor.sh>", true},
		{"Generated with [Claude Code](https://claude.com/claude-code)", true},
		{"Generated with Claude", true},
		{"Co-Authored-By: Alice <alice@example.com>", false},
		{"Fixes a parser bug in the CLI.", false},
	}

	for _, tc := range cases {
		if got := aiAttribution.MatchString(tc.text); got != tc.want {
			t.Errorf("aiAttribution.MatchString(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}
