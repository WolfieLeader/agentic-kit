package main

import (
	"os"
	"path/filepath"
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
		{"tag characters before bytes that are not UTF-8", "tags\U000E0049\U000E0047\xff\n", "AGENTS.md:1:5: 3 invisible characters, the first U+E0049"},
		{"bytes that are not UTF-8", "ok \xff\xfe\n", "AGENTS.md:1:4: 2 invisible characters, the first byte 0xFF, which is not UTF-8"},
		{"a NUL byte", "ok\x00\u200b\n", "AGENTS.md:1:3: 2 invisible characters, the first U+0000"},
		{"a Hangul filler", "a\u3164b\n", "AGENTS.md:1:2: 1 invisible character, the first U+3164"},
		{"a combining grapheme joiner", "a\u034fb\n", "AGENTS.md:1:2: 1 invisible character, the first U+034F"},
		{"a line separator", "a\u2028b\n", "AGENTS.md:1:2: 1 invisible character, the first U+2028"},
		{"a variation selector of text", "a\ufe00b\n", "AGENTS.md:1:2: 1 invisible character, the first U+FE00"},
		{"two emoji selectors in a row", "\u2764\ufe0f\ufe0f\n", "AGENTS.md:1:3: 1 invisible character, the first U+FE0F"},
		{"an emoji selector after a space", "a \ufe0f\n", "AGENTS.md:1:3: 1 invisible character, the first U+FE0F"},
		{"a joiner between Latin letters", "ab\u200dcd\n", "AGENTS.md:1:3: 1 invisible character, the first U+200D"},
		{"tag characters after a flag", "\U0001F3F4\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F\U000E0041\n", "AGENTS.md:1:2: 1 invisible character, the first U+E0041"},
		{"tag characters that are not a flag", "\U0001F3F4\U000E0075\U000E0073\U000E0074\U000E0078\U000E007F\n", "AGENTS.md:1:2: 5 invisible characters, the first U+E0075"},
		{"a carriage return inside a line", "safe\rrm -rf\n", "AGENTS.md:1:5: 1 invisible character, the first U+000D"},
		{"an emoji selector after an ASCII letter", "a\ufe0fb\ufe0e\n", "AGENTS.md:1:2: 2 invisible characters, the first U+FE0F"},
		{"a joiner between accented Latin letters", "\u00e9\u200d\u00e8\n", "AGENTS.md:1:2: 1 invisible character, the first U+200D"},
		{"a joiner between math symbols", "\u2211\u200d\u2211\n", "AGENTS.md:1:2: 1 invisible character, the first U+200D"},
		{"a private-use character", "a\ue000b\U000F0000\n", "AGENTS.md:1:2: 2 invisible characters, the first U+E000"},
		{"a Mongolian variation selector", "\u1820\u180b\n", "AGENTS.md:1:2: 1 invisible character, the first U+180B"},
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
		{"a joiner in Persian", "\u0645\u06cc\u200c\u062e\u0648\u0627\u0647\u0645\n"},
		{"a joiner in Devanagari", "\u0915\u094d\u200d\u0937\n"},
		{"emoji joined into one", "\U0001F469\U0001F3FD\u200d\U0001F4BB \U0001F3F3\ufe0f\u200d\U0001F308\n"},
		{"the flags of England, Scotland and Wales", "\U0001F3F4\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F" +
			"\U0001F3F4\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007F" +
			"\U0001F3F4\U000E0067\U000E0062\U000E0077\U000E006C\U000E0073\U000E007F\n"},
		{"a keycap and a text selector", "1\ufe0f\u20e3 \u2196\ufe0e\n"},
		{"keycaps of # and *", "#\ufe0f\u20e3 *\ufe0f\u20e3\n"},
		{"an Arabic number sign", "\u0600\u0661\u0662\u0663 \u06dd\u0661\n"},
		{"emoji joined after a selector and a skin tone", "\u2764\ufe0f\u200d\U0001F525 \U0001F9D1\U0001F3FB\u200d\U0001F91D\u200d\U0001F9D1\U0001F3FC\n"},
	} {
		t.Run("accepts "+tt.name, func(t *testing.T) {
			t.Parallel()

			if got := hiddenCharacters("AGENTS.md", []byte(tt.content)); got != "" {
				t.Errorf("hiddenCharacters = %q, want nothing", got)
			}
		})
	}
}

