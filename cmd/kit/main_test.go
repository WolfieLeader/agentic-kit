package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

const project = `go:
  role: service
  choose: [redis]
  exceptions:
    - import: google.golang.org/grpc
      path: ^internal/vendorsdk/
      why: The vendor's client takes grpc dial options.
`

// folder writes files into a new folder and returns it.
func folder(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()

	for name, content := range files {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatalf("create the folder of %s: %v", name, err)
		}

		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	return dir
}

// kitSync runs the command in dir and returns what it printed and its error.
func kitSync(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()

	var out bytes.Buffer

	err := run(t.Context(), append([]string{"sync"}, args...), dir, &out)

	return out.String(), err
}

func read(t *testing.T, dir, name string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}

	return string(data)
}

// write writes a file, and the folders above it.
func write(t *testing.T, dir, name, content string) {
	t.Helper()

	full := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		t.Fatalf("create the folder of %s: %v", name, err)
	}

	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

// wantError fails unless err holds the text.
func wantError(t *testing.T, err error, text string) {
	t.Helper()

	if err == nil || !strings.Contains(err.Error(), text) {
		t.Errorf("got %v, want an error with %q", err, text)
	}
}

// TestSync follows one project: sync writes the configuration, the check
// passes, and the check fails after each way the two files can come apart.
func TestSync(t *testing.T) {
	t.Parallel()

	dir := folder(t, map[string]string{"go.mod": "module example.com/app\n\ngo 1.27.0\n", kit.ProjectFile: project})

	if _, err := kitSync(t, dir, "-check"); err == nil || !strings.Contains(err.Error(), "is missing: run `kit sync`") {
		t.Fatalf("check before the first sync: got %v", err)
	}

	if out, err := kitSync(t, dir); err != nil || out != "wrote .golangci.yml\n" {
		t.Fatalf("sync: %q, %v", out, err)
	}

	synced := read(t, dir, kit.ConfigFile)

	for _, text := range []string{
		kit.ConfigMarker,
		"use github.com/redis/go-redis/v9.",
		`text: ^import 'google\.golang\.org/grpc(/[^']*)?' is not allowed from list 'picks'`,
		"path: ^internal/vendorsdk/",
	} {
		if !strings.Contains(synced, text) {
			t.Errorf("the configuration does not hold %q", text)
		}
	}

	if verify, err := exec.CommandContext(t.Context(), "golangci-lint", "config", "verify", "--config", filepath.Join(dir, kit.ConfigFile)).CombinedOutput(); err != nil {
		t.Errorf("golangci-lint rejects the configuration: %v\n%s", err, verify)
	}

	for _, args := range [][]string{nil, {"-check"}} {
		if out, err := kitSync(t, dir, args...); err != nil || out != ".golangci.yml is up to date\n" {
			t.Errorf("sync %v after a sync: %q, %v", args, out, err)
		}
	}

	// Edited by hand.
	write(t, dir, kit.ConfigFile, strings.Replace(synced, "    - errcheck\n", "", 1))

	_, err := kitSync(t, dir, "-check")
	wantError(t, err, "is not what the kit renders")
	wantError(t, err, `rendered:    "    - errcheck"`)

	if _, err = kitSync(t, dir); err != nil || read(t, dir, kit.ConfigFile) != synced {
		t.Errorf("sync does not restore an edited configuration: %v", err)
	}

	// The project file changed and sync was not run.
	write(t, dir, kit.ProjectFile, "go:\n  role: service\n")

	_, err = kitSync(t, dir, "-check")
	wantError(t, err, "is not what the kit renders")

	if read(t, dir, kit.ConfigFile) != synced {
		t.Error("a check changed the configuration")
	}
}

// TestSyncRefuses gives sync a folder it must not write into, and expects it
// to say why and to leave every file as it was.
func TestSyncRefuses(t *testing.T) {
	t.Parallel()

	const (
		mod    = "module example.com/app\n\ngo 1.27.0\n"
		usable = "go:\n  role: cli\n"
		theirs = "version: \"2\"\n"
	)

	for name, tt := range map[string]struct {
		files map[string]string
		want  string
	}{
		"no go.mod":       {map[string]string{kit.ProjectFile: usable}, "has a go section and there is no go.mod next to it"},
		"no project file": {map[string]string{"go.mod": mod}, "no agentic-kit.yaml here: run kit in the folder of the project's agentic-kit.yaml"},
		"a project file with a mistake": {
			map[string]string{"go.mod": mod, kit.ProjectFile: "go:\n  role: server\n"}, `role is "server"`,
		},
		"a configuration the kit did not write": {
			map[string]string{"go.mod": mod, kit.ProjectFile: usable, kit.ConfigFile: theirs}, "was not written by kit sync",
		},
		"another configuration next to it": {
			map[string]string{"go.mod": mod, kit.ProjectFile: usable, ".golangci.toml": "version = \"2\"\n"},
			"golangci-lint would read .golangci.toml instead of .golangci.yml",
		},
		"another configuration in other letters": {
			map[string]string{"go.mod": mod, kit.ProjectFile: usable, ".Golangci.JSON": "{\"version\": \"2\"}\n"},
			"golangci-lint would read .Golangci.JSON instead of .golangci.yml",
		},
		"a godoclint file next to go.mod": {
			map[string]string{"go.mod": mod, kit.ProjectFile: usable, ".godoclint.yaml": "default: none\n"},
			"godoclint would read .godoclint.yaml instead of .golangci.yml",
		},
		"a godoclint file in a folder below": {
			map[string]string{"go.mod": mod, kit.ProjectFile: usable, "internal/store/.godoclint.yaml": "default: none\n"},
			"godoclint would read internal/store/.godoclint.yaml instead of .golangci.yml",
		},
		"a godoclint file under its other name": {
			map[string]string{"go.mod": mod, kit.ProjectFile: usable, "cmd/app/.Godoc-Lint.json": "{}\n"},
			"godoclint would read cmd/app/.Godoc-Lint.json instead of .golangci.yml",
		},
		"another configuration in a folder below": {
			map[string]string{"go.mod": mod, kit.ProjectFile: usable, "internal/store/.golangci.yaml": theirs},
			"golangci-lint would read internal/store/.golangci.yaml instead of .golangci.yml",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dir := folder(t, tt.files)

			for _, args := range [][]string{nil, {"-check"}} {
				_, err := kitSync(t, dir, args...)
				wantError(t, err, tt.want)
			}

			for file, content := range tt.files {
				if read(t, dir, file) != content {
					t.Errorf("%s was changed", file)
				}
			}

			if _, kept := tt.files[kit.ConfigFile]; !kept {
				if _, err := os.Stat(filepath.Join(dir, kit.ConfigFile)); err == nil {
					t.Errorf("%s was written", kit.ConfigFile)
				}
			}
		})
	}
}

