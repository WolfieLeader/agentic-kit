package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The files of a project that passes every check: a Go module of the library
// role, and one file for each tool that is not about Go.
func passing() map[string]string {
	return map[string]string{
		"go.mod":           "module example.com/app\n\ngo 1.27.0\n",
		"agentic-kit.yaml": "go:\n  role: library\n",
		"app.go":           "// Package app adds numbers.\npackage app\n\n// Add returns the sum of a and b.\nfunc Add(a, b int) int { return a + b }\n",
		"app_test.go": "package app_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/app\"\n)\n\n" +
			"func TestAdd(t *testing.T) {\n\tt.Parallel()\n\n\tif got := app.Add(1, 2); got != 3 {\n\t\tt.Errorf(\"Add(1, 2) = %d, want 3\", got)\n\t}\n}\n",
		"README.md": "# app\n\nAdds numbers.\n",
		".github/workflows/ci.yml": "name: CI\n\non:\n  pull_request:\n\npermissions:\n  contents: read\n\njobs:\n  test:\n    name: Test\n" +
			"    runs-on: ubuntu-24.04\n    steps:\n      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1\n" +
			"        with:\n          persist-credentials: false\n      - run: go test ./...\n",
		"build.sh":   "#!/bin/sh\nset -eu\n\nif [ \"${1:-}\" = fast ]; then\n\tgo build ./...\nfi\n",
		"Dockerfile": "FROM scratch\nCOPY app /app\nENTRYPOINT [\"/app\"]\n",
		"Makefile":   ".PHONY: all clean test\n\nall: test\n\nclean:\n\tgo clean\n\ntest:\n\tgo test ./...\n",
	}
}

// git runs git in dir with no configuration but the repository's own, so the
// test does not depend on the machine's hooks, identity or signing.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com")

	if said, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, said)
	}
}

// repository writes the files into a new git repository, renders the
// project's configuration in the folder within, and commits everything.
func repository(t *testing.T, within string, files map[string]string) string {
	t.Helper()

	dir := folder(t, files)
	git(t, dir, "init", "-q", "-b", "main")

	if out, err := kitSync(t, filepath.Join(dir, within)); err != nil {
		t.Fatalf("kit sync: %v\n%s", err, out)
	}

	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Start")

	return dir
}

// failures returns the steps a run printed as failed.
func failures(printed string) []string {
	var failed []string

	for line := range strings.Lines(printed) {
		if name, is := strings.CutPrefix(line, "FAIL  "); is {
			failed = append(failed, strings.TrimSpace(name))
		}
	}

	return failed
}

// secret returns a string of the form of a GitHub access token. It is made
// here, so that no file of this repository holds one.
func secret() string {
	sum := sha256.Sum256([]byte("kit check"))

	return "ghp_" + strings.ToUpper(hex.EncodeToString(sum[:8])) + hex.EncodeToString(sum[8:18])
}

// The tests that run golangci-lint are not parallel: it holds a lock, and a
// second run at the same time fails.

// TestCheckPasses runs the fast checks over a project with nothing wrong.
// Every tool must have had something to read.
func TestCheckPasses(t *testing.T) {
	dir := repository(t, ".", passing())

	var out bytes.Buffer
	if err := run(t.Context(), []string{"check", "-fast"}, dir, &out); err != nil {
		t.Fatalf("kit check -fast: %v\n%s", err, out.String())
	}

	if strings.Contains(out.String(), "skip") {
		t.Errorf("a step had nothing to check:\n%s", out.String())
	}
}

// TestCheckFindsOneDefectPerTool plants one defect at a time. The step of
// its tool must fail, and no other.
func TestCheckFindsOneDefectPerTool(t *testing.T) {
	workflow := passing()[".github/workflows/ci.yml"]

	tests := []struct {
		step, file, content string
	}{
		{"kit sync", ".golangci.yml", "version: \"2\"\n"},
		{"golangci-lint", "lost.go", "package app\n\nimport \"os\"\n\n// Lost drops an error.\nfunc Lost() { os.Remove(\"x\") }\n"},
		{"gitleaks", "deploy.env", "GITHUB_TOKEN=" + secret() + "\n"},
		// The word is misspelled here in two halves, so that this file has no misspelling.
		{"typos", "README.md", "# app\n\nAdds the numbers it rec" + "ieves.\n"},
		{"actionlint", ".github/workflows/ci.yml", strings.Replace(workflow, "ubuntu-24.04", "ubuntu-99.04", 1)},
		{"zizmor", ".github/workflows/ci.yml", strings.Replace(workflow, "        with:\n          persist-credentials: false\n", "", 1)},
		{"shellcheck", "build.sh", "#!/bin/sh\nset -eu\n\ngo build $1\n"},
		{"shfmt", "build.sh", "#!/bin/sh\nset -eu\n\nif [ \"${1:-}\" = fast ]; then\n    go build ./...\nfi\n"},
		{"hadolint", "Dockerfile", "FROM ubuntu:latest\nCOPY app /app\nENTRYPOINT [\"/app\"]\n"},
		{"checkmake", "Makefile", "all: test\n\nclean:\n\tgo clean\n\ntest:\n\tgo test ./...\n"},
	}

	for _, tt := range tests {
		t.Run(tt.step, func(t *testing.T) {
			dir := repository(t, ".", passing())
			write(t, dir, tt.file, tt.content)
			// The fast run reads the secrets of what is staged.
			git(t, dir, "add", "-A")

			var out bytes.Buffer

			err := run(t.Context(), []string{"check", "-fast"}, dir, &out)
			if got := failures(out.String()); err == nil || !slices.Equal(got, []string{tt.step}) {
				t.Errorf("failed steps: %v (%v), want %s alone\n%s", got, err, tt.step, out.String())
			}

			if strings.Contains(out.String(), secret()) {
				t.Error("the output holds the secret")
			}
		})
	}
}