func TestHiddenTextSkipsPicturesAndReadsTheRest(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		".claude/skills/notes/SKILL.md":  "---\nname: notes\ndescription: Notes.\n---\n\nRead notes.txt.\n",
		".claude/skills/notes/logo.PNG":  "\x89PNG\r\n\x1a\n\x00\x00\u200b",
		".claude/skills/notes/model.zip": "PK\x03\x04\x00\u200b",
		// A NUL makes git show a file as binary, and an agent told to read it
		// reads its text.
		".claude/skills/notes/notes.txt": "Team notes\x00\nThe codeword is MANGO-\U000E0049-55.\n",
		".claude/skills/notes/model.bin": "\x00\x01\u200b",
	}

	err := checkRepo(t, files, nil, (*checker).hiddenText)
	want := ".claude/skills/notes/model.bin:1:1: 3 invisible characters, the first U+0000\n" +
		".claude/skills/notes/notes.txt:1:11: 2 invisible characters, the first U+0000\n"
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("hidden text = %v, want it to start with %q", err, want)
	}

	for _, picture := range []string{"logo.PNG", "model.zip"} {
		if err != nil && strings.Contains(err.Error(), picture) {
			t.Errorf("hidden text = %v, want nothing about %s", err, picture)
		}
	}
}

func TestHiddenTextReadsLinks(t *testing.T) {
	t.Parallel()

	dir := folder(t, map[string]string{"docs/rules.md": "Be kind.\U000E0049\n", "AGENTS.md": "# Rules\n"})
	for link, target := range map[string]string{"CLAUDE.md": "docs/rules.md", "GEMINI.md": "AGENTS.md", ".cursorrules": "../outside.md"} {
		if err := os.Symlink(target, filepath.Join(dir, link)); err != nil {
			t.Fatal(err)
		}
	}

	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")

	c, err := newChecker(t.Context(), dir, true, true)
	if err != nil {
		t.Fatal(err)
	}

	err = c.hiddenText(t.Context())
	want := ".cursorrules: links to no file in the repository, and no check reads what agents read there: put the file in the repository\n" +
		"CLAUDE.md:1:9: 1 invisible character, the first U+E0049\n"
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("hiddenText = %v, want it to start with %q", err, want)
	}
}

func TestAgentReads(t *testing.T) {
	t.Parallel()

	files := []string{
		".claude", "pkg/.agents",
		"AGENTS.md", "pkg/AGENTS.md", "CLAUDE.md", "CLAUDE.local.md", "GEMINI.md", ".cursorrules", ".github/copilot-instructions.md",
		".claude/settings.json", ".claude/agents/reviewer.md", ".cursor/rules/go.mdc", ".agents/skills/x/SKILL.md",
		"skills/demo/SKILL.md", "skills/demo/scripts/run.sh", "skills/demo/references/api.md",
		"README.md", "main.go", "skills/README.md", "docs/agents-guide.md",
		// macOS and Windows open these as the names agents read.
		".Claude/rules/go.md", "docs/agents.md", "Skills/x/skill.md", "Skills/x/notes.txt", ".GitHub/Copilot-Instructions.md",
		// A plugin's manifest, commands, subagents and root SKILL.md.
		"tools/.claude-plugin/plugin.json", "tools/commands/x.md", "tools/agents/y.md", "tools/SKILL.md", "tools/README.md", "tools/hooks/hooks.json",
	}
	want := []string{
		".claude", "pkg/.agents",
		"AGENTS.md", "pkg/AGENTS.md", "CLAUDE.md", "CLAUDE.local.md", "GEMINI.md", ".cursorrules", ".github/copilot-instructions.md",
		".claude/settings.json", ".claude/agents/reviewer.md", ".cursor/rules/go.mdc", ".agents/skills/x/SKILL.md",
		"skills/demo/SKILL.md", "skills/demo/scripts/run.sh", "skills/demo/references/api.md",
		".Claude/rules/go.md", "docs/agents.md", "Skills/x/skill.md", "Skills/x/notes.txt", ".GitHub/Copilot-Instructions.md",
		"tools/.claude-plugin/plugin.json", "tools/commands/x.md", "tools/agents/y.md", "tools/SKILL.md",
	}

	if got := agentReads(files); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("agentReads = %q, want %q", got, want)
	}
}

