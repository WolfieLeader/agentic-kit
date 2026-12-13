package main

import (
	"strings"
	"testing"
)

func TestHiddenCharacters(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, content, want string
	}{
		{"a zero-width space", "Run the tests.\u200b\n", "AGENTS.md:1:15: 1 invisible character, the first U+200B"},
		{"a bidi override", "# Rules\n\nUse \u202egnirts\u202c here.\n", "AGENTS.md:3:5: 2 invisible characters, the first U+202E"},
		{"tag characters that spell text", "Be kind.\U000E0049\U000E0047\U000E004E\n", "AGENTS.md:1:9: 3 invisible characters, the first U+E0049"},
		{"a variation selector past the emoji ones", "ok\U000E0100\n", "AGENTS.md:1:3: 1 invisible character, the first U+E0100"},
		{"a control character", "bell\a\n", "AGENTS.md:1:5: 1 invisible character, the first U+0007"},
		{"a byte order mark past the start", "a\ufeffb\n", "AGENTS.md:1:2: 1 invisible character, the first U+FEFF"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := hiddenCharacters("AGENTS.md", []byte(tt.content)); got != tt.want {
				t.Errorf("hiddenCharacters = %q, want %q", got, tt.want)
			}
		})
	}

	for _, tt := range []struct{ name, content string }{
		{"tabs, line ends and a byte order mark at the start", "\ufeff# Rules\r\n\n\tIndented.\n"},
		{"emoji with their selectors", "Done \u2705 \u2764\ufe0f\n"},
		{"accented and non-Latin text", "Z\u00fcrich \u65e5\u672c\u8a9e \u05e2\u05d1\u05e8\u05d9\u05ea\n"},
		{"a binary file", "\x89PNG\r\n\x1a\n\x00\x00\u200b"},
	} {
		t.Run("accepts "+tt.name, func(t *testing.T) {
			t.Parallel()

			if got := hiddenCharacters("AGENTS.md", []byte(tt.content)); got != "" {
				t.Errorf("hiddenCharacters = %q, want nothing", got)
			}
		})
	}
}

func TestAgentReads(t *testing.T) {
	t.Parallel()

	files := []string{
		"AGENTS.md", "pkg/AGENTS.md", "CLAUDE.md", "GEMINI.md", ".cursorrules", ".github/copilot-instructions.md",
		".claude/settings.json", ".claude/agents/reviewer.md", ".cursor/rules/go.mdc", ".agents/skills/x/SKILL.md",
		"skills/demo/SKILL.md", "skills/demo/scripts/run.sh", "skills/demo/references/api.md",
		"README.md", "main.go", "skills/README.md", "docs/agents.md",
	}
	want := []string{
		"AGENTS.md", "pkg/AGENTS.md", "CLAUDE.md", "GEMINI.md", ".cursorrules", ".github/copilot-instructions.md",
		".claude/settings.json", ".claude/agents/reviewer.md", ".cursor/rules/go.mdc", ".agents/skills/x/SKILL.md",
		"skills/demo/SKILL.md", "skills/demo/scripts/run.sh", "skills/demo/references/api.md",
	}

	if got := agentReads(files); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("agentReads = %q, want %q", got, want)
	}
}
