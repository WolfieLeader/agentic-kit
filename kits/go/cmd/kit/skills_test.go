package main

import (
	"strings"
	"testing"
)

func TestValidateSkill(t *testing.T) {
	t.Parallel()

	good := "---\nname: go-debug\ndescription: Debug Go programs with Delve.\n---\n\n# Go Debug\n\nSteps.\n"
	if name, probs := validateSkill("skills/go-debug/SKILL.md", good, false); name != "go-debug" || len(probs) > 0 {
		t.Fatalf("valid skill got name=%q problems=%v", name, probs)
	}

	tests := []struct {
		name    string
		path    string
		content string
		claude  bool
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
			want:    "unknown frontmatter field \"desc\"",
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
			content: "---\nname: go-debug\ndescription: " + strings.Repeat("a", 1025) + "\n---\n\nBody.\n",
			want:    "description is 1025 characters (max 1024)",
		},
		{
			name:    "empty body",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\n---\n\n   \n",
			want:    "body after frontmatter is empty",
		},
		{
			name:    "a field given twice",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: one\ndescription: two\n---\n\nBody.\n",
			want:    "invalid YAML frontmatter",
		},
		{
			name:    "angle brackets in the description",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: Debug a <pkg> with Delve.\n---\n\nBody.\n",
			want:    "angle brackets",
		},
		{
			name:    "compatibility too long",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\ncompatibility: " + strings.Repeat("a", 501) + "\n---\n\nBody.\n",
			want:    "compatibility is 501 characters (max 500)",
		},
		{
			name:    "a Claude Code field outside Claude Code",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\ndisable-model-invocation: true\n---\n\nBody.\n",
			want:    "field \"disable-model-invocation\" is read by Claude Code only",
		},
		{
			name:    "a misspelled Claude Code field",
			path:    ".claude/skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\ndisable_model_invocation: true\n---\n\nBody.\n",
			claude:  true,
			want:    "unknown frontmatter field \"disable_model_invocation\"",
		},
		{
			name:    "a boolean field that is not a boolean",
			path:    ".claude/skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\nuser-invocable: \"false\"\n---\n\nBody.\n",
			claude:  true,
			want:    "user-invocable must be true or false",
		},
		{
			name:    "an effort level that does not exist",
			path:    ".claude/skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\neffort: huge\n---\n\nBody.\n",
			claude:  true,
			want:    "effort must be one of low, medium, high, xhigh, max",
		},
		{
			name:    "a listing entry Claude Code cuts",
			path:    ".claude/skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: " + strings.Repeat("a", 1000) + "\nwhen_to_use: " + strings.Repeat("b", 600) + "\n---\n\nBody.\n",
			claude:  true,
			want:    "description and when_to_use are 1600 characters",
		},
		{
			name:    "a command the skill runs as it loads",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\n---\n\n# Go Debug\n\nThe diff: !`git diff HEAD`\n",
			want:    "skills/go-debug/SKILL.md:8: !`git diff HEAD` runs a shell command when the skill loads",
		},
		{
			name:    "a block of commands the skill runs as it loads",
			path:    ".claude/skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\n---\n\nSteps.\n\n```!\ngo version\n```\n",
			claude:  true,
			want:    ".claude/skills/go-debug/SKILL.md:8: ```! runs a shell command when the skill loads",
		},
		{
			name:    "hooks in a skill",
			path:    ".claude/skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\nhooks:\n  PreToolUse: []\n---\n\nBody.\n",
			claude:  true,
			want:    "hooks run commands on the agent's tool calls while the skill is active",
		},
		{
			name:    "a grant of every shell command",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\nallowed-tools: Read Bash\n---\n\nBody.\n",
			want:    "allowed-tools grants \"Bash\", which runs any command without a prompt",
		},
		{
			name:    "a wildcard grant of every shell command",
			path:    ".claude/skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\nallowed-tools: [Read, \"Bash(*)\"]\n---\n\nBody.\n",
			claude:  true,
			want:    "allowed-tools grants \"Bash(*)\"",
		},
		{
			name:    "a grant of a shell that runs any command",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\nallowed-tools: Bash(git status *), Bash(sh -c *)\n---\n\nBody.\n",
			want:    "allowed-tools grants \"Bash(sh -c *)\"",
		},
		{
			name:    "a grant of a package runner",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\nallowed-tools: Bash(npx:*)\n---\n\nBody.\n",
			want:    "allowed-tools grants \"Bash(npx:*)\"",
		},
		{
			name:    "metadata that is not text",
			path:    "skills/go-debug/SKILL.md",
			content: "---\nname: go-debug\ndescription: valid\nmetadata:\n  pinned: [a, b]\n---\n\nBody.\n",
			want:    "metadata must be a map of names to text",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, probs := validateSkill(tt.path, tt.content, tt.claude)
			joined := strings.Join(probs, "\n")
			if !strings.Contains(joined, tt.want) {
				t.Errorf("problems = %q, want substring %q", joined, tt.want)
			}
		})
	}
}

