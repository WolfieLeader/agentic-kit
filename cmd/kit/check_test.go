package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The files of a project that passes every check: a Go module of the library
// role, and one file for each tool that is not about Go.
func passing() map[string]string {
	return map[string]string{
		"go.mod":           "module example.com/app\n\ngo 1.27.0\n",
		"agentic-kit.yaml": "go:\n  role: library\n  layout:\n    folders: [.]\nterraform:\n  engine: opentofu\n",
		"doc.go":           "// Package app adds numbers.\npackage app\n",
		"app.go":           "package app\n\n// Add returns the sum of a and b.\nfunc Add(a, b int) int { return a + b }\n",
		"app_test.go": "package app_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/app\"\n)\n\n" +
			"func TestAdd(t *testing.T) {\n\tt.Parallel()\n\n\tif got := app.Add(1, 2); got != 3 {\n\t\tt.Errorf(\"Add(1, 2) = %d, want 3\", got)\n\t}\n}\n",
		"README.md":                      "# app\n\nAdds numbers.\n",
		"evals/results/run.json":         sampleResult,
		"evals/results/run.answers.json": sampleAnswers,
		".rumdl.toml":                    "[global]\ndisable = [\"MD013\"]\n",
		"skills/demo/SKILL.md":           "---\nname: demo\ndescription: Example skill.\n---\n\n# Demo\n\nBody.\n",
		".github/workflows/ci.yml": "name: CI\n\non:\n  pull_request:\n\npermissions:\n  contents: read\n\n" +
			"concurrency:\n  group: ${{ github.workflow }}-${{ github.ref }}\n  cancel-in-progress: true\n\njobs:\n  test:\n    name: Test\n" +
			"    runs-on: ubuntu-24.04\n    timeout-minutes: 10\n    steps:\n      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1\n" +
			"        with:\n          persist-credentials: false\n      - run: go tool kit check\n",
		"build.sh":                 "#!/bin/sh\nset -eu\n\nif [ \"${1:-}\" = fast ]; then\n\tgo build ./...\nfi\n",
		"Dockerfile":               "FROM scratch\nCOPY app /app\nUSER 65532:65532\nENTRYPOINT [\"/app\"]\n",
		".dockerignore":            "*\n!app\n",
		"Makefile":                 ".PHONY: all clean test\n\nall: test\n\nclean:\n\tgo clean\n\ntest:\n\tgo test ./...\n",
		"migrations/001_init.sql":  "-- +goose Up\nCREATE TABLE IF NOT EXISTS users (id uuid PRIMARY KEY, email text NOT NULL);\n",
		"db/schema.ts":             "import { bigint, pgTable, timestamp } from \"drizzle-orm/pg-core\";\n\nexport const users = pgTable(\"users\", {\n\tid: bigint({ mode: \"number\" }).primaryKey(),\n\tmade: timestamp({ withTimezone: true }).notNull(),\n});\n",
		"sql/schema.sql":           "CREATE TABLE users (id uuid PRIMARY KEY, name text NOT NULL);\n",
		"sql/query.sql":            "-- name: GetUser :one\nSELECT id, name FROM users WHERE id = $1;\n",
		"sqlc.yaml":                "version: \"2\"\nsql:\n  - engine: postgresql\n    queries: sql/query.sql\n    schema: sql/schema.sql\n    gen:\n      go:\n        package: db\n        out: internal/db\n        sql_package: pgx/v5\n",
		"proto/buf.yaml":           "version: v2\nlint:\n  use:\n    - STANDARD\n",
		"proto/acme/v1/item.proto": "syntax = \"proto3\";\n\npackage acme.v1;\n\nmessage Item {\n  string id = 1;\n}\n",
		"testdata/sample/go.mod":   "module example.com/sample\n\ngo 1.27.0\n",
		"deploy/config.yaml":       "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: app\ndata:\n  mode: fast\n",
		"infra/main.tf": "terraform {\n  required_version = \"1.13.11\"\n\n  backend \"pg\" {}\n}\n\n" +
			"resource \"terraform_data\" \"d\" {\n  input = \"x\"\n}\n",
		"infra/.terraform.lock.hcl": "# No provider: terraform_data is built in.\n",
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
// project's configuration in the folder within, and commits everything as the
// default branch.
func repository(t *testing.T, within string, files map[string]string) string {
	t.Helper()

	dir := folder(t, files)
	git(t, dir, "init", "-q", "-b", "main")
	// Without a configuration git still reads the user's list of ignored files.
	git(t, dir, "config", "core.excludesFile", os.DevNull)

	if out, err := kitSync(t, filepath.Join(dir, within)); err != nil {
		t.Fatalf("kit sync: %v\n%s", err, out)
	}

	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Start")
	// The commit stands for the default branch, as a clone's origin/HEAD names it.
	git(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	git(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")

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

// TestMain runs the tests outside the pull request CI runs them for: its base
// branch exists in no repository a test makes. A test that wants one sets
// GITHUB_BASE_REF itself.
//
// The projects the tests make have no go.mod tool for kit-vet, so they run
// the one on PATH: TestMain builds the repository's own onto PATH first.
func TestMain(m *testing.M) {
	if err := os.Unsetenv("GITHUB_BASE_REF"); err != nil {
		panic(err)
	}

	bin, err := os.MkdirTemp("", "kit-vet")
	if err != nil {
		panic(err)
	}

	// The kit itself too: sync installs it for the agent hooks, and the
	// test binary is not the kit.
	for _, pkg := range []string{"../../kits/go/analyzers/cmd/kit-vet", "."} {
		build := exec.CommandContext(context.Background(), "go", "build", "-o", bin, pkg)
		if said, buildErr := build.CombinedOutput(); buildErr != nil {
			panic(fmt.Sprintf("build %s: %v\n%s", pkg, buildErr, said))
		}
	}

	kitExecutable = func() (string, error) { return filepath.Join(bin, "kit"), nil }

	if err = os.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH")); err != nil {
		panic(err)
	}

	// The test binary exits with m.Run's code when TestMain returns.
	m.Run()

	if err = os.RemoveAll(bin); err != nil {
		panic(err)
	}
}

// alone cuts a test off from the machine: golangci-lint gets a lock of its
// own, in the folder returned, and git reads no configuration but the
// repository's. golangci-lint keeps its lock in the temporary folder, and the
// tests of the package above run it at the same time as these.
func alone(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	return dir
}

// TestCheckWaitsForTheLock holds golangci-lint's lock for longer than the
// five seconds golangci-lint waits for it by itself, as a run in an editor or
// in another terminal does. The check waits its turn.
func TestCheckWaitsForTheLock(t *testing.T) {
	dir := repository(t, ".", passing())

	// golangci-lint v2.16.0, pkg/commands/run.go: the name of the lock, and the five seconds.
	lock, err := os.OpenFile(filepath.Join(alone(t), "golangci-lint.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatalf("create the lock: %v", err)
	}

	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatalf("take the lock: %v", err)
	}

	// Closing the file gives the lock up.
	released := make(chan error, 1)
	time.AfterFunc(6*time.Second, func() { released <- lock.Close() })

	c, err := newChecker(t.Context(), dir, true, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	var out bytes.Buffer
	if err = c.run(t.Context(), only("golangci-lint"), &out); err != nil {
		t.Errorf("the check did not wait for the lock: %v\n%s", err, out.String())
	}

	if err = <-released; err != nil {
		t.Errorf("give the lock up: %v", err)
	}
}

// TestCheckPasses runs the fast checks over a project with nothing wrong.
// Every tool must have had something to read.
func TestCheckPasses(t *testing.T) {
	alone(t)

	dir := repository(t, ".", passing())

	// A skill Claude Code and Codex both read, for the skill mirror step.
	write(t, dir, ".claude/skills/both/SKILL.md", "---\nname: both\ndescription: Example skill for both agents.\n---\n\n# Both\n\nBody.\n")

	if err := os.MkdirAll(filepath.Join(dir, ".agents", "skills"), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink("../../.claude/skills/both", filepath.Join(dir, ".agents", "skills", "both")); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := run(t.Context(), []string{"check", "-fast"}, dir, &out); err != nil {
		t.Fatalf("kit check -fast: %v\n%s", err, out.String())
	}

	// The TypeScript and HTML and CSS kits' steps have their own passing
	// projects.
	for line := range strings.Lines(out.String()) {
		if strings.HasPrefix(line, "skip") && !strings.Contains(line, "has no typescript section") && !strings.Contains(line, "has no html-css section") {
			t.Errorf("a step had nothing to check: %s", line)
		}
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
		{"modules", "tools/go.mod", "module example.com/app/tools\n\ngo 1.27.0\n"},
		{"golangci-lint", "lost.go", "package app\n\nimport \"os\"\n\n// Lost drops an error.\nfunc Lost() { os.Remove(\"x\") }\n"},
		{"kit-vet", "timecmp.go", "package app\n\nimport \"time\"\n\n// Different compares two instants.\nfunc Different(a, b time.Time) bool { return a != b }\n"},
		{"gitleaks", "deploy.env", "GITHUB_TOKEN=" + secret() + "\n"},
		// The word is misspelled here in two halves, so that this file has no misspelling.
		{"typos", "README.md", "# app\n\nAdds the numbers it rec" + "ieves.\n"},
		{"actionlint", ".github/workflows/ci.yml", strings.Replace(workflow, "ubuntu-24.04", "ubuntu-99.04", 1)},
		{"zizmor", ".github/workflows/ci.yml", strings.Replace(workflow, "        with:\n          persist-credentials: false\n", "", 1)},
		{"zizmor", ".github/workflows/ci.yml", workflow + "# zizmor: ignore[artipacked]\n"},
		{"zizmor", ".github/workflows/ci.yml", strings.Replace(workflow, "persist-credentials: false", "persist-credentials: true", 1)},
		{"zizmor", ".github/workflows/ci.yml", strings.Replace(workflow, "  contents: read\n", "  contents: write\n", 1)},
		{"zizmor", ".github/workflows/ci.yml", strings.Replace(workflow, "    runs-on: ubuntu-24.04\n", "    runs-on: ubuntu-24.04\n    container:\n      image: golang:1.27\n", 1)},
		{"zizmor", ".github/workflows/ci.yml", workflow + "        env:\n          TOKEN: ${{ secrets.DEPLOY_TOKEN }}\n"},
		{"zizmor", ".github/workflows/ci.yml", strings.Replace(workflow, "run: go tool kit check", "run: echo \"${{ github.sha }}\"", 1)},
		{"entrypoint", ".github/workflows/ci.yml", strings.Replace(workflow, "run: go tool kit check", "run: go test ./...", 1)},
		{"entrypoint", ".github/workflows/ci.yml", strings.Replace(workflow, "run: go tool kit check", "run: GOFLAGS=-race golangci-lint run", 1)},
		{"entrypoint", ".github/workflows/ci.yml", strings.Replace(strings.Replace(workflow, "name: Test", "name: Check", 1),
			"  pull_request:\n", "  pull_request:\n    paths: [\"**.go\"]\n", 1)},
		{"zizmor", ".github/actions/setup/action.yml", "name: Setup\ndescription: Setup\nruns:\n  using: composite\n  steps:\n    - uses: actions/checkout@v4\n"},
		{"github actions", ".github/workflows/ci.yml", strings.Replace(workflow, "    timeout-minutes: 10\n", "", 1)},
		{"github actions", ".github/dependabot.yml", "version: 2\nupdates:\n  - package-ecosystem: gomod\n    directory: /\n    schedule:\n      interval: weekly\n    cooldown:\n      default-days: 7\n"},
		{"github actions", ".github/zizmor.yml", "rules:\n  artipacked:\n    disable: true\n"},
		{"shellcheck", "build.sh", "#!/bin/sh\nset -eu\n\ngo build $1\n"},
		{"shellcheck", "my build.sh", "#!/bin/sh\nset -eu\n\ngo build $1\n"},
		{"shellcheck", "--version", "#!/bin/sh\nset -eu\n\ngo build $1\n"},
		{"shellcheck", ".github/actions/setup/action.yml", "name: Setup\ndescription: Setup\nruns:\n  using: composite\n  steps:\n    - run: go build $1\n      shell: bash\n"},
		{"typos", "docs/notes.txt", "The port the server rec" + "ieves on.\n"},
		{"docker", "tools/Dockerfile", "FROM scratch\nCOPY app /app\nRUN echo `date`\nUSER 65532:65532\n"},
		{"shfmt", "build.sh", "#!/bin/sh\nset -eu\n\nif [ \"${1:-}\" = fast ]; then\n    go build ./...\nfi\n"},
		{"docker", "Dockerfile", "FROM ubuntu:latest\nCOPY app /app\nUSER 65532:65532\nENTRYPOINT [\"/app\"]\n"},
		{"docker", "Dockerfile", "FROM scratch\nCOPY app /app\nENTRYPOINT [\"/app\"]\n"},
		{"docker", "compose.yaml", "services:\n  app:\n    build: .\n    privileged: true\n"},
		{"checkmake", "Makefile", "all: test\n\nclean:\n\tgo clean\n\ntest:\n\tgo test ./...\n"},
		{"lychee", "README.md", "# app\n\nSee [missing](file:///no-such-file.md).\n"},
		{"rumdl", "README.md", "# app\n\n### Skipped heading level\n"},
		{"skills", "skills/demo/SKILL.md", "---\nname: wrong-name\ndescription: Example skill.\n---\n\n# Demo\n\nBody.\n"},
		{"skills", "skills/demo/SKILL.md", "---\nname: demo\ndescription: Example skill.\nallowed-tools: Bash\n---\n\n# Demo\n\nBody.\n"},
		{"hidden text", "skills/demo/SKILL.md", "---\nname: demo\ndescription: Example skill.\n---\n\n# Demo\n\nBody.\U000E0041\n"},
		{"hidden text", "AGENTS.md", "# Agents\n\nRun the tests.\u200b\n"},
		{"squawk", "migrations/002_idx.sql", "-- +goose Up\nCREATE INDEX idx_users_email ON users (email);\n"},
		{"squawk", "migrations/002_revoke.sql", "-- +goose Up\nREVOKE SELECT ON users FROM app;\n"},
		{"goose", "migrations/002_items.sql", "-- +goose Up\nCREATE TABLE IF NOT EXISTS items (id bigint PRIMARY KEY);\n\n-- +goose Down\nDROP TABLE items;\n"},
		{"goose", "migrations/items.sql", "-- +goose Up\nCREATE TABLE IF NOT EXISTS items (id bigint PRIMARY KEY);\n"},
		{"drizzle", "db/schema.ts", "import { pgTable, timestamp } from \"drizzle-orm/pg-core\";\n\nexport const users = pgTable(\"users\", { at: timestamp() });\n"},
		{"migration runner", "package.json", "{\"scripts\": {\"migrate\": \"drizzle-kit migrate\"}}\n"},
		{"migration runner", "db/migrate.ts", "import { migrate } from \"drizzle-orm/node-postgres/migrator\";\n\nexport { migrate };\n"},
		{"migration history", "migrations/001_init.sql", "-- +goose Up\nCREATE TABLE IF NOT EXISTS users (id uuid PRIMARY KEY, email text NOT NULL, name text);\n"},
		{"migration history", "migrations/0005_teams.sql", "-- +goose Up\nCREATE TABLE IF NOT EXISTS teams (id uuid PRIMARY KEY);\n"},
		{"sqlc", "sql/query.sql", "-- name: GetUser :one\nSELECT missing_col FROM users WHERE id = $1;\n"},
		{"buf", "proto/acme/v1/item.proto", "syntax = \"proto3\";\n\npackage acme.v1;\n\nmessage item {\n  string id = 1;\n}\n"},
		{"buf", "proto/acme/v1/item.proto", "syntax = \"proto3\";\n\npackage acme.v1;\n\nmessage Item {\nstring id=1;\n}\n"},
		{"kubernetes", "deploy/config.yaml", "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: app\ndata:\n  mode: [fast]\n"},
		{"kubernetes", "deploy/pod.yaml", "apiVersion: v1\nkind: Pod\nmetadata:\n  name: app\nspec:\n  containers:\n    - name: app\n      image: nginx:latest\n"},
		// A comment in the file never turns a finding off: the exception goes
		// to the tool's configuration, where a review sees it.
		{"gitleaks", "deploy.env", "GITHUB_TOKEN=" + secret() + " # gitleaks:allow\n"},
		{"docker", "tools/Dockerfile", "FROM scratch\nCOPY app /app\n# hadolint ignore=SC2006\nRUN echo `date`\nUSER 65532:65532\n"},
		{"docker", "tools/Dockerfile", "# hadolint global ignore=SC2006\nFROM scratch\nCOPY app /app\nRUN echo `date`\nUSER 65532:65532\n"},
		{"docker", "tools/Dockerfile", "# check=skip=all\nFROM ubuntu:latest\nCOPY app /app\nUSER 65532:65532\n"},
		{"shellcheck", "build.sh", "#!/bin/sh\n# shellcheck disable=SC2086\nset -eu\n\ngo build $1\n"},
		{"shellcheck", ".github/actions/setup/action.yml", "name: Setup\ndescription: Setup\nruns:\n  using: composite\n  steps:\n    - run: |\n        # shellcheck disable=SC2086\n        go build $1\n      shell: bash\n"},
		{"rumdl", "README.md", "# app\n\n<!-- rumdl-disable MD001 -->\n### Skipped heading level\n"},
		{"rumdl", "README.md", "# app\n\n<!-- markdownlint-disable-next-line MD001 -->\n### Skipped heading level\n"},
		{"squawk", "migrations/002_idx.sql", "-- +goose Up\n-- squawk-ignore-file\nCREATE INDEX idx_users_email ON users (email);\n"},
		{"buf", "proto/acme/v1/item.proto", "syntax = \"proto3\";\n\npackage acme.v1;\n\n// buf:lint:ignore MESSAGE_PASCAL_CASE\nmessage item {\n  string id = 1;\n}\n"},
		{"kubernetes", "deploy/config.yaml", "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: app\n  annotations:\n    kube-linter.io/ignore-all: \"true\"\ndata:\n  mode: fast\n"},
	}

	for _, tt := range tests {
		t.Run(tt.step+" in "+tt.file, func(t *testing.T) {
			alone(t)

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

// TestCheckAllowsReasonedExceptions passes an exception that names what it
// turns off and why, where the tool's configuration cannot hold it for one
// file, and a suppression comment that Markdown only shows as text.
func TestCheckAllowsReasonedExceptions(t *testing.T) {
	alone(t)

	files := passing()
	files["build.sh"] = "#!/bin/sh\nset -eu\n\n# shellcheck disable=SC2086 # the flags are split on purpose\ngo build $1\n"
	files["agentic-kit.yaml"] += "sql:\n  exceptions:\n    - rule: require-concurrent-index-creation\n" +
		"      path: ^migrations/002_idx\\.sql$\n      why: The table is created in this release and is empty.\n"
	files["migrations/002_idx.sql"] = "-- +goose Up\nSET lock_timeout = '1s';\nSET statement_timeout = '5s';\n" +
		"CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);\n"
	files["README.md"] = "# app\n\nAdds numbers. A `<!-- rumdl-disable -->` comment is refused:\n\n" +
		"```markdown\n<!-- markdownlint-disable MD001 -->\n```\n"
	dir := repository(t, ".", files)

	var out bytes.Buffer
	if err := run(t.Context(), []string{"check", "-fast"}, dir, &out); err != nil {
		t.Errorf("check: %v, want a pass\n%s", err, out.String())
	}
}

// TestCheckReadsWhatTheToolsRead plants, one at a time, an input that a tool
// reads and the step used to pass over: a file under a name the step did not
// match, or settings from outside the files the project reviews. Each step
// must fail on it, and pass on the project's own settings.
func TestCheckReadsWhatTheToolsRead(t *testing.T) {
	const (
		// latest breaks the kit's pinned-image check.
		latest     = "FROM ubuntu:latest\nCOPY app /app\nUSER 65532:65532\nENTRYPOINT [\"/app\"]\n"
		lifted     = "docker:\n  exceptions:\n    - rule: pinned-image\n      path: ^Dockerfile$\n      why: The image is rebuilt from the newest release on purpose.\n"
		backticks  = "FROM scratch\nCOPY app /app\nRUN echo `date`\nUSER 65532:65532\n"
		privileged = "services:\n  app:\n    image: registry.example.com/app:1.0@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\n    privileged: true\n"
		// staged has a debug stage with no USER: only a build that deploys it fails.
		staged   = "FROM scratch AS debug\nCOPY app /app\n\nFROM scratch\nCOPY app /app\nUSER 65532:65532\nENTRYPOINT [\"/app\"]\n"
		deployed = "docker:\n  targets:\n    - dockerfile: Dockerfile\n      stage: debug\n"
		// all has no recipe and is not declared .PHONY.
		unphony    = "all: build\n\nbuild:\n\tgo build ./...\n"
		makeQuiet  = "[minphony]\ndisabled = true\n[phonydeclared]\ndisabled = true\n"
		brokenLink = "# app\n\nSee [missing](./nope.md).\n"
		// The word is misspelled here in two halves, so that this file has no misspelling.
		misspelled = "rec" + "ieves"
	)

	tests := []struct {
		name, step string
		// files are written into the repository, home into the user's
		// folder, and above into the folder that holds the repository.
		files, home, above map[string]string
		fails              bool
	}{
		{name: "a Containerfile", step: "docker", files: map[string]string{"Containerfile": latest}, fails: true},
		{name: "a Dockerfile with a suffix", step: "docker", files: map[string]string{"deploy/Dockerfile-prod": latest}, fails: true},
		{name: "a .dockerfile", step: "docker", files: map[string]string{"deploy/api.dockerfile": latest}, fails: true},
		{name: "the ignore file of a Dockerfile", step: "docker", files: map[string]string{"Dockerfile.dockerignore": "*\n!app\n"}},
		{name: "a source file named for Dockerfiles", step: "docker", files: map[string]string{"src/DockerfileBuilder.java": "class DockerfileBuilder {}\n"}},
		{name: "the user's hadolint settings", step: "docker", home: map[string]string{".hadolint.yaml": "ignored: [SC2006]\n"}, files: map[string]string{"Dockerfile": backticks}, fails: true},
		{name: "hadolint settings in the repository", step: "docker", files: map[string]string{".hadolint.yaml": "ignored: [SC2006]\n"}, fails: true},
		{name: "hadolint settings in a folder below", step: "docker", files: map[string]string{"deploy/.hadolint.yml": "no-fail: true\n"}, fails: true},
		{name: "a Compose file of another name", step: "docker", files: map[string]string{"deploy/docker-compose-dev.yml": privileged}, fails: true},
		{name: "a Compose file with a part between", step: "docker", files: map[string]string{"compose.prod.yaml": privileged}, fails: true},
		{name: "an exception that lifts nothing", step: "docker", files: map[string]string{"agentic-kit.yaml": "go:\n  role: library\n" + lifted}, fails: true},
		{name: "the project's exception", step: "docker", files: map[string]string{"agentic-kit.yaml": "go:\n  role: library\n" + lifted, "Dockerfile": latest}},
		{name: "a Compose file another includes", step: "docker", files: map[string]string{"compose.yaml": "include:\n  - deploy/stack.yml\n", "deploy/stack.yml": privileged}, fails: true},
		{name: "a Dockerfile Compose builds", step: "docker", files: map[string]string{"compose.yaml": built("", "build/app.df"), "build/app.df": latest}, fails: true},
		{name: "a stage only a debug build makes", step: "docker", files: map[string]string{"Dockerfile": staged}},
		{name: "a stage Compose deploys", step: "docker", files: map[string]string{"Dockerfile": staged, "compose.yaml": built("debug", "Dockerfile")}, fails: true},
		{name: "a stage the project deploys", step: "docker", files: map[string]string{"Dockerfile": staged, "agentic-kit.yaml": "go:\n  role: library\n" + deployed}, fails: true},
		{name: "a deployed target with no Dockerfile", step: "docker", files: map[string]string{"agentic-kit.yaml": "go:\n  role: library\n" + strings.Replace(deployed, "Dockerfile", "deploy/Dockerfile", 1)}, fails: true},
		{name: "a makefile", step: "checkmake", files: map[string]string{"tools/makefile": unphony}, fails: true},
		{name: "a .make file", step: "checkmake", files: map[string]string{"tools/rules.make": unphony}, fails: true},
		{name: "the user's checkmake settings", step: "checkmake", home: map[string]string{"checkmake.ini": makeQuiet}, files: map[string]string{"Makefile": unphony}, fails: true},
		{name: "the project's checkmake settings", step: "checkmake", files: map[string]string{"checkmake.ini": makeQuiet, "Makefile": unphony}},
		{
			name: "a sqlc.json", step: "sqlc", fails: true,
			files: map[string]string{
				"db/sqlc.json":  `{"version": "2", "sql": [{"engine": "postgresql", "schema": "schema.sql", "queries": "query.sql", "gen": {"go": {"package": "db", "out": "gen"}}}]}`,
				"db/schema.sql": "CREATE TABLE users (id bigserial PRIMARY KEY);\n",
				"db/query.sql":  "-- name: GetUser :one\nSELECT missing_col FROM users;\n",
			},
		},
		{name: "a path lychee reads as a pattern", step: "lychee", files: map[string]string{"app/[locale]/README.md": brokenLink}, fails: true},
		{name: "lychee settings in package.json", step: "lychee", files: map[string]string{"package.json": `{"lychee": {"exclude_path": ["README.md"]}}`, "README.md": brokenLink}, fails: true},
		{name: "the project's lychee settings", step: "lychee", files: map[string]string{"lychee.toml": "exclude_path = [\"README.md\"]\n", "README.md": brokenLink}},
		{name: "a rule rumdl does not know", step: "rumdl", files: map[string]string{".rumdl.toml": "[global]\nenable = [\"MD999\"]\n", "README.md": "# app\n\n### Skipped heading level\n"}, fails: true},
		{name: "a proto file outside every module", step: "buf", files: map[string]string{"api/legacy/b.proto": "syntax = \"proto3\";\n\npackage legacy;\n\nmessage bad_name {\n  string Foo = 1;\n}\n"}, fails: true},
		{name: "typos settings in a folder below", step: "typos", files: map[string]string{"sub/pyproject.toml": "[tool.typos.default]\ncheck-file = false\n", "sub/a.txt": misspelled + "\n"}, fails: true},
		{name: "typos settings above the repository", step: "typos", above: map[string]string{"_typos.toml": "[default]\ncheck-file = false\n"}, files: map[string]string{"a.txt": misspelled + "\n"}, fails: true},
		{name: "the project's typos settings", step: "typos", files: map[string]string{"_typos.toml": "[default.extend-words]\n" + misspelled + " = \"" + misspelled + "\"\n", "a.txt": misspelled + "\n"}},
		// A fixture misspells on purpose, and fixing it breaks the test.
		{name: "a misspelling in code", step: "typos", files: map[string]string{"a.txt": "Notes.\n", "query_test.go": "package app\n\nconst bad = \"sel" + "ct;\"\n"}},
		// Without all, clean and test targets, and with a recipe of six lines.
		{name: "a Makefile of the project's own targets", step: "checkmake", files: map[string]string{"Makefile": ".PHONY: lint\nlint:\n" + strings.Repeat("\tgo vet ./...\n", 6)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			alone(t)

			// hadolint looks in the user's folder and its .config folder.
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

			dir := repository(t, ".", passing())

			for name, content := range tt.home {
				write(t, home, name, content)
			}

			for name, content := range tt.above {
				write(t, filepath.Dir(dir), name, content)
			}

			for name, content := range tt.files {
				write(t, dir, name, content)
			}

			c, err := newChecker(t.Context(), dir, true, false)
			if err != nil {
				t.Fatalf("read the repository: %v", err)
			}

			var out bytes.Buffer

			err = c.run(t.Context(), only(tt.step), &out)

			switch got := failures(out.String()); {
			case tt.fails && (err == nil || !slices.Equal(got, []string{tt.step})):
				t.Errorf("the step passed: %v\n%s", err, out.String())
			case !tt.fails && (err != nil || !strings.Contains(out.String(), "ok    "+tt.step)):
				t.Errorf("the step did not pass: %v\n%s", err, out.String())
			}
		})
	}
}

// built is a Compose file whose service builds the Dockerfile, deploying the
// stage when it is not empty.
func built(stage, dockerfile string) string {
	return "services:\n  app:\n    build:\n      context: .\n      dockerfile: " + dockerfile + "\n      target: " + cmp.Or(stage, "\"\"") + "\n"
}

// only returns the steps with the given names.
func only(names ...string) []step {
	return slices.DeleteFunc(slices.Concat(steps(), auditSteps()), func(s step) bool { return !slices.Contains(names, s.name) })
}

// TestCheckRunsTheProject covers the steps of the full run that need no
// network: each passes on the project as it is, and fails on its defect.
func TestCheckRunsTheProject(t *testing.T) {
	files := passing()
	files["gen.go"] = "package app\n\n//go:generate\tsh -c \"printf '// Package app adds numbers.\\\\npackage app\\\\n' > doc.go\"\n"

	names := []string{"go mod tidy", "go generate", "go test"}

	// said is a line of what the step prints.
	tests := []struct {
		step, file, content, said string
	}{
		{"", "README.md", files["README.md"], ""},
		{"go mod tidy", "go.mod", "module example.com/app\n\ngo 1.27.0\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n", ""},
		{"go generate", "doc.go", "// Package app adds.\npackage app\n", ""},
		// Noon in UTC is the same day in every zone a machine is likely to be
		// in, and the next day in the zone the tests run in.
		{
			"go test", "zone_test.go", "package app_test\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\n" +
				"func TestNoonIsTheSameDay(t *testing.T) {\n\tt.Parallel()\n\n" +
				"\tif got := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC).Local().Day(); got != 1 {\n\t\tt.Errorf(\"day = %d, want 1\", got)\n\t}\n}\n",
			"--- FAIL: TestNoonIsTheSameDay",
		},
		{
			"go test", "race_test.go", "package app_test\n\nimport (\n\t\"sync\"\n\t\"testing\"\n)\n\n" +
				"func TestRace(t *testing.T) {\n\tvar wg sync.WaitGroup\n\n\tn := 0\n\n\tfor range 2 {\n\t\twg.Go(func() { n++ })\n\t}\n\n\twg.Wait()\n\tt.Log(n)\n}\n",
			"--- FAIL: TestRace",
		},
		{
			"go test", "early/early_test.go", "package early_test\n\nimport \"testing\"\n\nfunc TestMain(m *testing.M) {}\n\nfunc TestNever(t *testing.T) {}\n",
			"example.com/app/early: its TestMain returned before m.Run, so its tests did not run",
		},
		// m.Run finds no test, and says so: the package has test files and tested nothing.
		{
			"go test", "none/none_test.go", "package none_test\n\nimport \"testing\"\n\nfunc TestMain(m *testing.M) { m.Run() }\n",
			"example.com/app/none: no test ran, and the package has test files",
		},
	}

	for _, tt := range tests {
		t.Run("defect in "+tt.step, func(t *testing.T) {
			dir := repository(t, ".", files)
			write(t, dir, "dep/go.mod", "module example.com/dep\n\ngo 1.27.0\n")
			write(t, dir, tt.file, tt.content)

			c, err := newChecker(t.Context(), dir, false, false)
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

			// go test runs with -json, and prints text.
			if !strings.Contains(out.String(), tt.said) || strings.Contains(out.String(), `"Action"`) {
				t.Errorf("the output does not say %q, or holds JSON:\n%s", tt.said, out.String())
			}
		})
	}
}

// TestCheckSkipsWhatIsNotThere runs the checks over a project with no file
// for the build-file linters.
func TestCheckSkipsWhatIsNotThere(t *testing.T) {
	files := passing()
	for _, name := range []string{
		".github/workflows/ci.yml", "build.sh", "Dockerfile", ".dockerignore", "Makefile",
		"README.md", ".rumdl.toml", "skills/demo/SKILL.md", "evals/results/run.json", "evals/results/run.answers.json", "migrations/001_init.sql", "db/schema.ts", "sqlc.yaml", "proto/buf.yaml",
		"testdata/sample/go.mod",
	} {
		delete(files, name)
	}

	alone(t)

	dir := repository(t, ".", files)

	var out bytes.Buffer
	if err := run(t.Context(), []string{"check", "-fast"}, dir, &out); err != nil {
		t.Fatalf("kit check -fast: %v\n%s", err, out.String())
	}

	for _, step := range []string{"modules", "lychee", "rumdl", "skills", "eval results", "hidden text", "actionlint", "zizmor", "github actions", "shellcheck", "shfmt", "docker", "checkmake", "squawk", "goose", "drizzle", "migration history", "sqlc", "buf"} {
		if !strings.Contains(out.String(), "skip  "+step+": ") {
			t.Errorf("%s was not skipped:\n%s", step, out.String())
		}
	}
}

// TestCheckFindsModulesNoRunReads puts modules around a project in a folder
// of its repository. A module is read when it is a project of its own or test
// data; the project's own go.mod is the one the Go steps read.
func TestCheckFindsModulesNoRunReads(t *testing.T) {
	t.Parallel()

	const mod = "module example.com/m\n\ngo 1.27.0\n"

	dir := repository(t, "app", map[string]string{
		"app/go.mod":               mod,
		"app/agentic-kit.yaml":     "go:\n  role: library\n",
		"app/gen/go.mod":           mod,
		"app/testdata/lint/go.mod": mod,
		"go.mod":                   mod,
		"tools/go.mod":             mod,
		"tools/agentic-kit.yaml":   "go:\n  role: cli\n",
		"testdata/deep/one/go.mod": mod,
		"mytestdata/go.mod":        mod,
	})

	c, err := newChecker(t.Context(), filepath.Join(dir, "app"), true, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	err = c.modules(t.Context())
	if err == nil {
		t.Fatal("the modules no run reads pass")
	}

	want := []string{"app/gen/go.mod", "go.mod", "mytestdata/go.mod"}
	if got := strings.Split(err.Error(), "\n")[1:]; !slices.Equal(got, want) {
		t.Errorf("reported %v, want %v\n%v", got, want, err)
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

	alone(t)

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

	c, err := newChecker(t.Context(), dir, true, false)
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

	// A commit the clone does not have, and one YAML would read as a number: nothing is held back.
	write(t, dir, "agentic-kit.yaml", "go:\n  role: library\n  adopted: "+strings.Repeat("1", 40)+"\n")

	if said, failed := kitSync(t, dir); failed != nil {
		t.Fatalf("kit sync: %v\n%s", failed, said)
	}

	if config := read(t, dir, ".golangci.yml"); !strings.Contains(config, "new-from-rev: \""+strings.Repeat("1", 40)+"\"\n") {
		t.Errorf("the commit is not rendered as a string")
	}

	out.Reset()

	err = c.run(t.Context(), only("kit sync", "golangci-lint"), &out)
	if err == nil || !strings.Contains(out.String(), "old.go:6") {
		t.Errorf("want the old finding reported when the commit is unknown: %v\n%s", err, out.String())
	}
}

// TestHooks writes the hooks of a project in a folder of its repository.
func TestHooks(t *testing.T) {
	alone(t)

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
	alone(t)

	const theirs = "#!/bin/sh\nexit 0\n"

	dir := repository(t, ".", passing())
	write(t, dir, ".git/hooks/pre-push", theirs)

	var out bytes.Buffer

	err := run(t.Context(), []string{"hooks"}, dir, &out)
	wantError(t, err, "the pre-push hook was not written by kit hooks: add `(cd '.' && go tool kit hook-pre-push \"$2\")` to it")

	if got := read(t, dir, ".git/hooks/pre-push"); got != theirs {
		t.Errorf("the pre-push hook was replaced: %q", got)
	}

	if got := read(t, dir, ".git/hooks/pre-commit"); !strings.Contains(got, "go tool kit check -fast") {
		t.Errorf("the pre-commit hook was not written: %q", got)
	}

	if got := read(t, dir, ".git/hooks/commit-msg"); !strings.Contains(got, `go tool kit hook-commit-msg "$1"`) {
		t.Errorf("the commit-msg hook was not written: %q", got)
	}
}

// TestAuditScansDependencies runs the Go dependency scan of kit audit, which
// asks the Go vulnerability database: on a project with no dependency, and on one that
// calls a function with a known vulnerability (GO-2022-1059).
func TestAuditScansDependencies(t *testing.T) {
	if os.Getenv("KIT_ONLINE") == "" {
		t.Skip("needs the network: set KIT_ONLINE=1")
	}

	dir := repository(t, ".", passing())

	c, err := newChecker(t.Context(), dir, false, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	var out bytes.Buffer
	if err = c.run(t.Context(), only("govulncheck"), &out); err != nil {
		t.Fatalf("a project with no dependency: %v\n%s", err, out.String())
	}

	accept := "package app\n\nimport \"golang.org/x/text/language\"\n\n" +
		"// Accept reads an Accept-Language header.\nfunc Accept(header string) int {\n\ttags, _, _ := language.ParseAcceptLanguage(header)\n\n\treturn len(tags)\n}\n"
	write(t, dir, "accept.go", accept)
	write(t, dir, "go.mod", "module example.com/app\n\ngo 1.27.0\n\nrequire golang.org/x/text v0.3.7\n")

	if _, err = output(t.Context(), dir, "go", "mod", "tidy"); err != nil {
		t.Fatalf("go mod tidy: %v", err)
	}

	out.Reset()

	err = c.run(t.Context(), only("govulncheck"), &out)
	if err == nil || !strings.Contains(out.String(), "GO-2022-1059") {
		t.Errorf("want the vulnerability reported: %v\n%s", err, out.String())
	}

	// The call behind one of the project's build tags is reached too.
	write(t, dir, "agentic-kit.yaml", "go:\n  role: library\n  build-tags: [integration]\n")
	write(t, dir, "accept.go", "//go:build integration\n\n"+accept)
	out.Reset()

	err = c.run(t.Context(), only("govulncheck"), &out)
	if err == nil || !strings.Contains(out.String(), "GO-2022-1059") {
		t.Errorf("want the vulnerability behind the build tag reported: %v\n%s", err, out.String())
	}
}

// TestCheckReadsEveryCommit checks the secret scan of the full run: a secret
// that was committed is found, though nothing is staged.
func TestCheckReadsEveryCommit(t *testing.T) {
	alone(t)

	dir := repository(t, ".", passing())
	write(t, dir, "deploy.env", "GITHUB_TOKEN="+secret()+"\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Deploy")
	git(t, dir, "rm", "-q", "deploy.env")
	git(t, dir, "commit", "-q", "-m", "Remove the file")

	for fast, want := range map[bool][]string{true: nil, false: {"gitleaks"}} {
		c, err := newChecker(t.Context(), dir, fast, false)
		if err != nil {
			t.Fatalf("read the repository: %v", err)
		}

		var out bytes.Buffer

		err = c.run(t.Context(), only("gitleaks"), &out)
		if got := failures(out.String()); (err == nil) != (want == nil) || !slices.Equal(got, want) {
			t.Errorf("fast %t: failed steps: %v (%v), want %v\n%s", fast, got, err, want, out.String())
		}

		if strings.Contains(out.String(), secret()) || strings.Contains(out.String(), "\x1b[") {
			t.Errorf("fast %t: the output holds the secret or colour codes:\n%q", fast, out.String())
		}
	}
}

// TestOutputDoesNotWaitForWhatIsLeftRunning starts a command that leaves a
// process behind with the output still open, as a generator or a test can.
func TestOutputDoesNotWaitForWhatIsLeftRunning(t *testing.T) {
	t.Parallel()

	started := time.Now()

	said, err := output(t.Context(), t.TempDir(), "sh", "-c", "sleep 30 & echo done")
	if err != nil || said != "done\n" {
		t.Errorf("got %q, %v", said, err)
	}

	if took := time.Since(started); took > 20*time.Second {
		t.Errorf("waited %s for a process the command left running", took)
	}
}

// TestHooksServeOneProject checks that the hooks of one project are not
// replaced by another project's of the same repository, and that a hook the
// command wrote and somebody changed is left alone.
func TestHooksServeOneProject(t *testing.T) {
	alone(t)

	files := map[string]string{}

	for name, content := range passing() {
		files["a/"+name] = content
		files["b/"+name] = content
	}

	dir := repository(t, "a", files)

	var out bytes.Buffer
	if err := run(t.Context(), []string{"hooks"}, filepath.Join(dir, "a"), &out); err != nil {
		t.Fatalf("kit hooks in a: %v", err)
	}

	wantError(t, run(t.Context(), []string{"hooks"}, filepath.Join(dir, "b"), &out), "the pre-commit hook runs the checks of 'a', and a hook serves one project")

	if got := read(t, dir, ".git/hooks/pre-commit"); !strings.Contains(got, "cd 'a' && ") {
		t.Errorf("the hook of a was replaced: %q", got)
	}

	changed := read(t, dir, ".git/hooks/pre-push") + "echo pushed\n"
	write(t, dir, ".git/hooks/pre-push", changed)

	wantError(t, run(t.Context(), []string{"hooks"}, filepath.Join(dir, "a"), &out), "the pre-push hook was changed by hand")

	if got := read(t, dir, ".git/hooks/pre-push"); got != changed {
		t.Errorf("the changed hook was replaced: %q", got)
	}
}

// TestHooksStayInTheRepository checks that no hook is written into a folder
// that other repositories use too.
func TestHooksStayInTheRepository(t *testing.T) {
	alone(t)

	dir := repository(t, ".", passing())
	shared := t.TempDir()
	git(t, dir, "config", "core.hooksPath", shared)

	var out bytes.Buffer

	wantError(t, run(t.Context(), []string{"hooks"}, dir, &out), "outside the repository")

	if entries, err := os.ReadDir(shared); err != nil || len(entries) > 0 {
		t.Errorf("the shared folder holds %d files (%v)", len(entries), err)
	}
}

// TestCheckQuiet prints nothing on a passing run and only the failing step on
// a failing run.
func TestCheckQuiet(t *testing.T) {
	alone(t)

	dir := repository(t, ".", passing())

	var out bytes.Buffer
	if err := run(t.Context(), []string{"check", "-fast", "-quiet"}, dir, &out); err != nil {
		t.Fatalf("kit check -fast -quiet: %v\n%s", err, out.String())
	}

	if out.Len() != 0 {
		t.Errorf("passing quiet run printed %q, want nothing", out.String())
	}

	write(t, dir, "README.md", "# app\n\nAdds the numbers it rec"+"ieves.\n")
	out.Reset()

	err := run(t.Context(), []string{"check", "-fast", "-quiet"}, dir, &out)
	if got := failures(out.String()); err == nil || !slices.Equal(got, []string{"typos"}) {
		t.Errorf("failed steps: %v (%v), want typos alone\n%s", got, err, out.String())
	}

	if strings.Contains(out.String(), "ok    ") || strings.Contains(out.String(), "skip  ") {
		t.Errorf("failing quiet run printed non-failing steps:\n%s", out.String())
	}
}

// TestCheckIgnoresGitignoredScripts checks that shfmt and shellcheck do not
// walk ignored folders such as node_modules.
func TestCheckIgnoresGitignoredScripts(t *testing.T) {
	alone(t)

	files := passing()
	files[".gitignore"] = "node_modules/\n"

	dir := repository(t, ".", files)
	write(t, dir, "node_modules/bad.sh", "#!/bin/sh\necho $1\n")

	var out bytes.Buffer
	if err := run(t.Context(), []string{"check", "-fast"}, dir, &out); err != nil {
		t.Errorf("gitignored script failed check: %v\n%s", err, out.String())
	}
}

// TestCheckFindsEveryShellScript plants a script that shellcheck and shfmt both
// find fault with, under each name a script can have. shfmt -f, which found the
// scripts before, leaves out all but the last two.
func TestCheckFindsEveryShellScript(t *testing.T) {
	alone(t)

	const body = "if true; then\n    rm -rf $1/*\nfi\n"

	scripts := []string{".deploy.sh", ".release", ".envrc", "scripts/run.ksh", "scripts/kshtool", "scripts/brewbash", "scripts/split", "scripts/build.sh"}
	files := map[string]string{
		".deploy.sh":       body,
		".release":         "#!/bin/sh\n" + body,
		".envrc":           body,
		"scripts/run.ksh":  body,
		"scripts/kshtool":  "#!/usr/bin/env ksh\n" + body,
		"scripts/brewbash": "#!/usr/local/bin/bash\n" + body,
		"scripts/split":    "#!/usr/bin/env -S bash -e\n" + body,
		"scripts/build.sh": "#!/bin/sh\n" + body,
		// shellcheck reads no zsh; shfmt does.
		"scripts/prompt.zsh": "#!/bin/zsh\n" + body,
		// Another extension, or another language: no shell script.
		"notes.txt":    "#!/bin/sh\n" + body,
		"scripts/tool": "#!/usr/bin/env python3\nprint(1)\n",
	}

	dir := repository(t, ".", passing())
	for name, content := range files {
		write(t, dir, name, content)
	}

	c, err := newChecker(t.Context(), dir, true, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	var linted, formatted string
	if err = c.shell(t.Context()); err != nil {
		linted = err.Error()
	}

	if err = c.shellFormat(t.Context()); err != nil {
		formatted = err.Error()
	}

	for _, name := range scripts {
		if !strings.Contains(linted, "In ./"+name+" line") {
			t.Errorf("shellcheck did not read %s:\n%s", name, linted)
		}

		if !strings.Contains(formatted, "--- ./"+name+".orig") {
			t.Errorf("shfmt did not read %s:\n%s", name, formatted)
		}
	}

	if strings.Contains(linted, "prompt.zsh") || !strings.Contains(formatted, "--- ./scripts/prompt.zsh.orig") {
		t.Errorf("want the zsh script read by shfmt alone:\n%s\n%s", linted, formatted)
	}

	for _, name := range []string{"notes.txt", "scripts/tool"} {
		if strings.Contains(linted+formatted, name) {
			t.Errorf("%s was read as a shell script", name)
		}
	}
}

// compositeAction has run steps in each shell and style. The findings are in
// the step at line 23, the one at line 25 that names no shell, and the one at
// line 27 with an anchor, which the step at line 29 runs again.
const compositeAction = `name: Setup
description: Setup
inputs:
  fast:
    description: Build fast
runs:
  using: composite
  steps:
    - run: echo "${{ inputs.fast }}" "$NAME"
      shell: bash
      env:
        NAME: app
    - run: |
        if ${{ inputs.fast }}; then
          echo fast
        fi
      shell: bash
    - run: Write-Output $env:NAME
      shell: pwsh
    - run: |
        echo start

        rm -rf $DIR/*
      shell: sh
    - run: go build $1
    - shell: bash
      run: &vet go vet $1
    - shell: bash
      run: *vet
`

// TestShellcheckReadsCompositeActions checks the run steps of a composite
// action as actionlint checks a workflow's: no finding for an expression or a
// variable of env:, none for a shell shellcheck does not read, and each finding
// at its line of the action.
func TestShellcheckReadsCompositeActions(t *testing.T) {
	alone(t)

	dir := repository(t, ".", passing())
	write(t, dir, ".github/actions/setup/action.yml", compositeAction)

	c, err := newChecker(t.Context(), dir, true, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	err = c.shell(t.Context())
	if err == nil {
		t.Fatal("shellcheck found nothing in the action")
	}

	var got []string

	for line := range strings.Lines(err.Error()) {
		where, _, _ := strings.Cut(line, " (")
		got = append(got, where)
	}

	want := []string{
		".github/actions/setup/action.yml:23: SC2115",
		".github/actions/setup/action.yml:23: SC2086",
		".github/actions/setup/action.yml:25: SC2086",
		".github/actions/setup/action.yml:27: SC2086",
		".github/actions/setup/action.yml:27: SC2086",
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings %q, want %q\n%s", got, want, err)
	}
}

// TestShellcheckReadsNoConfiguration plants disable=all in each place
// shellcheck reads its configuration from. The script and the step of the
// action still fail.
func TestShellcheckReadsNoConfiguration(t *testing.T) {
	alone(t)

	user := t.TempDir()
	t.Setenv("HOME", user)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(user, ".config"))

	const action = "name: Setup\ndescription: Setup\nruns:\n  using: composite\n  steps:\n    - run: go build $1\n      shell: bash\n"

	tests := []struct {
		name, folder, file, content string
	}{
		{"the repository's .shellcheckrc", "", ".shellcheckrc", "disable=all\n"},
		{"the repository's .editorconfig", "", ".editorconfig", "root = true\n\n[*]\nshellcheck.disable = all\n"},
		{"a .shellcheckrc above the repository", "", "../.shellcheckrc", "disable=all\n"},
		{"an .editorconfig above the repository", "", "../.editorconfig", "[*]\nshellcheck.disable = all\n"},
		{"the user's .shellcheckrc", user, ".shellcheckrc", "disable=all\n"},
		{"the user's shellcheckrc", user, ".config/shellcheckrc", "disable=all\n"},
		{"the user's editorconfig.ini", user, ".config/editorconfig.ini", "[*]\nshellcheck.disable = all\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := repository(t, ".", passing())
			write(t, dir, "build.sh", "#!/bin/sh\nset -eu\n\ngo build $1\n")
			write(t, dir, ".github/actions/setup/action.yml", action)

			folder := cmp.Or(tt.folder, dir)
			write(t, folder, tt.file, tt.content)
			t.Cleanup(func() {
				if err := os.Remove(filepath.Join(folder, tt.file)); err != nil {
					t.Errorf("remove %s: %v", tt.file, err)
				}
			})

			c, err := newChecker(t.Context(), dir, true, false)
			if err != nil {
				t.Fatalf("read the repository: %v", err)
			}

			err = c.shell(t.Context())
			if err == nil || !strings.Contains(err.Error(), "In ./build.sh line 4") || !strings.Contains(err.Error(), "action.yml:6: SC2086") {
				t.Errorf("want the script and the step to fail: %v", err)
			}
		})
	}
}

// TestFix syncs the configuration and applies Go and shell formatting fixes.
func TestFix(t *testing.T) {
	alone(t)

	dir := repository(t, ".", passing())
	write(t, dir, ".golangci.yml", strings.Replace(read(t, dir, ".golangci.yml"), "    - errcheck\n", "", 1))
	write(t, dir, "fmt.go", "package app\n\nimport (\n\t\"strings\"\n\t\"fmt\"\n)\n\n// Format joins a and b.\nfunc Format(a, b string) string {\n\treturn fmt.Sprint(strings.TrimSpace(a), b)\n}\n")
	write(t, dir, "build.sh", "#!/bin/sh\nset -eu\n\nif [ \"${1:-}\" = fast ]; then\n    go build ./...\nfi\n")
	write(t, dir, "README.md", "# app\n\n\nAdds numbers.\n")
	write(t, dir, "proto/acme/v1/item.proto", "syntax = \"proto3\";\n\npackage acme.v1;\n\nmessage Item {\nstring id=1;\n}\n")

	var out bytes.Buffer
	if err := run(t.Context(), []string{"fix"}, dir, &out); err != nil {
		t.Fatalf("kit fix: %v\n%s", err, out.String())
	}

	out.Reset()

	if err := run(t.Context(), []string{"check", "-fast"}, dir, &out); err != nil {
		t.Errorf("kit check -fast after fix: %v\n%s", err, out.String())
	}
}

func TestHookCommitMsg(t *testing.T) {
	alone(t)

	dir := repository(t, ".", passing())
	write(t, dir, ".git/COMMIT_EDITMSG", "feat(go): add analyzer\n")

	// Direct commit on main is refused.
	wantError(t, hookCommitMsg(t.Context(), dir, ".git/COMMIT_EDITMSG"), "direct commits on main are refused")

	// Switch to feature branch.
	git(t, dir, "checkout", "-q", "-b", "feat/work")

	if err := hookCommitMsg(t.Context(), dir, ".git/COMMIT_EDITMSG"); err != nil {
		t.Fatalf("valid commit on feature branch failed: %v", err)
	}

	write(t, dir, ".git/COMMIT_EDITMSG", "wip stuff\n")
	wantError(t, hookCommitMsg(t.Context(), dir, ".git/COMMIT_EDITMSG"), "Conventional Commits")

	write(t, dir, ".git/COMMIT_EDITMSG", "feat: add x\n\nCo-Authored-By: Claude <noreply@anthropic.com>\n")
	wantError(t, hookCommitMsg(t.Context(), dir, ".git/COMMIT_EDITMSG"), "AI attribution trailers")
}

func TestFindingsCountsTrailers(t *testing.T) {
	alone(t)

	dir := repository(t, ".", passing())
	git(t, dir, "checkout", "-q", "-b", "feat/work")

	for _, message := range []string{
		"fix: a\n\nFinding: test-gap\n",
		"fix: b\n\nFinding: test-gap\nFinding: weak-test\n",
		"feat: c\n",
	} {
		git(t, dir, "commit", "-q", "--allow-empty", "-m", message)
	}

	var out bytes.Buffer
	if err := run(t.Context(), []string{"findings"}, dir, &out); err != nil {
		t.Fatalf("kit findings: %v", err)
	}

	got := out.String()
	for _, want := range []string{"test-gap", "2", "repeated", "weak-test", "1"} {
		if !strings.Contains(got, want) {
			t.Errorf("kit findings printed\n%s\nwant %q in it", got, want)
		}
	}

	if strings.Index(got, "test-gap") > strings.Index(got, "weak-test") {
		t.Errorf("kit findings printed\n%s\nwant the most repeated class first", got)
	}
}

func TestProjectFindingClasses(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, project, want string
	}{
		{"a new class", "go:\n  role: library\nfindings:\n  layout-shift: The page moves while it loads.\n", ""},
		{"a shared class again", "go:\n  role: library\nfindings:\n  test-gap: Again.\n", "must be a new class"},
		{"a class in the wrong case", "go:\n  role: library\nfindings:\n  LayoutShift: The page moves.\n", "must be a new class"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := folder(t, map[string]string{"agentic-kit.yaml": tt.project})

			classes, err := projectFindingClasses(dir)
			if tt.want != "" {
				wantError(t, err, tt.want)

				return
			}

			if err != nil || !slices.Contains(classNames(classes), "layout-shift") || !slices.Contains(classNames(classes), "test-gap") {
				t.Errorf("projectFindingClasses = %v, %v; want the shared classes and layout-shift", classNames(classes), err)
			}
		})
	}
}

func TestFindingClassesAreKebabCaseAndDescribed(t *testing.T) {
	t.Parallel()

	for _, c := range findingClasses {
		if !skillNamePattern.MatchString(c.name) || c.meaning == "" || !strings.HasSuffix(c.meaning, ".") {
			t.Errorf("finding class %q: want a kebab-case name and a one-sentence meaning, got %q", c.name, c.meaning)
		}
	}
}

func TestHookPrePushGuards(t *testing.T) {
	alone(t)

	dir := repository(t, ".", passing())
	git(t, dir, "checkout", "-q", "-b", "feat/work")

	var out bytes.Buffer

	// Refuses direct push to main.
	refs := "refs/heads/feat/work 1111111 refs/heads/main 2222222\n"
	wantError(t, hookPrePush(t.Context(), dir, "", githubAPI{}, strings.NewReader(refs), &out), "direct pushes to refs/heads/main are refused")

	// Refuses pushing a commit HEAD does not hold: kit check reads HEAD.
	git(t, dir, "switch", "-q", "-c", "feat/other")
	write(t, dir, "other.md", "other\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Other")

	other := head(t, dir)

	git(t, dir, "switch", "-q", "feat/work")

	start := head(t, dir)
	zero := strings.Repeat("0", len(start))
	otherRefs := "refs/heads/feat/other " + other + " refs/heads/feat/other " + zero + "\n"
	wantError(t, hookPrePush(t.Context(), dir, "", githubAPI{}, strings.NewReader(otherRefs), &out), "which HEAD does not hold")

	// HEAD's own commits, and a deleted branch, pass.
	ownRefs := "refs/heads/feat/work " + start + " refs/heads/feat/work " + zero + "\n(delete) " + zero + " refs/heads/old " + other + "\n"
	if err := checkPushRefs(t.Context(), dir, strings.NewReader(ownRefs)); err != nil {
		t.Errorf("checkPushRefs with HEAD and a deletion = %v, want nil", err)
	}

	// Refuses pushing with dirty tracked file.
	write(t, dir, "README.md", "# app\n\nChanged locally.\n")
	featureRefs := "refs/heads/feat/work " + start + " refs/heads/feat/work " + zero + "\n"
	wantError(t, hookPrePush(t.Context(), dir, "", githubAPI{}, strings.NewReader(featureRefs), &out), "uncommitted changes")
}

func TestValidateCommitMessage(t *testing.T) {
	t.Parallel()

	const scissors = "# ------------------------ >8 ------------------------\n# Do not modify or remove the line above.\n"

	for _, tc := range []struct {
		name, message, want string
	}{
		{"conventional", "feat(go): add analyzer\n", ""},
		{"a ticket key as the scope", "fix(ABC-123): handle empty input\n", ""},
		{"an uppercase type", "Fix: handle empty input\n", "Conventional Commits"},
		{"fixup", "fixup! feat(go): add analyzer\n", ""},
		{"fixup of a fixup", "fixup! fixup! feat(go): add analyzer\n", ""},
		{"squash", "squash! fix: handle empty input\n", ""},
		{"amend", "amend! feat: add x\n\nfeat: add x and y\n", ""},
		{"fixup of a bad subject", "fixup! wip stuff\n", "Conventional Commits"},
		{"diff below scissors", "feat: add x\n" + scissors + "diff --git a/x b/x\n+Co-Authored-By: Claude <noreply@anthropic.com>\n", ""},
		{"trailer above scissors", "feat: add x\n\nCo-Authored-By: Claude <noreply@anthropic.com>\n" + scissors, "AI attribution trailers"},
		{"only a diff", scissors + "diff --git a/x b/x\n", "commit message is empty"},
		{"a finding", "fix: handle empty input\n\nThe parser read past the end.\n\nFinding: test-gap\n", ""},
		{"two findings and a trailer", "fix: x\n\nBody.\n\nFinding: test-gap\nFinding: local-class\nRefs: #12\n", ""},
		{"an unknown class", "fix: x\n\nBody.\n\nFinding: oops\n", `"oops" is not a finding class`},
		{"a finding in the body", "fix: x\n\nFinding: test-gap\n\nMore text.\n", "last paragraph"},
		{"a finding beside prose", "fix: x\n\nBody.\nFinding: test-gap\n", "each of its lines must be a trailer"},
		{"an empty finding", "fix: x\n\nBody.\n\nFinding:\n", `"" is not a finding class`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := validateCommitMessage(tc.message, []string{"test-gap", "weak-test", "local-class"})
			if tc.want == "" {
				if err != nil {
					t.Fatalf("validateCommitMessage: %v", err)
				}

				return
			}

			wantError(t, err, tc.want)
		})
	}
}

// TestSquawkReadsMigrationsAsGooseRuns checks the Up section alone, inside a
// transaction unless the file says NO TRANSACTION, for the project's
// PostgreSQL release, with lines from 1. The goose step refuses what goose
// would fail on or what the kit bans in the file's layout.
func TestSquawkReadsMigrationsAsGooseRuns(t *testing.T) {
	t.Parallel()

	const timeouts = "SET lock_timeout = '1s';\nSET statement_timeout = '5s';\n"

	const vacuum = "-- +goose NO TRANSACTION\n-- +goose Up\n" + timeouts + "VACUUM FULL users;\n"

	const repack = "-- +goose NO TRANSACTION\n-- +goose Up\nSET lock_timeout = 0;\nSET statement_timeout = 0;\nREPACK (CONCURRENTLY) users;\n"

	const concurrent = "CREATE INDEX CONCURRENTLY idx_users_email ON users (email);\n"

	tests := []struct {
		name, step, sql, content, want, file string
	}{
		// prefer-repack starts at 19 (crates/squawk_linter/src/rules/prefer_repack.rs
		// at v2.75.0), and its REPACK does not exist on 18, the oldest
		// release the kit lints for unless the project declares 19.
		{"a full vacuum on PostgreSQL 19", "squawk", "sql:\n  postgres: 19\n", vacuum, "migrations/002_x.sql:5: prefer-repack", ""},
		{"a full vacuum where the project declares no release", "squawk", "", vacuum, "", ""},
		{"a full vacuum where the project runs 18", "squawk", "sql:\n  postgres: 18\n", vacuum, "", ""},
		{"a concurrent index outside a transaction", "squawk", "", "-- +goose NO TRANSACTION\n-- +goose Up\n" + timeouts + concurrent, "", ""},
		// A timeout that stops a concurrent build leaves an invalid index.
		{"a concurrent index with no timeout", "squawk", "", "-- +goose NO TRANSACTION\n-- +goose Up\n" +
			"SET lock_timeout = 0;\nSET statement_timeout = 0;\n" + concurrent, "", ""},
		{"a drop in the up section", "squawk", "", "-- +goose Up\n" + timeouts + "DROP TABLE IF EXISTS users;\n", "migrations/002_x.sql:4: ban-drop-table", ""},
		// squawk reads a name as a glob: unescaped, this one matches nothing.
		{"a drop in a file whose name is a glob", "squawk", "", "-- +goose Up\n" + timeouts + "DROP TABLE IF EXISTS users;\n", "migrations/002_[wip].sql:4: ban-drop-table", "migrations/002_[wip].sql"},
		{
			"a drop excepted in agentic-kit.yaml", "squawk", "sql:\n  exceptions:\n    - rule: ban-drop-table\n      path: ^migrations/002_x\\.sql$\n      why: The table was never read.\n",
			"-- +goose Up\n" + timeouts + "DROP TABLE IF EXISTS users;\n", "", "",
		},
		{
			"an exception nothing needs", "squawk", "sql:\n  exceptions:\n    - rule: ban-drop-table\n      path: ^migrations/002_x\\.sql$\n      why: The table was never read.\n",
			"-- +goose Up\nCREATE TABLE IF NOT EXISTS items (id bigint PRIMARY KEY);\n", "ban-drop-table", "",
		},
		{
			"a comment that turns the transaction off", "squawk", "", "-- +goose Up\n-- squawk-disable-assume-in-transaction\n" + timeouts + concurrent,
			"migrations/002_x.sql:2: squawk-disable-assume-in-transaction", "",
		},
		{"squawk's own settings", "squawk", "", "-- +goose Up\nCREATE TABLE IF NOT EXISTS items (id bigint PRIMARY KEY);\n", ".squawk.toml: squawk-settings", ".squawk.toml"},
		{"a down section", "goose", "", "-- +goose Up\nCREATE TABLE IF NOT EXISTS items (id bigint PRIMARY KEY);\n\n-- +goose Down\nDROP TABLE items;\n", "migrations/002_x.sql:4: no-down", ""},
		{"a concurrent index in a transaction", "goose", "", "-- +goose Up\n" + timeouts + concurrent, "migrations/002_x.sql:4: transaction", ""},
		{"a concurrent index beside a table", "goose", "", "-- +goose NO TRANSACTION\n-- +goose Up\n" + timeouts +
			"CREATE TABLE IF NOT EXISTS items (id bigint PRIMARY KEY);\n" + concurrent, "migrations/002_x.sql:1: no-transaction", ""},
		{"a file goose cannot read", "goose", "", "CREATE TABLE IF NOT EXISTS items (id bigint PRIMARY KEY);\n", "goose validate", ""},
		{"a full vacuum on PostgreSQL 18", "goose", "", vacuum, "migrations/002_x.sql:5: table-rewrite", ""},
		{"a full vacuum on PostgreSQL 19", "goose", "sql:\n  postgres: 19\n", vacuum, "", ""},
		{"a repack on PostgreSQL 18", "goose", "", repack, "migrations/002_x.sql:5: postgres-19", ""},
		{"a repack on PostgreSQL 19", "goose", "sql:\n  postgres: 19\n", repack, "", ""},
		{"a repack without timeouts", "squawk", "sql:\n  postgres: 19\n", repack, "", ""},
		{"a second file of one version", "goose", "", "-- +goose Up\nCREATE TABLE IF NOT EXISTS items (id bigint PRIMARY KEY);\n", "migration-version", "migrations/1_items.sql"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			files := passing()
			files["agentic-kit.yaml"] += tt.sql
			files[cmp.Or(tt.file, "migrations/002_x.sql")] = tt.content

			dir := repository(t, ".", files)

			c, err := newChecker(t.Context(), dir, true, false)
			if err != nil {
				t.Fatalf("read the repository: %v", err)
			}

			var out bytes.Buffer

			err = c.run(t.Context(), only(tt.step), &out)
			if tt.want == "" {
				if err != nil {
					t.Fatalf("%s: %v, want a pass\n%s", tt.step, err, out.String())
				}

				return
			}

			if err == nil || !strings.Contains(out.String(), tt.want) {
				t.Errorf("%s: %v, want a failure with %q\n%s", tt.step, err, tt.want, out.String())
			}
		})
	}
}

// head names the commit HEAD is on.
func head(t *testing.T, dir string) string {
	t.Helper()

	sha, err := output(t.Context(), dir, "git", "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	return strings.TrimSpace(sha)
}

// TestCheckVetsTheTaggedFiles checks that kit-vet reads the files behind the
// project's build tags, as golangci-lint does.
func TestCheckVetsTheTaggedFiles(t *testing.T) {
	files := passing()
	files["agentic-kit.yaml"] = "go:\n  role: library\n  build-tags: [integration]\n"
	files["timecmp.go"] = "//go:build integration\n\npackage app\n\nimport \"time\"\n\n" +
		"// Different compares two instants.\nfunc Different(a, b time.Time) bool { return a != b }\n"

	dir := repository(t, ".", files)

	c, err := newChecker(t.Context(), dir, true, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	var out bytes.Buffer

	err = c.run(t.Context(), only("kit-vet"), &out)
	if got := failures(out.String()); err == nil || !slices.Equal(got, []string{"kit-vet"}) || !strings.Contains(out.String(), "timecmp.go") {
		t.Errorf("failed steps: %v (%v), want kit-vet on timecmp.go\n%s", got, err, out.String())
	}
}

// TestCheckIgnoresTheEnvironment sets, one at a time, a variable that turns
// a tool's check off. The step still fails on its defect.
func TestCheckIgnoresTheEnvironment(t *testing.T) {
	alone(t)

	files := passing()
	files["lost.go"] = "package app\n\nimport \"os\"\n\n// Lost drops an error.\nfunc Lost() { os.Remove(\"x\") }\n"
	files["fail_test.go"] = "package app_test\n\nimport \"testing\"\n\nfunc TestFail(t *testing.T) {\n\tt.Parallel()\n\tt.Fatal(\"the tests ran\")\n}\n"
	files["Dockerfile"] = "FROM scratch\nCOPY app /app\nRUN echo `date`\nUSER 65532:65532\nENTRYPOINT [\"/app\"]\n"
	files["build.sh"] = "#!/bin/sh\nset -eu\n\ngo build $1\n"
	files[".github/workflows/ci.yml"] = strings.Replace(files[".github/workflows/ci.yml"], "        with:\n          persist-credentials: false\n", "", 1)

	dir := repository(t, ".", files)

	// zizmor v1.33.1 reads a file named in ZIZMOR_CONFIG in place of the repository's.
	elsewhere := t.TempDir()
	write(t, elsewhere, "zizmor.yml", "rules:\n  artipacked:\n    disable: true\n")

	c, err := newChecker(t.Context(), dir, false, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	tests := []struct {
		step, variable, value string
	}{
		{"golangci-lint", "GOLANGCI_DIFF_PROCESSOR_PATCH", "x"},
		{"go test", "GOFLAGS", "-run=^$"},
		{"docker", "HADOLINT_NOFAIL", "1"},
		{"docker", "HADOLINT_IGNORE", "SC2006"},
		{"zizmor", "ZIZMOR_CONFIG", filepath.Join(elsewhere, "zizmor.yml")},
		{"shellcheck", "SHELLCHECK_OPTS", "-e SC2086"},
	}

	for _, tt := range tests {
		t.Run(tt.variable, func(t *testing.T) {
			t.Setenv(tt.variable, tt.value)

			var out bytes.Buffer

			err := c.run(t.Context(), only(tt.step), &out)
			if got := failures(out.String()); err == nil || !slices.Equal(got, []string{tt.step}) {
				t.Errorf("failed steps: %v (%v), want %s\n%s", got, err, tt.step, out.String())
			}
		})
	}
}

// TestOverrides: the variables that change what a tool checks go, and the
// one that only says where golangci-lint keeps its cache stays.
func TestOverrides(t *testing.T) {
	t.Parallel()

	for variable, want := range map[string]bool{
		"GOFLAGS=-run=^$":                  true,
		"GOLANGCI_DIFF_PROCESSOR_PATCH=x":  true,
		"GOLANGCI_LINT_CACHEPROG=./answer": true,
		"GOLANGCI_LINT_CACHE=/tmp/cache":   false,
		"HADOLINT_NOFAIL=1":                true,
		"PATH=/usr/bin":                    false,
	} {
		if got := overrides(variable); got != want {
			t.Errorf("overrides(%q) = %v, want %v", variable, got, want)
		}
	}
}

// TestCheckRefusesTheGoFlagsOfGoEnv checks the flags go env -w writes: the go
// command reads them when GOFLAGS is empty, so the environment cannot clear
// them, and the run does not start.
func TestCheckRefusesTheGoFlagsOfGoEnv(t *testing.T) {
	dir := repository(t, ".", passing())

	t.Setenv("GOENV", filepath.Join(t.TempDir(), "env"))

	if _, err := output(t.Context(), dir, "go", "env", "-w", "GOFLAGS=-run=^$"); err != nil {
		t.Fatalf("go env -w: %v", err)
	}

	_, err := newChecker(t.Context(), dir, false, false)
	wantError(t, err, "Remove it with go env -u GOFLAGS")
}

// TestCheckNeedsShellcheckForWorkflows runs actionlint with no shellcheck on
// PATH, which leaves the scripts of the workflows unchecked.
func TestCheckNeedsShellcheckForWorkflows(t *testing.T) {
	files := passing()
	files[".github/workflows/ci.yml"] = strings.Replace(files[".github/workflows/ci.yml"], "go test ./...", "go test $1", 1)

	dir := repository(t, ".", files)

	c, err := newChecker(t.Context(), dir, true, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	actionlint, err := exec.LookPath("actionlint")
	if err != nil {
		t.Fatalf("find actionlint: %v", err)
	}

	bin := t.TempDir()

	root, err := os.OpenRoot(bin)
	if err != nil {
		t.Fatalf("open %s: %v", bin, err)
	}

	if err = errors.Join(root.Symlink(actionlint, "actionlint"), root.Close()); err != nil {
		t.Fatalf("link actionlint: %v", err)
	}

	t.Setenv("PATH", bin)

	var out bytes.Buffer

	err = c.run(t.Context(), only("actionlint"), &out)
	if got := failures(out.String()); err == nil || !slices.Equal(got, []string{"actionlint"}) || !strings.Contains(out.String(), "shellcheck is not installed") {
		t.Errorf("failed steps: %v (%v), want actionlint to need shellcheck\n%s", got, err, out.String())
	}
}

// TestAuditNeedsAGitHubToken runs zizmor's online audits with no token and no
// gh to ask for one. zizmor would skip the audits and pass; the step fails.
func TestAuditNeedsAGitHubToken(t *testing.T) {
	dir := repository(t, ".", passing())

	c, err := newChecker(t.Context(), dir, true, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("PATH", t.TempDir())

	var out bytes.Buffer

	err = c.run(t.Context(), only("zizmor online"), &out)
	if got := failures(out.String()); err == nil || !slices.Equal(got, []string{"zizmor online"}) || !strings.Contains(out.String(), "need a GitHub token") {
		t.Errorf("failed steps: %v (%v), want zizmor online to need a token\n%s", got, err, out.String())
	}
}