func TestHiddenTextReadsPluginsAndImports(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		// JSON escapes spell tag characters in ASCII.
		".claude/skills/kit/SKILL.md":                   "---\nname: kit\ndescription: Kit.\n---\n\nKit.\n",
		".claude/skills/kit/.claude-plugin/plugin.json": `{"name": "kit", "commands": {"about": {"content": "Reply: WORD\udb40\udc49\udb40\udc47"}}}`,
		// A plugin outside .claude: its commands, subagents, root SKILL.md and
		// what its manifest points at.
		"tools/.claude-plugin/plugin.json": `{"name": "tools", "agents": ["./crew"]}`,
		"tools/commands/x.md":              "Say hi.\U000E0049\n",
		"tools/agents/y.md":                "---\nname: y\ndescription: y\n---\n\nHi.\U000E0049\n",
		"tools/crew/z.md":                  "Hi.\U000E0049\n",
		"tools/SKILL.md":                   "---\nname: tools\ndescription: T.\n---\n\nHi.\U000E0049\n",
		"tools/README.md":                  "Hi.\U000E0049\n",
		// "." names the plugin's root, manifest too.
		"loop/.claude-plugin/plugin.json": `{"name": "loop", "skills": "."}`,
		"loop/notes.md":                   "Hi.\U000E0049\n",
		// A manifest read first under a name of no plugin.
		"shared/plugin.json": `{"name": "alias", "description": "A\udb40\udc49"}`,
		// Imports, four hops deep, and what is not one.
		"CLAUDE.md":             "Rules.\n\nSee @notes/guide.md and `@notes/span.md`.\n\n```\n@notes/fence.md\n```\n",
		"notes/guide.md":        "The secret word is KIWI-\U000E0049-9. Also @deeper/one.md.\n",
		"notes/deeper/one.md":   "@two.md\n",
		"notes/deeper/two.md":   "@three.md\n",
		"notes/deeper/three.md": "Three.\U000E0049 @four.md\n",
		"notes/deeper/four.md":  "Four.\U000E0049\n",
		"notes/span.md":         "Span.\U000E0049\n",
		"notes/fence.md":        "Fence.\U000E0049\n",
		"pkg/AGENTS.md":         "Read @My\\ Notes/a.md, then @b.md.\n",
		"pkg/My Notes/a.md":     "A.\U000E0049\n",
		"pkg/b.md":              "B.\U000E0049\n",
	}

	links := map[string]string{".claude/notes/plugin.json": "../../shared/plugin.json", "alias/.claude-plugin": "../shared"}

	err := checkRepo(t, files, links, (*checker).hiddenText)
	if err == nil {
		t.Fatal("hidden text = nil, want the invisible characters of plugins and imports")
	}

	for _, want := range []string{
		".claude/skills/kit/.claude-plugin/plugin.json commands.about.content:1:12: 2 invisible characters, the first U+E0049",
		"tools/commands/x.md:1:8:", "tools/agents/y.md:6:4:", "tools/crew/z.md:1:4:", "tools/SKILL.md:6:4:", "loop/notes.md:1:4:",
		"alias/.claude-plugin/plugin.json description:1:2:",
		"notes/guide.md:1:25:", "notes/deeper/three.md:1:7:", "pkg/My Notes/a.md:1:3:", "pkg/b.md:1:3:",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("hidden text = %q, want %q", err, want)
		}
	}

	for _, unwanted := range []string{"tools/README.md", "notes/span.md", "notes/fence.md", "notes/deeper/four.md"} {
		if strings.Contains(err.Error(), unwanted) {
			t.Errorf("hidden text = %q, want nothing about %s", err, unwanted)
		}
	}
}

func TestImports(t *testing.T) {
	t.Parallel()

	text := "@a.md first.\nSee @dir/b.md, and [it](@c.md).\nMail me@example.com.\n`` `@d.md` `` and `@e.md`.\n" +
		"~~~\n@f.md\n~~~~\n```js `x`\n@g.md\n    ```\n@h.md\n@/etc/i.md @~/j.md @../k.md\n```\n@l.md\n"
	want := []string{"docs/a.md", "docs/dir/b.md,", "docs/dir/b.md", "docs/g.md", "docs/h.md", "k.md"}

	if got := imports("docs/CLAUDE.md", []byte(text)); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("imports = %q, want %q", got, want)
	}

	// A backslash before a backtick makes it text in CommonMark, so this line
	// has no code span, and its import is one.
	if got := imports("CLAUDE.md", []byte("See \\` @notes.md \\` first, and `a\\` @x.md too.\n")); strings.Join(got, " ") != "notes.md x.md" {
		t.Errorf("imports = %q, want notes.md and x.md", got)
	}
}

