package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// TestProjectFileRefusesUnknownSections checks that a section no kit reads,
// such as a misspelt one, stops the run instead of leaving its settings unread.
func TestProjectFileRefusesUnknownSections(t *testing.T) {
	t.Parallel()

	dir := folder(t, map[string]string{kit.ProjectFile: "golang:\n  tests: race\n"})

	var out bytes.Buffer

	for _, args := range [][]string{{"check", "-fast"}, {"audit"}, {"fix"}, {"sync", "-check"}} {
		err := run(t.Context(), args, dir, &out)
		wantError(t, err, `no kit reads a section named "golang"`)
	}
}

// TestProjectFileTakesTheDockerSection checks that the Docker kit's section
// passes: a run that refused it would never reach the kit.
func TestProjectFileTakesTheDockerSection(t *testing.T) {
	t.Parallel()

	dir := folder(t, map[string]string{kit.ProjectFile: "docker:\n  targets:\n    - dockerfile: Dockerfile\n      stage: debug\n"})

	if err := hasProjectFile(dir); err != nil {
		t.Errorf("the docker section: %v", err)
	}
}

// TestCheckRunsWithoutGoModule runs kit in a repository with no go.mod: the
// Go kit's steps are skipped, the others run, and a GOFLAGS that go env -w
// wrote does not stop a run that starts no go command.
func TestCheckRunsWithoutGoModule(t *testing.T) {
	dir := repository(t, ".", map[string]string{
		kit.ProjectFile: "docker: {}\n",
		"run.sh":        "#!/bin/sh\nset -eu\n\nprintf '%s\\n' \"$1\"\n",
	})

	t.Setenv("GOENV", filepath.Join(t.TempDir(), "env"))

	if _, err := step.Output(t.Context(), dir, "go", "env", "-w", "GOFLAGS=-run=^$"); err != nil {
		t.Fatalf("go env -w: %v", err)
	}

	if out, err := kitSync(t, dir, "-check"); err != nil || out != "no go.mod here: the Go kit has nothing to write\n" {
		t.Errorf("kit sync -check: %q, %v", out, err)
	}

	c, err := newChecker(t.Context(), dir, false, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	var out bytes.Buffer
	if err = c.run(t.Context(), only("kit sync", "golangci-lint", "kit-vet", "go test", "govulncheck", "shellcheck"), &out); err != nil {
		t.Fatalf("kit check: %v\n%s", err, out.String())
	}

	for _, want := range []string{
		"ok    kit sync\n",
		"skip  golangci-lint: no go.mod here\n",
		"skip  kit-vet: no go.mod here\n",
		"skip  go test: no go.mod here\n",
		"skip  govulncheck: no go.mod here\n",
		"ok    shellcheck\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("want %q in:\n%s", want, out.String())
		}
	}
}

// TestCheckIsOffline checks that no step of kit check asks the network: the
// dependency scans belong to kit audit.
func TestCheckIsOffline(t *testing.T) {
	t.Parallel()

	for _, s := range steps() {
		for _, a := range auditSteps() {
			if s.name == a.name {
				t.Errorf("%s is a step of both kit check and kit audit", s.name)
			}
		}
	}

	for _, name := range []string{"govulncheck", "osv-scanner"} {
		if len(only(name)) != 1 || slices.ContainsFunc(steps(), func(s kitStep) bool { return s.name == name }) {
			t.Errorf("%s must be a step of kit audit alone", name)
		}
	}
}

// TestAuditFindsLockfiles checks which lockfiles the scan reads: none is a
// skip, and one in a testdata folder is test data.
func TestAuditFindsLockfiles(t *testing.T) {
	dir := repository(t, ".", map[string]string{
		kit.ProjectFile:                  "",
		"testdata/app/package-lock.json": "{}\n",
	})

	c, err := newChecker(t.Context(), dir, false, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	var out bytes.Buffer
	if err = c.run(t.Context(), only("osv-scanner"), &out); err != nil {
		t.Fatalf("kit audit: %v\n%s", err, out.String())
	}

	if want := "skip  osv-scanner: the repository has no lockfile osv-scanner reads, other than go.mod\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

// TestAuditIgnoresOSVSettings plants an osv-scanner.toml that ignores every
// known vulnerability of lodash 4.17.20: exceptions live in agentic-kit.yaml
// alone, so the scan still fails.
func TestAuditIgnoresOSVSettings(t *testing.T) {
	if os.Getenv("KIT_ONLINE") == "" {
		t.Skip("needs the network: set KIT_ONLINE=1")
	}

	var ignored strings.Builder
	for _, id := range []string{"GHSA-29mw-wpgm-hmr9", "GHSA-35jh-r3h4-6jhm", "GHSA-r5fr-rjxr-66jc", "GHSA-xxjr-mmjv-4gpg"} {
		ignored.WriteString("[[IgnoredVulns]]\nid = \"" + id + "\"\n\n")
	}

	dir := repository(t, ".", map[string]string{
		kit.ProjectFile:    "",
		"osv-scanner.toml": ignored.String(),
		"package-lock.json": `{"name":"app","lockfileVersion":3,"requires":true,"packages":{` +
			`"":{"name":"app","dependencies":{"lodash":"4.17.20"}},` +
			`"node_modules/lodash":{"version":"4.17.20","resolved":"https://registry.npmjs.org/lodash/-/lodash-4.17.20.tgz"}}}` + "\n",
	})

	c, err := newChecker(t.Context(), dir, false, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	var out bytes.Buffer
	if err = c.run(t.Context(), only("osv-scanner"), &out); err == nil || !strings.Contains(out.String(), "GHSA-35jh-r3h4-6jhm") {
		t.Errorf("want the vulnerability reported despite osv-scanner.toml: %v\n%s", err, out.String())
	}
}
