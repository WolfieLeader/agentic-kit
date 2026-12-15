package harness

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fakeServer is an MCP server in sh: it answers initialize, and lists its
// tools over two pages, with a log line before each answer.
const fakeServer = `#!/bin/sh
while IFS= read -r line; do
	echo '{"jsonrpc":"2.0","method":"notifications/message","params":{"level":"info","data":"hello"}}'
	case "$line" in
	*'"id":1,'*) echo '{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-06-18","capabilities":{"tools":{}},"serverInfo":{"name":"fake","version":"1"}}}' ;;
	*'"id":2,'*) echo '{"jsonrpc":"2.0","id":2,"result":{"tools":[{"name":"read_rows","annotations":{"readOnlyHint":true}},{"name":"send_mail"}],"nextCursor":"page2"}}' ;;
	*'"id":3,'*'"cursor":"page2"'*) echo '{"jsonrpc":"2.0","id":3,"result":{"tools":[{"name":"drop_table","annotations":{"readOnlyHint":false}},{"name":"new_tool","annotations":{"readOnlyHint":true}}]}}' ;;
	esac
done
`

func fake(t *testing.T) string {
	t.Helper()

	script := filepath.Join(t.TempDir(), "server")
	if err := os.WriteFile(script, []byte(fakeServer), 0o755); err != nil {
		t.Fatal(err)
	}

	return script
}

// TestListToolsAndJudge lists a server's tools over two pages, then finds
// each kind of wrong decision.
func TestListToolsAndJudge(t *testing.T) {
	t.Parallel()

	s := Server{
		Name:    "db",
		Command: fake(t),
		Allow:   []string{"read_rows", "send_mail"},
		Deny:    []Denied{{Name: "drop_table", Why: "It drops data."}, {Name: "gone_tool", Why: "It was removed."}},
	}

	tools, err := ListTools(t.Context(), &s, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	want := []Tool{{"drop_table", false}, {"new_tool", true}, {"read_rows", true}, {"send_mail", false}}
	if !slices.Equal(tools, want) {
		t.Fatalf("tools = %v, want %v", tools, want)
	}

	problems := strings.Join(s.Judge(tools), "\n")
	for _, w := range []string{
		"send_mail is allowed, and the server does not mark it read-only",
		"new_tool has no decision",
		"gone_tool is decided, and the server no longer offers it",
	} {
		if !strings.Contains(problems, w) {
			t.Errorf("no problem %q in:\n%s", w, problems)
		}
	}

	if strings.Contains(problems, "read_rows") || strings.Contains(problems, "drop_table") {
		t.Errorf("a right decision was reported:\n%s", problems)
	}
}

// TestListToolsFailsOnASilentServer: a server that exits without an answer
// is an error, with what it said.
func TestListToolsFailsOnASilentServer(t *testing.T) {
	t.Parallel()

	s := Server{Name: "quiet", Command: "sh", Args: []string{"-c", "echo broken >&2"}}

	if _, err := ListTools(t.Context(), &s, t.TempDir()); err == nil || !strings.Contains(err.Error(), "broken") {
		t.Errorf("ListTools = %v, want an error with the server's words", err)
	}
}

// TestOwnServers: a project's server renders into every file that names
// servers, and its section is checked.
func TestOwnServers(t *testing.T) {
	t.Parallel()

	section, err := ParseSection([]byte(`harness:
  servers:
    - name: db
      command: db-mcp
      args: [--read-only]
      allow: [read_rows]
      deny:
        - tool: drop_table
          why: It drops data.
`))
	if err != nil {
		t.Fatal(err)
	}

	p := project()
	p.Own.Servers = section.Servers

	files, err := Render(p)
	if err != nil {
		t.Fatal(err)
	}

	for _, f := range files {
		text := string(f.Data)

		switch f.Path {
		case claudeSettingsFile:
			if !strings.Contains(text, `"mcp__db__read_rows"`) || !strings.Contains(text, `"mcp__db__drop_table"`) {
				t.Errorf("settings lack the db rules:\n%s", text)
			}
		case mcpFile:
			if !strings.Contains(text, `"db-mcp"`) {
				t.Errorf(".mcp.json lacks db:\n%s", text)
			}
		case codexConfigFile:
			if !strings.Contains(text, "[mcp_servers.db]") || !strings.Contains(text, `enabled_tools = ["read_rows"]`) {
				t.Errorf("Codex lacks db:\n%s", text)
			}
		}
	}

	for _, c := range []struct{ name, yaml, fails string }{
		{"no decision", "harness:\n  servers:\n    - name: db\n      command: x\n", "no tool is decided"},
		{"deny without why", "harness:\n  servers:\n    - name: db\n      command: x\n      deny: [{tool: a}]\n", "why must be one sentence"},
		{"twice", "harness:\n  servers:\n    - name: db\n      command: x\n      allow: [a]\n      deny: [{tool: a, why: No.}]\n", "decided twice"},
		{"a kit's name", "harness:\n  servers:\n    - name: gopls\n      command: x\n      allow: [a]\n", "already gives"},
		{"bad name", "harness:\n  servers:\n    - name: My DB\n      command: x\n      allow: [a]\n", "lower case"},
	} {
		s, err := ParseSection([]byte(c.yaml))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}

		p := project()
		p.Own.Servers = s.Servers

		if _, err = Render(p); err == nil || !strings.Contains(err.Error(), c.fails) {
			t.Errorf("%s: %v, want an error about %q", c.name, err, c.fails)
		}
	}
}

// TestMatch: ** spans any number of folders, and * stays in one.
func TestMatch(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		pattern, name string
		match         bool
	}{
		{".github/**", ".github/workflows/kit.yml", true},
		{"**/go.mod", "go.mod", true},
		{"**/go.mod", "tools/x/go.mod", true},
		{"**/migrations/**", "db/migrations/001.sql", true},
		{"**/migrations/**", "migrations.go", false},
		{".mcp.json", "sub/.mcp.json", false},
		{"cmd/*.go", "cmd/kit/main.go", false},
	} {
		if got := Match(c.pattern, c.name); got != c.match {
			t.Errorf("Match(%q, %q) = %v", c.pattern, c.name, got)
		}
	}

	if _, err := ParseSection([]byte("harness:\n  critical: [\"/abs\", \"a/[b\"]\n")); err == nil {
		t.Error("bad critical patterns pass")
	}
}
