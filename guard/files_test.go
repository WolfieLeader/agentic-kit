package guard_test

import (
	"strings"
	"testing"

	"github.com/WolfieLeader/agentic-kit/guard"
)

// secretFiles are secret files by base name or path ending, relative to the
// feat repository. homeSecretFiles are relative to the home directory.
var (
	secretFiles = []string{
		".env", ".env.local", ".env.production", ".ENV", ".dev.vars", ".dev.vars.staging",
		"certs/server.pem", "certs/tls.key", "certs/Server.PEM", "cert.p12", "cert.pfx",
		"id_rsa", "keys/id_ed25519", "keys/ID_ECDSA", ".npmrc", ".pypirc", ".netrc",
		"credentials.json", "config/service-account-prod.json", "kubeconfig",
		"deploy/.aws/credentials", "deploy/.docker/config.json",
	}
	homeSecretFiles = []string{".aws/credentials", ".AWS/Credentials", ".docker/config.json", ".ssh/id_ed25519", ".kube/config", ".netrc"}
	// templateFiles hold no secrets and stay readable.
	templateFiles = []string{".env.example", ".env.sample", ".env.template", ".dev.vars.example", "keys/id_rsa.pub"}
	// printers are the commands that print a file.
	printers = []string{"cat", "less", "head -n 5", "tail -n 5", "bat", "sed -n 1p", "awk '{print}'", "base64", "xxd"}
)

// repoSpellings are ways to name a file relative to the feat repository, as
// a shell command and as a file tool path.
func repoSpellings(f *fixture, rel string) (shell, tool []string) {
	abs := f.root + "/feat/" + rel

	shell = []string{rel, "./" + rel, "sub/../" + rel, "../feat/" + rel, abs, `"$PWD/` + rel + `"`, f.root + "/feat/./sub/../" + rel}
	tool = []string{rel, "./" + rel, "sub/../" + rel, abs, f.root + "/feat/./sub/../" + rel}

	return shell, tool
}

func homeSpellings(f *fixture, rel string) (shell, tool []string) {
	shell = []string{"~/" + rel, "$HOME/" + rel, `"$HOME/` + rel + `"`, "${HOME}/" + rel, f.home + "/" + rel, f.home + "/./x/../" + rel}
	tool = []string{"~/" + rel, f.home + "/" + rel, f.home + "/./x/../" + rel}

	return shell, tool
}

// TestSecretSpellings checks every printer and the Read tool on every
// spelling of every secret file, and the templates beside them.
func TestSecretSpellings(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	opts := guard.Options{Cwd: f.dirs["feat"], Home: f.home, Guard: f.guard}

	check := func(rel string, shell, tool []string, want bool) {
		t.Helper()

		for _, s := range shell {
			for _, p := range printers {
				cmd := p + " " + s
				if v := guard.Check(cmd, opts); v.Allowed != want || !want && v.Family != "secrets" {
					t.Errorf("%s: %q gave %+v, want allowed=%v", rel, cmd, v, want)
				}
			}
		}

		for _, s := range tool {
			if v := guard.CheckFile("Read", []string{s}, "", opts); v.Allowed != want || !want && !strings.Contains(v.Reason, ".env.example, or ask the user") {
				t.Errorf("%s: Read %q gave %+v, want allowed=%v", rel, s, v, want)
			}
		}
	}

	for _, rel := range secretFiles {
		shell, tool := repoSpellings(f, rel)
		check(rel, shell, tool, false)
	}

	for _, rel := range homeSecretFiles {
		shell, tool := homeSpellings(f, rel)
		check(rel, shell, tool, false)
	}

	for _, rel := range templateFiles {
		shell, tool := repoSpellings(f, rel)
		check(rel, shell, tool, true)
	}
}

// fileRow is one file tool call and whether the guard must block it.
type fileRow struct {
	tool    string
	path    string
	glob    string
	blocked bool
	// self means the row is blocked as self-protection, not secrets.
	self bool
}