// only returns the steps with the given names.
func only(names ...string) []step {
	return slices.DeleteFunc(steps(), func(s step) bool { return !slices.Contains(names, s.name) })
}

// TestCheckRunsTheProject covers the steps of the full run that need no
// network: each passes on the project as it is, and fails on its defect.
func TestCheckRunsTheProject(t *testing.T) {
	files := passing()
	files["gen.go"] = "package app\n\n//go:generate sh -c \"printf '// Package app adds numbers.\\\\npackage app\\\\n' > doc.go\"\n"
	files["doc.go"] = "// Package app adds numbers.\npackage app\n"
	files["app.go"] = "package app\n\n// Add returns the sum of a and b.\nfunc Add(a, b int) int { return a + b }\n"

	names := []string{"go mod tidy", "go generate", "go test"}

	tests := []struct {
		step, file, content string
	}{
		{"", "README.md", files["README.md"]},
		{"go mod tidy", "go.mod", "module example.com/app\n\ngo 1.27.0\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n"},
		{"go generate", "doc.go", "// Package app adds.\npackage app\n"},
		{"go test", "race_test.go", "package app_test\n\nimport (\n\t\"sync\"\n\t\"testing\"\n)\n\n" +
			"func TestRace(t *testing.T) {\n\tvar wg sync.WaitGroup\n\n\tn := 0\n\n\tfor range 2 {\n\t\twg.Go(func() { n++ })\n\t}\n\n\twg.Wait()\n\tt.Log(n)\n}\n"},
	}

	for _, tt := range tests {
		t.Run("defect in "+tt.step, func(t *testing.T) {
			dir := repository(t, ".", files)
			write(t, dir, "dep/go.mod", "module example.com/dep\n\ngo 1.27.0\n")
			write(t, dir, tt.file, tt.content)

			c, err := newChecker(t.Context(), dir, false)
			if err != nil {
				t.Fatalf("read the repository: %v", err)
			}

			var out bytes.Buffer

			err = c.run(t.Context(), only(names...), &out)

			var want []string
			if tt.step != "" {
				want = []string{tt.step}
			}

			if got := failures(out.String()); (err == nil) != (want == nil) || !slices.Equal(got, want) {
				t.Errorf("failed steps: %v (%v), want %v\n%s", got, err, want, out.String())
			}
		})
	}
}

// TestCheckSkipsWhatIsNotThere runs the checks over a project with no file
// for the build-file linters.
func TestCheckSkipsWhatIsNotThere(t *testing.T) {
	files := passing()
	for _, name := range []string{".github/workflows/ci.yml", "build.sh", "Dockerfile", "Makefile"} {
		delete(files, name)
	}

	dir := repository(t, ".", files)

	var out bytes.Buffer
	if err := run(t.Context(), []string{"check", "-fast"}, dir, &out); err != nil {
		t.Fatalf("kit check -fast: %v\n%s", err, out.String())
	}

	for _, step := range []string{"actionlint", "zizmor", "shellcheck", "shfmt", "hadolint", "checkmake"} {
		if !strings.Contains(out.String(), "skip  "+step+": ") {
			t.Errorf("%s was not skipped:\n%s", step, out.String())
		}
	}
}

// TestCheckNeedsARepository checks the message outside a git repository.
func TestCheckNeedsARepository(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	err := run(t.Context(), []string{"check"}, folder(t, passing()), &out)
	if err == nil || !strings.Contains(err.Error(), "the project is not in a git repository") {
		t.Errorf("kit check outside a repository: %v", err)
	}
}

