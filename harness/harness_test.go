package harness

import (
	"bufio"
	"bytes"
	"encoding/json/v2"
	"errors"
	"flag"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/WolfieLeader/agentic-kit/guard"
)

var update = flag.Bool("update", false, "rewrite the files in testdata/render")

// project is a project of every kind the harness renders: a kit with picks,
// lockfiles and a server, and additions of its own.
func project() *Project {
	return &Project{
		Kits: []Kit{{
			Name:      "Go",
			Picks:     []Pick{{Job: "JSON", Use: "encoding/json/v2"}, {Job: "YAML", Use: "go.yaml.in/yaml/v4"}},
			Lockfiles: []string{"**/go.mod", "**/go.sum"},
			Servers:   []Server{Gopls()},
		}},
		Own: Section{
			Deny:  []string{"Read(./private/**)"},
			Ask:   []string{"Bash(git push:*)"},
			Allow: []Allow{{Rule: "Bash(make test)", Why: "The tests run offline in a container."}},
		},
	}
}

// TestRender compares every file the harness renders with the one in
// testdata/render. go test -update rewrites them; review the change.
func TestRender(t *testing.T) {
	t.Parallel()

	files, err := Render(project())
	if err != nil {
		t.Fatal(err)
	}

	for _, f := range files {
		golden := filepath.Join("testdata", "render", filepath.FromSlash(f.Path))

		if *update {
			if err = os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
				t.Fatal(err)
			}

			if err = os.WriteFile(golden, f.Data, 0o644); err != nil {
				t.Fatal(err)
			}

			continue
		}

		want, err := os.ReadFile(golden)
		if err != nil {
			t.Fatalf("%s: %v (run go test -update)", f.Path, err)
		}

		if !bytes.Equal(f.Data, want) {
			t.Errorf("%s differs from %s: %s", f.Path, golden, Difference(f.Data, want))
		}
	}
}

// TestRenderMarksEveryFile: sync tells the kit's files by the marker in
// their first two lines, so each file must carry it there.
func TestRenderMarksEveryFile(t *testing.T) {
	t.Parallel()

	files, err := Render(project())
	if err != nil {
		t.Fatal(err)
	}

	for _, f := range files {
		if !marked(f.Data) {
			t.Errorf("%s has no marker in its first two lines", f.Path)
		}

		if strings.HasSuffix(f.Path, ".json") {
			var v map[string]any
			if err := json.Unmarshal(f.Data, &v); err != nil {
				t.Errorf("%s is not JSON: %v", f.Path, err)
			}
		}
	}
}

// TestSecretReadsFollowTheGuard: every secret file the guard knows has a
// deny rule, so Claude Code's own file tools refuse what the guard refuses
// in a shell.
func TestSecretReadsFollowTheGuard(t *testing.T) {
	t.Parallel()

	rules := secretReads()
	secrets := guard.Secrets()

	var want []string

	for _, s := range secrets.Stems {
		want = append(want, "Read(**/"+s+")", "Read(**/"+s+".*)")
	}

	for _, n := range secrets.Names {
		want = append(want, "Read(//**/"+n+")")
	}

	for _, e := range secrets.Exts {
		want = append(want, "Read(//**/*"+e+")")
	}

	for _, s := range secrets.Safe {
		want = append(want, "Read(!**/*"+s+")")
	}

	for _, f := range secrets.HomeFolders {
		want = append(want, "Read(~/"+f+"/**)")
	}

	for _, w := range want {
		if !slices.Contains(rules, w) {
			t.Errorf("no deny rule %s", w)
		}
	}

	// A ! rule carves only out of the relative rules before it.
	last := slices.IndexFunc(rules, func(r string) bool { return strings.HasPrefix(r, "Read(!") })
	for _, r := range rules[last:] {
		if strings.HasPrefix(r, "Read(**/") {
			t.Errorf("%s comes after the template rules, which do not carve out of it", r)
		}
	}
}

// TestGoplsToolsAreDecided: every tool gopls offers is allowed or denied
// with a reason. testdata/gopls-tools.txt is what the pinned gopls lists;
// TestGoplsToolsOnline checks it against the real server.
func TestGoplsToolsAreDecided(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(filepath.Join("testdata", "gopls-tools.txt"))
	if err != nil {
		t.Fatal(err)
	}

	gopls := Gopls()
	listed := strings.Fields(string(data))

	if decided := gopls.Decided(); !slices.Equal(listed, decided) {
		t.Errorf("gopls %s lists %v, and the kit decides %v", GoplsVersion, listed, decided)
	}

	for _, d := range gopls.Deny {
		if !sentence(d.Why) {
			t.Errorf("%s: the reason must be a sentence", d.Name)
		}
	}
}