// TestSyncLeavesOtherProjectsAlone checks that a configuration in another
// module, or in a folder of dependencies, does not stop a sync.
func TestSyncLeavesOtherProjectsAlone(t *testing.T) {
	t.Parallel()

	dir := folder(t, map[string]string{
		"go.mod":                               "module example.com/app\n\ngo 1.27.0\n",
		kit.ProjectFile:                        "go:\n  role: library\n",
		"tools/go.mod":                         "module example.com/app/tools\n\ngo 1.27.0\n",
		"tools/.golangci.yaml":                 "version: \"2\"\n",
		"vendor/example.com/dep/.golangci.yml": "version: \"2\"\n",
	})

	if out, err := kitSync(t, dir); err != nil || out != "wrote .golangci.yml\n" {
		t.Errorf("sync: %q, %v", out, err)
	}
}

// TestOtherConfigurationsAreRead checks, with the installed golangci-lint,
// what sync refuses for: a configuration of another type next to
// .golangci.yml is the one that is read, and so is one in the folder
// golangci-lint runs in.
func TestOtherConfigurationsAreRead(t *testing.T) {
	t.Parallel()

	dir := folder(t, map[string]string{
		"go.mod":                        "module example.com/app\n\ngo 1.27.0\n",
		".golangci.yml":                 "version: \"2\"\n",
		"internal/store/.golangci.toml": "version = \"2\"\n",
		"internal/cache/cache.go":       "package cache\n",
	})

	// golangci-lint prints the path on standard error, relative to the folder it runs in.
	path := func(in string) string {
		cmd := exec.CommandContext(t.Context(), "golangci-lint", "config", "path")
		cmd.Dir = filepath.Join(dir, in)

		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("golangci-lint config path: %v\n%s", err, out)
		}

		return strings.TrimSpace(string(out))
	}

	if got := path("."); got != ".golangci.yml" {
		t.Fatalf("with one configuration golangci-lint reads %s", got)
	}

	if got := path("internal/cache"); got != filepath.Join("..", "..", ".golangci.yml") {
		t.Errorf("in a folder without a configuration golangci-lint reads %s", got)
	}

	if got := path("internal/store"); got != ".golangci.toml" {
		t.Errorf("in a folder with its own configuration golangci-lint reads %s", got)
	}

	// Each type is tried before the ones written earlier, and all before yml.
	for _, ext := range []string{"yaml", "toml", "json"} {
		content := map[string]string{"yaml": "version: \"2\"\n", "toml": "version = \"2\"\n", "json": "{\"version\": \"2\"}\n"}[ext]
		write(t, dir, ".golangci."+ext, content)

		if got := path("."); got != ".golangci."+ext {
			t.Errorf("next to .golangci.%s golangci-lint reads %s", ext, got)
		}
	}
}

// TestKitIsInSync runs the check on the kit's own folder: the kit's code is a
// project of the kit.
func TestKitIsInSync(t *testing.T) {
	t.Parallel()

	out, err := kitSync(t, filepath.Join("..", ".."), "-check")
	if err != nil {
		t.Fatalf("kit sync -check at the repository root: %v\n%s", err, out)
	}

	// The Go kit's configuration, and the harness at the top of the
	// repository.
	for _, file := range []string{".golangci.yml", ".claude/settings.json", ".github/workflows/kit.yml", "AGENTS.md"} {
		if !strings.Contains(out, file+" is up to date\n") {
			t.Errorf("kit sync -check did not check %s:\n%s", file, out)
		}
	}
}

// TestUsage checks that anything but a command with its one flag is refused.
func TestUsage(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{nil, {"lint"}, {"sync", "-fix"}, {"sync", "now"}, {"check", "-check"}, {"check", "all"}, {"fix", "-fast"}, {"hooks", "-fast"}} {
		var out bytes.Buffer
		if err := run(t.Context(), args, t.TempDir(), &out); err == nil || err.Error() != usage {
			t.Errorf("kit %v: got %v, want the usage", args, err)
		}
	}
}
