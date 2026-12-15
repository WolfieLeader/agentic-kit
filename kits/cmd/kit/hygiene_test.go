package main

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// fixture reads a project under testdata/hygiene into a map of its files.
func fixture(t *testing.T, name string) map[string]string {
	t.Helper()

	files := map[string]string{}
	top := filepath.Join("testdata", "hygiene", name)

	err := filepath.WalkDir(top, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(top, path)
		files[filepath.ToSlash(rel)] = string(data)

		return err
	})
	if err != nil {
		t.Fatalf("read the fixture %s: %v", name, err)
	}

	return files
}

// runStep runs one step over the files and returns what it printed and
// whether it failed.
func runStep(t *testing.T, stepName string, files map[string]string) (string, bool) {
	t.Helper()

	dir := repository(t, ".", files)

	c, err := newChecker(t.Context(), dir, false, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	var out bytes.Buffer

	err = c.run(t.Context(), only(stepName), &out)

	return out.String(), err != nil
}

// TestStaticStepsFindEveryDefect runs the steps that read the module's files
// over a project that breaks each of their rules once, and over one that keeps
// them. Each finding is named by where it is and what it says.
func TestStaticStepsFindEveryDefect(t *testing.T) {
	tests := map[string][]string{
		"test files": {
			".testcontainers.properties:1: it turns Ryuk off",
			"ci.env:1: it turns Ryuk off",
			"internal/orders/orders.go:9: starts a goroutine, and no test file without a build tag calls goleak.VerifyTestMain",
			"internal/accounts/accounts.go:9: starts a goroutine",
			"internal/accounts/db_integration_test.go: its build line is true with neither integration nor e2e set",
			"internal/accounts/db_integration_test.go:19: image \"postgres:18-alpine\" is not pinned by digest",
			"internal/accounts/db_integration_test.go:20: image \"valkey/valkey:9.0\" is not pinned by digest",
			"internal/accounts/db_integration_test.go:21: the image is not a string constant",
			"internal/accounts/store_integration_test.go: it is named for the integration or e2e lane and has no //go:build line",
			"internal/accounts/accounts_test.go: it is behind the integration or e2e tag: name it",
		},
		"architecture": {
			"cmd/tool: the package is in no folder layout.folders declares",
			"cmd/tool: the package has no doc.go",
			"internal/orders: the package has no doc.go",
			"internal/orders imports internal/accounts: slice internal/orders imports slice internal/accounts only through an edge",
			"agentic-kit.yaml: layout.edges lets internal/billing import internal/accounts, and no package of it does",
		},
	}

	for stepName, want := range tests {
		t.Run(stepName, func(t *testing.T) {
			alone(t)

			out, failed := runStep(t, stepName, fixture(t, "flagged"))
			if !failed {
				t.Fatalf("%s passed the flagged project:\n%s", stepName, out)
			}

			lines := slices.DeleteFunc(strings.Split(strings.TrimSpace(out), "\n")[1:], func(line string) bool { return strings.TrimSpace(line) == "" })
			if len(lines) != len(want) {
				t.Errorf("%d findings, want %d:\n%s", len(lines), len(want), out)
			}

			for _, finding := range want {
				if !strings.Contains(out, finding) {
					t.Errorf("no finding %q in:\n%s", finding, out)
				}
			}

			if out, failed = runStep(t, stepName, fixture(t, "clean")); failed || !strings.HasPrefix(out, "ok") {
				t.Errorf("%s failed the clean project:\n%s", stepName, out)
			}
		})
	}
}

// TestArchitectureNeedsALayout skips the step for a project that declares none.
func TestArchitectureNeedsALayout(t *testing.T) {
	alone(t)

	files := fixture(t, "clean")
	files[kit.ProjectFile] = "go:\n  role: service\n  build-tags: [integration, e2e]\n"

	if out, _ := runStep(t, "architecture", files); out != "skip  architecture: agentic-kit.yaml declares no layout\n" {
		t.Errorf("got %q", out)
	}
}

// TestCheckRunsDeadcode finds a function nothing calls, keeps one the project
// names with its reason, refuses a name that keeps nothing, and leaves a
// library alone.
func TestCheckRunsDeadcode(t *testing.T) {
	main := "// Command app adds.\npackage main\n\nfunc main() { _ = add(1, 2) }\n\nfunc add(a, b int) int { return a + b }\n\nfunc unused() {}\n"
	tests := []struct {
		name, project, said string
		failed              bool
	}{
		{"dead", "go:\n  role: cli\n", "main.go:8:6: unused is called by no main package and no test", true},
		{"kept", "go:\n  role: cli\n  unreachable:\n    - func: ^example\\.com/app\\.unused$\n      why: A plugin calls it by name.\n", "ok    deadcode", false},
		{"stale", "go:\n  role: cli\n  unreachable:\n    - func: ^example\\.com/app\\.unused$\n      why: A plugin calls it by name.\n    - func: ^example\\.com/app\\.gone$\n      why: It was removed.\n", "unreachable 2 (^example\\.com/app\\.gone$) matches no dead function", true},
		{"library", "go:\n  role: library\n", "skip  deadcode: a library's exported functions are for other modules to call", false},
	}

	deadcodeOnPath(t)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			alone(t)

			out, failed := runStep(t, "deadcode", map[string]string{
				"go.mod": "module example.com/app\n\ngo 1.27.0\n", kit.ProjectFile: tt.project, "main.go": main,
			})
			if failed != tt.failed || !strings.Contains(out, tt.said) {
				t.Errorf("failed %v, want %v; want %q in:\n%s", failed, tt.failed, tt.said, out)
			}
		})
	}
}

