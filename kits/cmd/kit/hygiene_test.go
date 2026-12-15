package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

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

// TestReleaseAge fails on a release younger than kit.ReleaseAge that no
// exception names, on an exception with the wrong published time, and on one
// that names no release. An exception whose release has aged out is a note:
// the audit stays green on the day it ends.
func TestReleaseAge(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	day := func(d int) time.Time { return now.AddDate(0, 0, -d) }
	at := func(d int) *time.Time { t := day(d); return &t }
	fix := kit.NewRelease{Module: "example.com/fix", Version: "v2.0.1", Published: day(1), Why: "It fixes a vulnerability."}
	ended := kit.NewRelease{Module: "github.com/cli/cli", Version: "v2.107.0", Published: day(7), Why: "It was young once."}

	tests := map[string]struct {
		releases []moduleRelease
		accepted []kit.NewRelease
		want     string
		note     bool
	}{
		"old releases pass": {
			releases: []moduleRelease{{Path: "example.com/old", Version: "v1.0.0", Time: at(30)}},
		},
		"a young release fails": {
			releases: []moduleRelease{{Path: "example.com/young", Version: "v1.1.0", Time: at(2)}},
			want: "example.com/young v1.1.0 was published 2026-12-13T12:00:00Z, under 7 days ago, and a compromised release is usually pulled within days: " +
				"require the release before it, or list it under new-releases in agentic-kit.yaml with published: 2026-12-13T12:00:00Z and the reason, " +
				"such as the vulnerability it fixes",
		},
		"an exception takes a young release": {
			releases: []moduleRelease{{Path: "example.com/fix", Version: "v2.0.1", Time: at(1)}},
			accepted: []kit.NewRelease{fix},
		},
		"an exception that aged out is a note": {
			releases: []moduleRelease{{Path: "github.com/cli/cli", Version: "v2.107.0", Time: at(7)}},
			accepted: []kit.NewRelease{ended},
			want:     "agentic-kit.yaml: new-releases 1 (github.com/cli/cli v2.107.0) has ended: the release is 7 days old. kit sync removes it",
			note:     true,
		},
		"an exception with another time fails": {
			releases: []moduleRelease{{Path: "example.com/fix", Version: "v2.0.1", Time: at(2)}},
			accepted: []kit.NewRelease{fix},
			want: "agentic-kit.yaml: new-releases 1 says example.com/fix v2.0.1 was published 2026-12-14T12:00:00Z, " +
				"and it was published 2026-12-13T12:00:00Z: write that",
		},
		"an exception for a version no longer pinned fails": {
			releases: []moduleRelease{{Path: "example.com/fix", Version: "v2.0.2", Time: at(30)}},
			accepted: []kit.NewRelease{fix},
			want:     "agentic-kit.yaml: new-releases 1 (example.com/fix v2.0.1) names no release that go.mod requires or tools/tools.tsv pins: remove it",
		},
		"a release with no time fails": {
			releases: []moduleRelease{{Path: "github.com/a/b", Version: "v1", Error: &moduleError{Err: "the GitHub API answered 404 Not Found for the release"}}},
			want:     "github.com/a/b v1: the GitHub API answered 404 Not Found for the release",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := releasedBefore(tt.releases, tt.accepted, now)

			var noted step.Note

			switch {
			case tt.want == "" && err != nil:
				t.Errorf("failed: %v", err)
			case tt.want == "":
			case err == nil || err.Error() != tt.want:
				t.Errorf("got:\n%v\nwant:\n%s", err, tt.want)
			case errors.As(err, &noted) != tt.note:
				t.Errorf("a note: %v, want %v", !tt.note, tt.note)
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

// TestSyncRemovesEndedReleases takes out the new-releases entries whose
// release is seven days old at a fixed time, and leaves every other line as
// it was.
func TestSyncRemovesEndedReleases(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 16, 23, 22, 27, 0, time.UTC)
	head := "go:\n  role: cli\n  # Releases the audit takes early.\n  new-releases:\n"
	ended := "    - module: golang.org/x/tools\n      version: v0.54.0\n      published: 2026-12-09T23:22:27Z\n" +
		"      why: >\n        kit-vet is built from it.\n\n        It reaches seven days on 2026-12-16.\n"
	young := "    - module: github.com/cli/cli\n      version: v2.107.0\n      published: 2026-12-10T22:12:56Z\n      why: The newest gh.\n"
	tail := "  skips:\n    - test: ^TestOnline$\n      why: It asks the network.\n"

	tests := map[string]struct {
		have, want string
		removed    []string
	}{
		"one of two": {
			have:    head + ended + young + tail,
			want:    head + young + tail,
			removed: []string{"golang.org/x/tools v0.54.0"},
		},
		"the last one, and its key": {
			have:    head + ended + tail,
			want:    "go:\n  role: cli\n  # Releases the audit takes early.\n" + tail,
			removed: []string{"golang.org/x/tools v0.54.0"},
		},
		"none yet": {
			have: head + young + tail,
			want: head + young + tail,
		},
		"a flow list": {
			have: "go:\n  new-releases: [{module: a.b/c, version: v1.0.0, published: 2020-01-01T00:00:00Z, why: Old.}]\n",
			want: "go:\n  new-releases: [{module: a.b/c, version: v1.0.0, published: 2020-01-01T00:00:00Z, why: Old.}]\n",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, removed := withoutEnded([]byte(tt.have), now)
			if string(got) != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}

			if !slices.Equal(removed, tt.removed) {
				t.Errorf("removed %q, want %q", removed, tt.removed)
			}
		})
	}

	// A second before seven days, the entry stays.
	if _, removed := withoutEnded([]byte(head+ended), now.Add(-time.Second)); len(removed) > 0 {
		t.Errorf("removed %q before the release was seven days old", removed)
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

// TestReleaseOf reads the release a pinned download belongs to.
func TestReleaseOf(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		toolchain string
		release   modVersion
		ok        bool
	}{
		"https://github.com/cli/cli/releases/download/v2.107.0/gh_2.107.0_linux_amd64.tar.gz": {
			release: modVersion{Path: "github.com/cli/cli", Version: "v2.107.0"}, ok: true,
		},
		"https://github.com/jqlang/jq/releases/download/jq-1.8.2/jq-linux-amd64": {
			release: modVersion{Path: "github.com/jqlang/jq", Version: "jq-1.8.2"}, ok: true,
		},
		"https://releases.hashicorp.com/terraform/1.17.3/terraform_1.17.3_linux_amd64.zip": {
			release: modVersion{Path: "github.com/hashicorp/terraform", Version: "v1.17.3"}, ok: true,
		},
		"https://nodejs.org/dist/v26.15.0/node-v26.15.0-linux-x64.tar.gz": {
			release: modVersion{Path: "github.com/nodejs/node", Version: "v26.15.0"}, ok: true,
		},
		"https://get.helm.sh/helm-v4.3.3-linux-amd64.tar.gz": {
			release: modVersion{Path: "github.com/helm/helm", Version: "v4.3.3"}, ok: true,
		},
		"https://get.helm.sh/helm-v4.3.3-linux-amd64.tar.gz.sha256sum": {
			release: modVersion{Path: "github.com/helm/helm", Version: "v4.3.3"}, ok: true,
		},
		"https://get.helm.sh/index.yaml":                                 {},
		"https://go.dev/dl/go1.27.5.linux-arm64.tar.gz":                  {toolchain: "golang.org/toolchain@v0.0.1-go1.27.5.linux-arm64", ok: true},
		"https://example.com/tool.tar.gz":                                {},
		"http://github.com/cli/cli/releases/download/v2.107.0/gh.tar.gz": {},
		"https://github.com/cli/cli/archive/v2.107.0.tar.gz":             {},
	}

	for download, tt := range tests {
		toolchain, release, ok := releaseOf(download)
		if toolchain != tt.toolchain || release != tt.release || ok != tt.ok {
			t.Errorf("releaseOf(%s) = %q, %v, %v; want %q, %v, %v", download, toolchain, release, ok, tt.toolchain, tt.release, tt.ok)
		}
	}
}

// TestGithubReleases reads each release's publish time from the GitHub API,
// with the token, and reports a release the API does not have.
func TestGithubReleases(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Header.Get("Authorization") != "Bearer secret":
			w.WriteHeader(http.StatusUnauthorized)
		case r.URL.Path == "/repos/cli/cli/releases/tags/v2.107.0":
			_, _ = io.WriteString(w, `{"tag_name":"v2.107.0","published_at":"2026-12-10T22:12:56Z"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)

	got := githubReleases(t.Context(), server.URL, "secret", []modVersion{
		{Path: "github.com/cli/cli", Version: "v2.107.0"},
		{Path: "github.com/cli/cli", Version: "v9.9.9"},
	})

	published := time.Date(2026, 12, 10, 22, 12, 56, 0, time.UTC)
	if len(got) != 2 || got[0].Time == nil || !got[0].Time.Equal(published) || got[0].Error != nil {
		t.Fatalf("first release: %+v", got)
	}

	if got[1].Error == nil || got[1].Error.Err != "the GitHub API answered 404 Not Found for the release" {
		t.Errorf("second release: %+v", got[1])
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