func TestValidateSkillAccepts(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, path, content string
		claude              bool
	}{
		{
			"a description past 250 characters", "skills/go-debug/SKILL.md",
			"---\nname: go-debug\ndescription: " + strings.Repeat("a", 300) + "\n---\n\nBody.\n", false,
		},
		{
			"a description of 1024 characters that is longer in bytes", "skills/go-debug/SKILL.md",
			"---\nname: go-debug\ndescription: " + strings.Repeat("é", 1024) + "\n---\n\nBody.\n", false,
		},
		{
			"the specification's fields", "skills/go-debug/SKILL.md",
			"---\nname: go-debug\ndescription: valid\nlicense: MIT\ncompatibility: Needs go and dlv.\n" +
				"metadata:\n  github-pinned: abc\nallowed-tools: Read Grep\n---\n\nBody.\n", false,
		},
		{
			"Claude Code's fields", ".claude/skills/go-debug/SKILL.md",
			"---\nname: go-debug\ndescription: valid\nwhen_to_use: When a Go test hangs.\nargument-hint: \"[package]\"\n" +
				"arguments: [package]\ndisable-model-invocation: true\nuser-invocable: true\nallowed-tools: [Read, Grep]\n" +
				"disallowed-tools: AskUserQuestion\nmodel: inherit\neffort: high\ncontext: fork\nagent: Explore\nbackground: false\n" +
				"paths: \"**/*.go\"\nshell: bash\n---\n\nBody.\n", true,
		},
		{
			"shell grants that name their commands", ".claude/skills/go-debug/SKILL.md",
			"---\nname: go-debug\ndescription: valid\nallowed-tools: Bash(git status *) Bash(git diff:*), " +
				"Bash(\"${CLAUDE_SKILL_DIR}/scripts/render.sh\" *) PowerShell(Get-ChildItem *)\n---\n\nBody.\n", true,
		},
		{
			"a bang that runs nothing", "skills/go-debug/SKILL.md",
			"---\nname: go-debug\ndescription: valid\n---\n\nNever skip it! Set KEY=!`cmd` only in docs, and write `x != y`.\n", false,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if _, probs := validateSkill(tt.path, tt.content, tt.claude); len(probs) > 0 {
				t.Errorf("problems = %q, want none", probs)
			}
		})
	}
}

func TestCheckSkillsReadsClaudeCodeFieldsWhereClaudeCodeLoads(t *testing.T) {
	t.Parallel()

	skill := "---\nname: foo\ndescription: valid\ndisable-model-invocation: true\n---\n\nBody.\n"
	dir := folder(t, map[string]string{
		".claude/skills/foo/SKILL.md":       skill,
		"plugin/.claude-plugin/plugin.json": "{\"name\": \"plugin\"}\n",
		"plugin/skills/bar/SKILL.md":        strings.ReplaceAll(skill, "foo", "bar"),
		".agents/skills/baz/SKILL.md":       strings.ReplaceAll(skill, "foo", "baz"),
	})

	err := checkSkills(dir, []string{".claude/skills/foo/SKILL.md", "plugin/skills/bar/SKILL.md", ".agents/skills/baz/SKILL.md"})
	wantError(t, err, ".agents/skills/baz/SKILL.md: field \"disable-model-invocation\" is read by Claude Code only")

	if strings.Contains(err.Error(), "foo") || strings.Contains(err.Error(), "bar") {
		t.Errorf("checkSkills = %v, want .claude/skills and plugin skills to pass", err)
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