// deadcodeOnPath builds the deadcode the kit's go.mod pins and puts it on
// PATH, where the step finds it in a project that does not list it as a tool.
func deadcodeOnPath(t *testing.T) {
	t.Helper()

	bin := t.TempDir()

	build := exec.CommandContext(t.Context(), "go", "build", "-o", filepath.Join(bin, "deadcode"), "golang.org/x/tools/cmd/deadcode")
	build.Dir = filepath.Join("..", "..", "..")

	if said, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build deadcode: %v\n%s", err, said)
	}

	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// TestGoTestFailsWhatTestedLess runs the go test step over packages whose
// tests pass while testing less than they claim: a skip, a package of test
// files where no test runs, a benchmark that fails, and a test that hangs.
func TestGoTestFailsWhatTestedLess(t *testing.T) {
	test := func(body string) string {
		return "package app_test\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nvar _ = time.Second\n\n" + body
	}

	tests := []struct {
		name, project, file, content, said string
		failed                             bool
	}{
		{"skip", "", "skip_test.go", test("func TestLater(t *testing.T) { t.Skip(\"needs a database\") }\n"), "skip_test.go:10: needs a database", true},
		{"allowed skip", "  skips:\n    - test: ^TestLater$\n      why: The database runs in another lane.\n", "skip_test.go", test("func TestLater(t *testing.T) { t.Skip(\"needs a database\") }\n"), "ok    go test", false},
		{"no test", "", "helpers/helpers_test.go", "package helpers\n\nfunc helper() {}\n", "example.com/app/helpers: no test ran, and the package has test files", true},
		{"benchmark only", "", "bench/bench_test.go", "package bench\n\nimport \"testing\"\n\nfunc BenchmarkNothing(b *testing.B) {\n\tfor b.Loop() {\n\t}\n}\n", "ok    go test", false},
		{"broken benchmark", "", "bench/bench_test.go", "package bench\n\nimport \"testing\"\n\nfunc BenchmarkBroken(b *testing.B) { b.Fatal(\"broken\") }\n", "--- FAIL: BenchmarkBroken", true},
		{"hang", "  test-timeout:\n    duration: 2s\n    why: The test is meant to hang.\n", "hang_test.go", test("func TestHang(t *testing.T) { time.Sleep(time.Minute) }\n"), "panic: test timed out after 2s", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			alone(t)

			files := passing()
			files[kit.ProjectFile] = strings.Replace(files[kit.ProjectFile], "  role: library\n", "  role: library\n"+tt.project, 1)
			files[tt.file] = tt.content

			out, failed := runStep(t, "go test", files)
			if failed != tt.failed || !strings.Contains(out, tt.said) {
				t.Errorf("failed %v, want %v; want %q in:\n%s", failed, tt.failed, tt.said, out)
			}
		})
	}
}

// TestNoteDoesNotFail prints a step's note and passes the run.
func TestNoteDoesNotFail(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	noting := kitStep{"release age", false, func(*checker, context.Context) error { return step.Note("an exception has ended") }}
	if err := new(checker).run(t.Context(), []kitStep{noting}, &out); err != nil {
		t.Errorf("a note failed the run: %v", err)
	}

	if want := "note  release age\n      an exception has ended\n"; out.String() != want {
		t.Errorf("printed %q, want %q", out.String(), want)
	}
}

// TestKitSyncRemovesEndedReleases runs kit sync and kit sync -check over a
// project with an exception that ended long ago: the check leaves the file,
// and the sync takes the entry out.
func TestKitSyncRemovesEndedReleases(t *testing.T) {
	t.Parallel()

	project := "go:\n  role: cli\n  new-releases:\n    - module: golang.org/x/net\n      version: v0.1.0\n" +
		"      published: 2020-01-01T00:00:00Z\n      why: It fixed a hole.\n"
	dir := t.TempDir()

	for name, data := range map[string]string{"go.mod": "module example.com/app\n\ngo 1.27.0\n", "agentic-kit.yaml": project} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var out bytes.Buffer

	_ = run(t.Context(), []string{"sync", "-check"}, dir, &out)

	if got, _ := os.ReadFile(filepath.Join(dir, "agentic-kit.yaml")); string(got) != project {
		t.Errorf("kit sync -check changed agentic-kit.yaml:\n%s", got)
	}

	if err := run(t.Context(), []string{"sync"}, dir, &out); err != nil {
		t.Fatalf("kit sync: %v\n%s", err, out.String())
	}

	if got, _ := os.ReadFile(filepath.Join(dir, "agentic-kit.yaml")); string(got) != "go:\n  role: cli\n" {
		t.Errorf("kit sync left:\n%s", got)
	}

	if want := "removed golang.org/x/net v0.1.0 from new-releases in agentic-kit.yaml: it is 7 days old\n"; !strings.Contains(out.String(), want) {
		t.Errorf("kit sync said:\n%s\nwant %q", out.String(), want)
	}
}

// TestAuditChecksReleaseAge asks the module proxy for the release time of a
// project's requirement, which is old enough.
func TestAuditChecksReleaseAge(t *testing.T) {
	if os.Getenv("KIT_ONLINE") == "" {
		t.Skip("needs the network: set KIT_ONLINE=1")
	}

	alone(t)

	files := passing()
	files["go.mod"] = "module example.com/app\n\ngo 1.27.0\n\nrequire go.uber.org/goleak v1.3.0\n"

	if out, failed := runStep(t, "release age", files); failed {
		t.Errorf("a release from 2023 failed:\n%s", out)
	}
}
