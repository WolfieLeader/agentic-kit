package main

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillMirror(t *testing.T) {
	t.Parallel()

	const skill = "---\nname: a\ndescription: Does a.\n---\n\nBody.\n"

	for _, tc := range []struct {
		name  string
		files map[string]string
		links map[string]string
		want  string
	}{
		{"linked", map[string]string{".claude/skills/a/SKILL.md": skill}, map[string]string{".agents/skills/a": "../../.claude/skills/a"}, ""},
		{"the whole folder linked", map[string]string{".claude/skills/a/SKILL.md": skill}, map[string]string{".agents/skills": "../.claude/skills"}, ""},
		{"an equal copy", map[string]string{".claude/skills/a/SKILL.md": skill, ".agents/skills/a/SKILL.md": skill}, nil, ""},
		{"a copy that drifted", map[string]string{".claude/skills/a/SKILL.md": skill, ".agents/skills/a/SKILL.md": skill + "More.\n"}, nil, "differ"},
		{
			"missing for Codex",
			map[string]string{".claude/skills/a/SKILL.md": skill, ".claude/skills/b/SKILL.md": skill, ".agents/skills/a/SKILL.md": skill},
			nil,
			".claude/skills/b/SKILL.md is not in .agents/skills, so Codex does not see it",
		},
		{
			"missing for Claude Code",
			map[string]string{".claude/skills/a/SKILL.md": skill, ".agents/skills/a/SKILL.md": skill, ".agents/skills/b/SKILL.md": skill},
			nil,
			".agents/skills/b/SKILL.md is not in .claude/skills",
		},
		{"a link to nothing", map[string]string{".claude/skills/a/SKILL.md": skill}, map[string]string{".agents/skills/a": "../../.claude/skills/gone"}, "links to nothing"},
		{"in a folder below", map[string]string{"app/.claude/skills/a/SKILL.md": skill, "app/.agents/skills/a/SKILL.md": skill + "x"}, nil, "app/.claude/skills/a/SKILL.md and app/.agents/skills/a/SKILL.md differ"},
		{"one folder only", map[string]string{".claude/skills/a/SKILL.md": skill}, nil, "no folder has both"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{"README.md": "# x\n"}
			maps.Copy(files, tc.files)

			got := mirrorRun(t, files, tc.links)

			switch {
			case tc.want == "" && got != nil:
				t.Errorf("skill mirror = %v, want nil", got)
			case tc.want != "" && (got == nil || !strings.Contains(got.Error(), tc.want)):
				t.Errorf("skill mirror = %v, want %q", got, tc.want)
			}
		})
	}
}

// mirrorRun makes a repository with files and links and runs the step.
func mirrorRun(t *testing.T, files, links map[string]string) error {
	t.Helper()

	dir := folder(t, files)

	for name, target := range links {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.Symlink(target, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}

	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "config", "core.excludesFile", os.DevNull)

	c, err := newChecker(t.Context(), dir, true, true)
	if err != nil {
		t.Fatal(err)
	}

	return c.skillMirror(t.Context())
}
