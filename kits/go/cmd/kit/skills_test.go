package main

import (
	"strings"
	"testing"
)

func TestValidateSkill(t *testing.T) {
	t.Parallel()

	good := "---\nname: go-debug\ndescription: Debug Go programs with Delve.\n---\n\n# Go Debug\n\nSteps.\n"
	if name, probs := validateSkill("skills/go-debug/SKILL.md", good); name != "go-debug" || len(probs) > 0 {
		t.Fatalf("valid skill got name=%q problems=%v", name, probs)
	}

	tests := []struct {
		name    string
		path    string
		content string
		want    string
	}{
		{
			name:    "missing frontmatter",
			path:    "skills/go-debug/SKILL.md",
			content: "# No frontmatter\n",
			want:    "missing opening `---`",
		},
		{
			name:    "unclosed frontmatter",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: oops\n",
			want:    "missing closing `---`",
		},
		{
			name:    "unknown key",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndesc: typo\ndescription: valid\n---\n\nBody.\n",
			want:    "invalid YAML frontmatter",
		},
		{
			name:    "folder mismatch",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: other-name\ndescription: valid\n---\n\nBody.\n",
			want:    "does not match parent folder",
		},
		{
			name:    "non kebab name",
			path:    "skills/Go_Debug/SKILL.md",
			content: "---\nname: Go_Debug\ndescription: valid\n---\n\nBody.\n",
			want:    "lowercase kebab-case",
		},
		{
			name:    "missing description",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\n---\n\nBody.\n",
			want:    "missing required `description`",
		},
		{
			name:    "description too long",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: " + strings.Repeat("a", 260) + "\n---\n\nBody.\n",
			want:    "max 250",
		},
		{
			name:    "empty body",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\n---\n\n   \n",
			want:    "body after frontmatter is empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, probs := validateSkill(tt.path, tt.content)
			joined := strings.Join(probs, "\n")
			if !strings.Contains(joined, tt.want) {
				t.Errorf("problems = %q, want substring %q", joined, tt.want)
			}
		})
	}
}

func TestCheckSkillsDuplicateName(t *testing.T) {
	t.Parallel()

	dir := folder(t, map[string]string{
		"skills/foo/SKILL.md":         "---\nname: foo\ndescription: First.\n---\n\nBody.\n",
		".claude/skills/foo/SKILL.md": "---\nname: foo\ndescription: Second.\n---\n\nBody.\n",
	})

	err := checkSkills(dir, []string{"skills/foo/SKILL.md", ".claude/skills/foo/SKILL.md"})
	wantError(t, err, "duplicate skill name")
}
