package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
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
func runStep(t *testing.T, step string, files map[string]string) (string, bool) {
	t.Helper()

	dir := repository(t, ".", files)

	c, err := newChecker(t.Context(), dir, false, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	var out bytes.Buffer

	err = c.run(t.Context(), only(step), &out)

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

	for step, want := range tests {
		t.Run(step, func(t *testing.T) {
			alone(t)

			out, failed := runStep(t, step, fixture(t, "flagged"))
			if !failed {
				t.Fatalf("%s passed the flagged project:\n%s", step, out)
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

			if out, failed = runStep(t, step, fixture(t, "clean")); failed || !strings.HasPrefix(out, "ok") {
				t.Errorf("%s failed the clean project:\n%s", step, out)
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

// TestReleaseAge fails on a release younger than kit.ReleaseAge that no
// exception names, and on an exception that names nothing young.
func TestReleaseAge(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	day := func(d int) *time.Time { at := now.AddDate(0, 0, -d); return &at }
	releases := []moduleRelease{
		{Path: "example.com/old", Version: "v1.0.0", Time: day(30)},
		{Path: "example.com/young", Version: "v1.1.0", Time: day(2)},
		{Path: "example.com/fix", Version: "v2.0.1", Time: day(1)},
	}
	accepted := []kit.NewRelease{
		{Module: "example.com/fix", Version: "v2.0.1", Why: "It fixes a vulnerability."},
		{Module: "example.com/old", Version: "v1.0.0", Why: "It was young once."},
	}

	err := releasedBefore(releases, accepted, now)
	if err == nil {
		t.Fatal("no error")
	}

	want := "example.com/young v1.1.0 was published 2026-12-13, under 7 days ago, and a compromised release is usually pulled within days: " +
		"require the release before it, or list it under new-releases in agentic-kit.yaml with the reason, such as the vulnerability it fixes\n" +
		"agentic-kit.yaml: new-releases 2 (example.com/old v1.0.0) names no release under 7 days old that go.mod requires: remove it"
	if err.Error() != want {
		t.Errorf("got:\n%s\nwant:\n%s", err, want)
	}

	if err = releasedBefore(releases[:1], nil, now); err != nil {
		t.Errorf("an old release failed: %v", err)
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