// TestAdoptedProjectReportsNewFindings checks the way in for a project with
// code of its own: the findings from before the commit it names do not fail
// the check, and one in a line written after it does.
func TestAdoptedProjectReportsNewFindings(t *testing.T) {
	const lost = "package app\n\nimport \"os\"\n\n// Lost drops an error.\nfunc Lost() { os.Remove(\"x\") }\n"

	files := passing()
	files["old.go"] = lost

	dir := repository(t, ".", files)

	head, err := output(t.Context(), dir, "git", "rev-parse", "HEAD")
	if err != nil {
		t.Fatalf("read the commit: %v", err)
	}

	write(t, dir, "agentic-kit.yaml", "go:\n  role: library\n  adopted: "+strings.TrimSpace(head)+"\n")

	if said, failed := kitSync(t, dir); failed != nil {
		t.Fatalf("kit sync: %v\n%s", failed, said)
	}

	c, err := newChecker(t.Context(), dir, true)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	var out bytes.Buffer
	if err = c.run(t.Context(), only("kit sync", "golangci-lint"), &out); err != nil {
		t.Fatalf("the code from before the commit fails the check: %v\n%s", err, out.String())
	}

	write(t, dir, "new.go", strings.Replace(lost, "Lost", "Dropped", 2))
	out.Reset()

	err = c.run(t.Context(), only("kit sync", "golangci-lint"), &out)
	if err == nil || !strings.Contains(out.String(), "new.go:6") || strings.Contains(out.String(), "old.go") {
		t.Errorf("want the finding in new.go alone: %v\n%s", err, out.String())
	}
}

// TestHooks writes the hooks of a project in a folder of its repository.
func TestHooks(t *testing.T) {
	t.Parallel()

	files := map[string]string{}
	for name, content := range passing() {
		files["services/api/"+name] = content
	}

	dir := repository(t, "services/api", files)
	project := filepath.Join(dir, "services", "api")

	var out bytes.Buffer
	if err := run(t.Context(), []string{"hooks"}, project, &out); err != nil {
		t.Fatalf("kit hooks: %v", err)
	}

	for name, command := range hookRuns() {
		file := filepath.Join(dir, ".git", "hooks", name)

		want := "#!/bin/sh\n" + hookMarker + "\ncd 'services/api' && exec go tool kit " + command + "\n"
		if got := read(t, filepath.Dir(file), name); got != want {
			t.Errorf("the %s hook is %q, want %q", name, got, want)
		}

		if info, err := os.Stat(file); err != nil || info.Mode().Perm()&0o100 == 0 {
			t.Errorf("the %s hook cannot be executed: %v", name, err)
		}
	}

	out.Reset()

	if err := run(t.Context(), []string{"hooks"}, project, &out); err != nil || strings.Count(out.String(), "is up to date") != len(hookRuns()) {
		t.Errorf("a second kit hooks: %v\n%s", err, out.String())
	}
}

// TestHooksLeaveAnotherHookAlone checks that a hook somebody else wrote is
// not replaced, and that the other hook is still written.
func TestHooksLeaveAnotherHookAlone(t *testing.T) {
	t.Parallel()

	const theirs = "#!/bin/sh\nexit 0\n"

	dir := repository(t, ".", passing())
	write(t, dir, ".git/hooks/pre-push", theirs)

	var out bytes.Buffer

	err := run(t.Context(), []string{"hooks"}, dir, &out)
	wantError(t, err, "the pre-push hook was not written by kit hooks: add `go tool kit check` to it")

	if got := read(t, dir, ".git/hooks/pre-push"); got != theirs {
		t.Errorf("the pre-push hook was replaced: %q", got)
	}

	if got := read(t, dir, ".git/hooks/pre-commit"); !strings.Contains(got, "go tool kit check -fast") {
		t.Errorf("the pre-commit hook was not written: %q", got)
	}
}

// TestCheckScansDependencies runs the dependency scan, which asks the Go
// vulnerability database: on a project with no dependency, and on one that
// calls a function with a known vulnerability (GO-2022-1059).
func TestCheckScansDependencies(t *testing.T) {
	if os.Getenv("KIT_ONLINE") == "" {
		t.Skip("needs the network: set KIT_ONLINE=1")
	}

	dir := repository(t, ".", passing())

	c, err := newChecker(t.Context(), dir, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	var out bytes.Buffer
	if err = c.run(t.Context(), only("govulncheck"), &out); err != nil {
		t.Fatalf("a project with no dependency: %v\n%s", err, out.String())
	}

	write(t, dir, "accept.go", "package app\n\nimport \"golang.org/x/text/language\"\n\n"+
		"// Accept reads an Accept-Language header.\nfunc Accept(header string) int {\n\ttags, _, _ := language.ParseAcceptLanguage(header)\n\n\treturn len(tags)\n}\n")
	write(t, dir, "go.mod", "module example.com/app\n\ngo 1.27.0\n\nrequire golang.org/x/text v0.3.7\n")

	if _, err = output(t.Context(), dir, "go", "mod", "tidy"); err != nil {
		t.Fatalf("go mod tidy: %v", err)
	}

	out.Reset()

	err = c.run(t.Context(), only("govulncheck"), &out)
	if err == nil || !strings.Contains(out.String(), "GO-2022-1059") {
		t.Errorf("want the vulnerability reported: %v\n%s", err, out.String())
	}
}