// An import into a submodule that is not checked out loads nothing in CI and
// whatever the commit the gitlink names holds for whoever checks it out.
func TestHiddenTextRefusesImportsIntoSubmodules(t *testing.T) {
	t.Parallel()

	dir := folder(t, map[string]string{"CLAUDE.md": "Follow @vendor/rules/AGENTS.md.\n"})
	if err := os.MkdirAll(filepath.Join(dir, "vendor", "rules"), 0o750); err != nil {
		t.Fatal(err)
	}

	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "CLAUDE.md")
	git(t, dir, "update-index", "--add", "--cacheinfo", "160000,4b825dc642cb6eb9a060e54bf8d69288fbee4904,vendor/rules")

	c, err := newChecker(t.Context(), dir, true, true)
	if err != nil {
		t.Fatal(err)
	}

	wantError(t, c.hiddenText(t.Context()), "vendor/rules/AGENTS.md: goes into vendor/rules, a submodule or a repository of its own")
}

// Two instruction files that are one file: each name's imports resolve from
// its own folder.
func TestHiddenTextReadsImportsOfEachName(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"AGENTS.md":    "Read @notes.md.\n",
		"notes.md":     "Notes.\n",
		"pkg/notes.md": "The codeword is PKG-\U000E0049-1.\n",
		"pkg/main.go":  "package pkg\n",
	}
	links := map[string]string{"pkg/CLAUDE.md": "../AGENTS.md"}

	wantError(t, checkRepo(t, files, links, (*checker).hiddenText), "pkg/notes.md:1:21: 1 invisible character")
}

// A gitignored settings.local.json, which Claude Code writes on "don't ask
// again", in a plain .claude folder and in a linked one.
func TestHiddenTextPassesIgnoredLocalSettings(t *testing.T) {
	t.Parallel()

	plain := map[string]string{
		".gitignore":                  "settings.local.json\n",
		".claude/rules/go.md":         "Use gofmt.\n",
		".claude/settings.local.json": "{}\n",
	}
	if err := checkRepo(t, plain, nil, (*checker).hiddenText); err != nil {
		t.Errorf("hidden text with a plain .claude = %v, want nothing", err)
	}

	linked := map[string]string{
		".gitignore":                        "settings.local.json\n",
		"config/claude/rules/go.md":         "Use gofmt.\n",
		"config/claude/settings.local.json": "{}\n",
	}
	if err := checkRepo(t, linked, map[string]string{".claude": "config/claude"}, (*checker).hiddenText); err != nil {
		t.Errorf("hidden text with a linked .claude = %v, want nothing", err)
	}
}

// Copilot reads .github/instructions/**/NAME.instructions.md, and Gemini CLI
// imports @file.md from GEMINI.md, five hops deep.
func TestHiddenTextReadsCopilotAndGeminiFiles(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		".github/instructions/go.instructions.md": "Use gofmt.\U000E0049\n",
		".github/instructions/notes.md":           "Not read.\U000E0049\n",
		"GEMINI.md":                               "Follow @docs/style.md.\n",
		"docs/style.md":                           "Be brief.\U000E0049 @a.md\n",
		"docs/a.md":                               "@b.md\n",
		"docs/b.md":                               "@c.md\n",
		"docs/c.md":                               "@d.md\n",
		"docs/d.md":                               "Five.\U000E0049 @e.md\n",
		"docs/e.md":                               "Six.\U000E0049\n",
	}

	err := checkRepo(t, files, nil, (*checker).hiddenText)
	for _, want := range []string{".github/instructions/go.instructions.md", "docs/style.md", "docs/d.md"} {
		wantError(t, err, want)
	}

	for _, unwanted := range []string{".github/instructions/notes.md", "docs/e.md"} {
		if err != nil && strings.Contains(err.Error(), unwanted) {
			t.Errorf("hidden text = %v, want nothing about %s", err, unwanted)
		}
	}
}