func fileRows() []fileRow {
	return []fileRow{
		{tool: "Read", path: "{root}/feat/.env", blocked: true},
		{tool: "Read", path: "{root}/feat/link.txt", blocked: true},
		{tool: "Read", path: "{root}/feat/escape.txt", blocked: true},
		{tool: "Read", path: "{home}/.ssh/id_ed25519", blocked: true},
		{tool: "Read", path: "~/.aws/credentials", blocked: true},
		{tool: "Read", path: "{root}/outside/.env", blocked: true},
		{tool: "Edit", path: "{root}/feat/.env", blocked: true},
		{tool: "Edit", path: "{root}/feat/.dev.vars", blocked: true},
		{tool: "Write", path: "{root}/feat/.env.local", blocked: true},
		{tool: "Write", path: "{root}/feat/certs/server.key", blocked: true},
		{tool: "MultiEdit", path: "{root}/feat/.npmrc", blocked: true},
		{tool: "NotebookEdit", path: "{root}/feat/service-account.json", blocked: true},
		{tool: "Grep", path: "{root}/feat/.env", blocked: true},
		{tool: "Grep", path: "{root}/feat/kubeconfig", blocked: true},
		{tool: "Grep", path: "{root}/feat", glob: ".env*", blocked: true},
		{tool: "Grep", path: "{root}/feat", glob: "**/*.pem", blocked: true},
		{tool: "Grep", glob: "credentials.json", blocked: true},
		{tool: "Grep", path: "{root}/feat", glob: "*.env*", blocked: true},
		{tool: "Grep", path: "{root}/feat", glob: "{.env,x}", blocked: true},
		{tool: "Write", path: "{root}/feat/.claude/settings.json", blocked: true, self: true},
		{tool: "MultiEdit", path: "{root}/feat/.claude/settings.local.json", blocked: true, self: true},
		{tool: "Edit", path: "{root}/feat/.git/hooks/pre-commit", blocked: true, self: true},
		{tool: "Edit", path: "{root}/feat/.git/config", blocked: true, self: true},
		{tool: "Write", path: "{root}/feat/.githooks/pre-commit", blocked: true, self: true},
		{tool: "Write", path: "{guard}", blocked: true, self: true},
		{tool: "Edit", path: "~/.gitconfig", blocked: true, self: true},
		{tool: "Write", path: "{root}/feat/.claude/notes.md"},
		{tool: "Edit", path: "{root}/feat/.claude/commands/review.md"},
		{tool: "Read", path: "{root}/feat/.git/config"},
		{tool: "Grep", path: "{root}/feat/.git/hooks"},
		{tool: "Read", path: "{root}/feat/.env.example"},
		{tool: "Read", path: "{root}/feat/.env.sample"},
		{tool: "Read", path: "{root}/feat/.env.template"},
		{tool: "Read", path: "{root}/feat/src/main.go"},
		{tool: "Read", path: "{home}/.ssh/id_ed25519.pub"},
		{tool: "Read", path: "{root}/feat/.claude/settings.json"},
		{tool: "Edit", path: "{root}/feat/src/main.go"},
		{tool: "Write", path: "{root}/feat/docs/env.md"},
		{tool: "MultiEdit", path: "{root}/feat/src/app/handler.go"},
		{tool: "NotebookEdit", path: "{root}/feat/notebooks/analysis.ipynb"},
		{tool: "Grep", path: "{root}/feat"},
		{tool: "Grep", path: "{root}/feat/src", glob: "*.go"},
		{tool: "Grep", glob: "*.json"},
		{tool: "Grep"},
	}
}

func TestFileTools(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	opts := guard.Options{Cwd: f.dirs["feat"], Home: f.home, Guard: f.guard}

	for _, r := range fileRows() {
		t.Run(r.tool+" "+r.path+" "+r.glob, func(t *testing.T) {
			t.Parallel()

			v := guard.CheckFile(r.tool, []string{f.expand(r.path)}, r.glob, opts)

			family := "secrets"
			if r.self {
				family = "self-protection"
			}

			switch {
			case r.blocked && (v.Allowed || v.Family != family || !strings.Contains(v.Reason, "ask the user")):
				t.Errorf("got %+v, want blocked by %s with what to do instead", v, family)
			case !r.blocked && !v.Allowed:
				t.Errorf("blocked by [%s] %s, want allowed", v.Family, v.Reason)
			}
		})
	}
}