// TestGoplsToolsOnline starts the pinned gopls and asks it for its tools.
func TestGoplsToolsOnline(t *testing.T) {
	if os.Getenv("KIT_ONLINE") == "" {
		t.Skip("needs the network: set KIT_ONLINE=1")
	}

	gopls := Gopls()

	cmd := exec.CommandContext(t.Context(), gopls.Command, gopls.Args...)
	cmd.Dir = t.TempDir()

	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}

	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}

	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := in.Close(); err != nil {
			t.Error(err)
		}

		// The test's context ends before the clean-up, which kills gopls.
		if err := cmd.Wait(); err != nil {
			t.Logf("gopls: %v", err)
		}
	})

	lines := bufio.NewScanner(out)
	lines.Buffer(nil, 1<<20)

	send := func(message string) {
		if _, err := io.WriteString(in, message+"\n"); err != nil {
			t.Fatal(err)
		}
	}

	type message struct {
		Result struct {
			Instructions *string `json:"instructions"`
			Tools        []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}

	answer := func() message {
		if !lines.Scan() {
			t.Fatalf("gopls said nothing: %v", lines.Err())
		}

		var m message
		if err := json.Unmarshal(lines.Bytes(), &m, json.RejectUnknownMembers(false)); err != nil {
			t.Fatal(err)
		}

		return m
	}

	send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"kit","version":"0"}}}`)

	if init := answer(); init.Result.Instructions != nil {
		t.Errorf("gopls sends instructions at start now: decide whether agents should read them")
	}

	send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	send(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)

	var listed []string
	for _, tool := range answer().Result.Tools {
		listed = append(listed, tool.Name)
	}

	slices.Sort(listed)

	if decided := gopls.Decided(); !slices.Equal(listed, decided) {
		t.Errorf("gopls %s lists %v, and the kit decides %v: decide the new tools, and write the list to testdata/gopls-tools.txt",
			GoplsVersion, listed, decided)
	}
}

// TestParseSection refuses what Claude Code would not read, and an allow
// rule with no reason.
func TestParseSection(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ name, yaml, fails string }{
		{"none", "go:\n  role: cli\n", ""},
		{"every key", "harness:\n  deny: [\"Read(./x/**)\"]\n  ask: [\"Bash(git push:*)\"]\n  allow:\n    - rule: Bash(make)\n      why: It builds.\n  budget: 1000\n", ""},
		{"unknown key", "harness:\n  allowed: []\n", "allowed"},
		{"bad rule", "harness:\n  deny: [\"read files\"]\n", "not a permission rule"},
		{"no why", "harness:\n  allow:\n    - rule: Bash(make)\n", "why must be one sentence"},
		{"budget past Codex", "harness:\n  budget: 40000\n", "budget"},
		{"pnpm folders", "harness:\n  pnpm: [web, kits/ts/testdata/tools]\n", ""},
		{"pnpm above the top", "harness:\n  pnpm: [../web]\n", "not a folder below the top"},
		{"pnpm absolute", "harness:\n  pnpm: [/srv/web]\n", "not a folder below the top"},
		{"pnpm not clean", "harness:\n  pnpm: [./web]\n", "not a folder below the top"},
		{"pnpm empty", "harness:\n  pnpm: [\"\"]\n", "not a folder below the top"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			_, err := ParseSection([]byte(c.yaml))

			switch {
			case c.fails == "" && err != nil:
				t.Errorf("refused: %v", err)
			case c.fails != "" && (err == nil || !strings.Contains(err.Error(), c.fails)):
				t.Errorf("got %v, want an error about %q", err, c.fails)
			}
		})
	}
}

// TestCheckInstallsNpmTools: the check workflow installs the lockfile at the
// top when a kit runs npm tools, then each folder the project names, once
// each; with neither it runs no pnpm.
func TestCheckInstallsNpmTools(t *testing.T) {
	t.Parallel()

	install := "run: pnpm install --frozen-lockfile\n        working-directory: "

	for _, c := range []struct {
		name string
		kits []Kit
		pnpm []string
		want []string
	}{
		{"none", []Kit{{Name: "Go"}}, nil, nil},
		{"a node kit", []Kit{{Name: "Go"}, {Name: "TypeScript", Node: true}}, nil, []string{"."}},
		{"folders", []Kit{{Name: "Go"}}, []string{"web", "tools"}, []string{"web", "tools"}},
		{"both, once each", []Kit{{Name: "TypeScript", Node: true}, {Name: "HTML and CSS", Node: true}}, []string{".", "web"}, []string{".", "web"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			files, err := Render(&Project{Kits: c.kits, Own: Section{Pnpm: c.pnpm}})
			if err != nil {
				t.Fatal(err)
			}

			i := slices.IndexFunc(files, func(f File) bool { return f.Path == checkWorkflowFile })
			check := string(files[i].Data)

			var got []string

			for rest := check; ; {
				_, after, ok := strings.Cut(rest, install)
				if !ok {
					break
				}

				dir, tail, _ := strings.Cut(after, "\n")
				got, rest = append(got, dir), tail
			}

			if !slices.Equal(got, c.want) {
				t.Errorf("installs in %q, want %q", got, c.want)
			}

			if c.want != nil && strings.Index(check, install) > strings.Index(check, "run: go tool kit check") {
				t.Error("pnpm install runs after kit check")
			}
		})
	}
}

// folder makes a project folder at the top of a repository.
func folder(t *testing.T, files map[string]string) *os.Root {
	t.Helper()

	dir := t.TempDir()
	all := map[string]string{
		".git/HEAD": "ref: refs/heads/main\n",
	}

	maps.Copy(all, files)

	for name, data := range all {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = root.Close() })

	return root
}

func read(t *testing.T, root *os.Root, name string) string {
	t.Helper()

	data, err := root.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

// TestSyncWritesThenChecks: a first sync writes every file, a second finds
// them up to date, and the check passes. A hand edit fails the check, and
// the next sync puts the file back.
func TestSyncWritesThenChecks(t *testing.T) {
	t.Parallel()

	root := folder(t, nil)
	p := project()

	var out bytes.Buffer
	if err := Sync(root, p, false, &out); err != nil {
		t.Fatalf("sync: %v", err)
	}

	files, err := Render(p)
	if err != nil {
		t.Fatal(err)
	}

	for _, f := range files {
		if !strings.Contains(out.String(), "wrote "+f.Path) {
			t.Errorf("sync did not write %s:\n%s", f.Path, out.String())
		}
	}

	if got := read(t, root, claudeMD); got != claudeImport+"\n" {
		t.Errorf("CLAUDE.md is %q", got)
	}

	if err = Sync(root, p, true, io.Discard); err != nil {
		t.Fatalf("check after sync: %v", err)
	}

	if err = root.WriteFile(claudeSettingsFile, []byte(strings.Replace(read(t, root, claudeSettingsFile), `"timeout": 10`, `"timeout": 1`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}

	err = Sync(root, p, true, io.Discard)
	if err == nil || !strings.Contains(err.Error(), claudeSettingsFile+" is not what the kit renders") {
		t.Fatalf("check after an edit: %v", err)
	}

	if err = Sync(root, p, false, io.Discard); err != nil {
		t.Fatal(err)
	}

	if err = Sync(root, p, true, io.Discard); err != nil {
		t.Errorf("check after the second sync: %v", err)
	}
}

// TestSyncRefusesFilesItDidNotWrite: a Codex configuration or a workflow
// the project wrote stays as it is.
func TestSyncRefusesFilesItDidNotWrite(t *testing.T) {
	t.Parallel()

	own := "model = \"o3\"\n"
	root := folder(t, map[string]string{codexConfigFile: own})

	for _, check := range []bool{false, true} {
		err := Sync(root, project(), check, io.Discard)
		if err == nil || !strings.Contains(err.Error(), codexConfigFile+" was not written by kit sync") {
			t.Errorf("check %v: %v", check, err)
		}
	}

	if got := read(t, root, codexConfigFile); got != own {
		t.Errorf("sync changed the project's file to %q", got)
	}
}

// TestSyncWritesNothingWhenAFileFails: one file sync cannot write leaves
// every file as it was.
func TestSyncWritesNothingWhenAFileFails(t *testing.T) {
	t.Parallel()

	root := folder(t, map[string]string{codexConfigFile: "model = \"o3\"\n", agentsFile: "# App\n"})

	if err := Sync(root, project(), false, io.Discard); err == nil {
		t.Fatal("sync wrote over a file it did not write")
	}

	for _, name := range []string{claudeSettingsFile, mcpFile, claudeMD, checkWorkflowFile} {
		if _, err := root.Stat(name); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("sync wrote %s: %v", name, err)
		}
	}

	if got := read(t, root, agentsFile); got != "# App\n" {
		t.Errorf("sync wrote AGENTS.md: %q", got)
	}
}

// TestSyncKeepsTheProjectsEntries: the project's own keys, permission
// rules, hooks and MCP servers stay in the files the kit writes into; the
// kit owns only the entries its manifest counts or names. A second sync
// changes nothing, a hand edit of the kit's entries fails the check, and
// an entry the project drops from the harness section leaves the file.
func TestSyncKeepsTheProjectsEntries(t *testing.T) {
	t.Parallel()

	settings := `{
  "env": {"API_URL": "http://localhost:8080"},
  "permissions": {"allow": ["Bash(make test)"], "defaultMode": "acceptEdits"},
  "hooks": {
    "PreToolUse": [{"matcher": "Write", "hooks": [{"type": "command", "command": "./lint.sh"}]}],
    "SessionStart": [{"hooks": [{"type": "command", "command": "./hello.sh"}]}]
  }
}
`
	servers := `{"mcpServers": {"db": {"command": "db-mcp", "args": []}}}`

	root := folder(t, map[string]string{claudeSettingsFile: settings, mcpFile: servers})
	p := project()
	p.Own.Deny = []string{"Read(./private/**)"}

	if err := Sync(root, p, false, io.Discard); err != nil {
		t.Fatalf("sync: %v", err)
	}

	got := read(t, root, claudeSettingsFile)
	for _, want := range []string{`"API_URL"`, `"Bash(make test)"`, `"acceptEdits"`, `"./lint.sh"`, `"./hello.sh"`, `"Read(./private/**)"`, KitBinary, `"//kit"`} {
		if !strings.Contains(got, want) {
			t.Errorf("%s lacks %s:\n%s", claudeSettingsFile, want, got)
		}
	}

	if got := read(t, root, mcpFile); !strings.Contains(got, `"db-mcp"`) || !strings.Contains(got, `"gopls"`) {
		t.Errorf("%s:\n%s", mcpFile, got)
	}

	var out bytes.Buffer
	if err := Sync(root, p, false, &out); err != nil || strings.Contains(out.String(), "wrote") {
		t.Fatalf("a second sync: %v\n%s", err, out.String())
	}

	if err := Sync(root, p, true, io.Discard); err != nil {
		t.Fatalf("check: %v", err)
	}

	edited := strings.Replace(read(t, root, claudeSettingsFile), `"Read(./private/**)"`, `"Read(./privat/**)"`, 1)
	if err := root.WriteFile(claudeSettingsFile, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Sync(root, p, true, io.Discard); err == nil || !strings.Contains(err.Error(), claudeSettingsFile) {
		t.Errorf("check after an edit of the kit's rule: %v", err)
	}

	p.Own.Deny = nil
	if err := Sync(root, p, false, io.Discard); err != nil {
		t.Fatal(err)
	}

	got = read(t, root, claudeSettingsFile)
	if strings.Contains(got, "./privat") || strings.Contains(got, "./private") || !strings.Contains(got, `"Bash(make test)"`) {
		t.Errorf("after the section dropped its rule:\n%s", got)
	}

	if err := Sync(root, p, true, io.Discard); err != nil {
		t.Errorf("check after the second sync: %v", err)
	}
}

// TestSyncRefusesAServerOfTheKitsName: a project's server with the name of
// a kit's server is not overwritten.
func TestSyncRefusesAServerOfTheKitsName(t *testing.T) {
	t.Parallel()

	servers := `{"mcpServers": {"gopls": {"command": "my-gopls", "args": []}}}`
	root := folder(t, map[string]string{mcpFile: servers})

	if err := Sync(root, project(), false, io.Discard); err == nil || !strings.Contains(err.Error(), "gopls") {
		t.Errorf("sync: %v", err)
	}

	if got := read(t, root, mcpFile); got != servers {
		t.Errorf("sync changed %s to %s", mcpFile, got)
	}
}

// TestSyncLeavesAFileWithNothingOfTheKits: with no server of the kit's,
// the project's .mcp.json stays as it is.
func TestSyncLeavesAFileWithNothingOfTheKits(t *testing.T) {
	t.Parallel()

	servers := `{"mcpServers": {"db": {"command": "db-mcp", "args": []}}}`
	root := folder(t, map[string]string{mcpFile: servers})

	if err := Sync(root, &Project{}, false, io.Discard); err != nil {
		t.Fatal(err)
	}

	if got := read(t, root, mcpFile); got != servers {
		t.Errorf("sync changed %s to %s", mcpFile, got)
	}
}

// TestSettingsNameTheClaudeCodeVersion: the hooks need onFailure and
// PreSkillShellCommand, so the section names the version that has both.
func TestSettingsNameTheClaudeCodeVersion(t *testing.T) {
	t.Parallel()

	files, err := Render(project())
	if err != nil {
		t.Fatal(err)
	}

	section := string(files[len(files)-1].Data)
	for _, want := range []string{"v2.1.332", "code.claude.com/docs/en/hooks#preskillshellcommand", "code.claude.com/docs/en/hooks#block-the-action-when-a-hook-fails"} {
		if !strings.Contains(section, want) {
			t.Errorf("the AGENTS.md section lacks %s", want)
		}
	}

	settings, err := claudeSettings(project())
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(settings), `"matcher": "Bash|PowerShell|Read|Grep"`) {
		t.Errorf("the guard's matcher:\n%s", settings)
	}
}

// TestSyncKeepsTheProjectsText: the project's text around the kit's section
// of AGENTS.md stays as it is.
func TestSyncKeepsTheProjectsText(t *testing.T) {
	t.Parallel()

	p := project()

	files, err := Render(p)
	if err != nil {
		t.Fatal(err)
	}

	section := string(files[len(files)-1].Data)

	for _, c := range []struct{ name, have, want string }{
		{"no file", "", section},
		{"no section", "# App\n\nRead docs/.\n", "# App\n\nRead docs/.\n\n" + section},
		{"an old section", "# App\n\n" + beginPrefix + " old -->\nold\n" + sectionEnd + "\n\n## Ours\n", "# App\n\n" + section + "\n## Ours\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{}
			if c.have != "" {
				files[agentsFile] = c.have
			}

			root := folder(t, files)
			if err := Sync(root, p, false, io.Discard); err != nil {
				t.Fatal(err)
			}

			if got := read(t, root, agentsFile); got != c.want {
				t.Errorf("AGENTS.md:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// TestSyncRefusesBrokenMarkers: two sections, or an end before the begin,
// leave the kit no place to write.
func TestSyncRefusesBrokenMarkers(t *testing.T) {
	t.Parallel()

	for _, have := range []string{
		beginPrefix + " -->\n" + sectionEnd + "\n" + beginPrefix + " -->\n" + sectionEnd + "\n",
		sectionEnd + "\n" + beginPrefix + " -->\n",
		beginPrefix + " -->\nno end\n",
		"text " + beginPrefix + " -->\n" + sectionEnd + "\n",
	} {
		root := folder(t, map[string]string{agentsFile: have})

		if err := Sync(root, project(), false, io.Discard); err == nil || !strings.Contains(err.Error(), agentsFile) {
			t.Errorf("%q: %v", have, err)
		}

		if got := read(t, root, agentsFile); got != have {
			t.Errorf("sync changed AGENTS.md to %q", got)
		}
	}
}

// TestSyncNeedsClaudeToReadAgents: a CLAUDE.md that does not import
// AGENTS.md hides it from Claude Code.
func TestSyncNeedsClaudeToReadAgents(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name, claude string
		fails        bool
	}{
		{"import", "# Notes\n\n@AGENTS.md\n", false},
		{"no import", "# Notes\n\nSee AGENTS.md.\n", true},
		{"an import in a sentence", "Read @AGENTS.md first.\n", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			root := folder(t, map[string]string{claudeMD: c.claude})
			err := Sync(root, project(), false, io.Discard)

			if c.fails != (err != nil) {
				t.Errorf("sync: %v", err)
			}

			if got := read(t, root, claudeMD); got != c.claude {
				t.Errorf("sync changed CLAUDE.md to %q", got)
			}
		})
	}

	root := folder(t, nil)
	if err := root.Symlink(agentsFile, claudeMD); err != nil {
		t.Fatal(err)
	}

	if err := Sync(root, project(), false, io.Discard); err != nil {
		t.Errorf("CLAUDE.md as a link to AGENTS.md: %v", err)
	}
}

// TestSyncHoldsTheBudget: what every agent reads on every turn fits the
// budget.
func TestSyncHoldsTheBudget(t *testing.T) {
	t.Parallel()

	p := project()
	p.Own.Budget = 4000

	root := folder(t, map[string]string{claudeMD: "@AGENTS.md\n\n" + strings.Repeat("Say less.\n", 400)})

	err := Sync(root, p, false, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "over the budget of 4000") {
		t.Errorf("sync: %v", err)
	}
}
