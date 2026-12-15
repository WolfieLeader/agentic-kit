package kit

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// configFor renders a project's configuration into a file and returns its path.
func configFor(t *testing.T, k *Kit, module, project string) string {
	t.Helper()

	p, err := ParseProject([]byte(project))
	if err != nil {
		t.Fatalf("parse the project: %v", err)
	}

	config, err := k.Config(p, module)
	if err != nil {
		t.Fatalf("render the project: %v", err)
	}

	name := filepath.Join(t.TempDir(), ConfigFile)
	if err := os.WriteFile(name, config, 0o600); err != nil {
		t.Fatalf("write the configuration: %v", err)
	}

	return name
}

// TestProjectRejects gives Config one mistake at a time and expects it to
// name the mistake.
func TestProjectRejects(t *testing.T) {
	t.Parallel()

	k := load(t)

	for name, tt := range map[string]struct{ project, want string }{
		"no go section":   {"role: service\n", "no go section"},
		"an unknown key":  {"go:\n  role: service\n  disable: [godox]\n", "field disable not found"},
		"no role":         {"go:\n  choose: [redis]\n", `role is "", want one of service, library, cli`},
		"an unknown role": {"go:\n  role: server\n", `role is "server"`},
		"a choice that is none": {
			"go:\n  role: service\n  choose: [mysql]\n", `choose: "mysql" is not a choice; the choices are yaml-through-json, redis`,
		},
		"a default pick as a choice": {
			"go:\n  role: service\n  choose: [valkey]\n", `choose: "valkey" is not a choice`,
		},
		"an exception without a reason": {
			exception("import: google.golang.org/grpc"), "exception 1: why must be a sentence",
		},
		"an exception with two targets": {
			exception("import: google.golang.org/grpc\n      linter: gosec\n      why: Both."), "name exactly one of import, pick and linter",
		},
		"an exception with no target": {
			exception("path: ^internal/\n      why: Nothing is named."), "name exactly one of import, pick and linter",
		},
		"an import nothing bans": {
			exception("import: github.com/valkey-io/valkey-go\n      why: It is the pick."), "nothing bans github.com/valkey-io/valkey-go",
		},
		"an import and its neighbors": {
			exception("import: github.com/jackc/pgx\n      why: The old driver is needed."),
			"github.com/jackc/pgx is banned as that package only; write github.com/jackc/pgx$",
		},
		"two documents": {
			"go:\n  role: cli\n---\ngo:\n  role: service\n", "agentic-kit.yaml holds more than one YAML document",
		},
		"an import wider than the ban": {
			exception("import: github.com/redis\n      why: All of it."), "nothing bans github.com/redis",
		},
		"a pick that is none": {
			exception("pick: goto\n      why: It is needed."), `pick: "goto" is no pick`,
		},
		"an import pick lifted whole": {
			exception("pick: sql\n      why: The ORM is needed."), "pick: sql bans imports; name the one to lift under import",
		},
		"a pick of another role": {
			exception("pick: fmt-print\n      why: It prints."), "pick: fmt-print is not part of this project's cli profile",
		},
		"a linter that is off": {
			exception("linter: misspell\n      path: ^docs/\n      why: It is off."), "linter: misspell is not on in the cli profile",
		},
		"a linter turned off": {
			exception("linter: errcheck\n      why: We read our errors in the logs."), "give errcheck a path or a text; a project does not turn a linter off",
		},
		"a linter turned off by a text": {
			exception("linter: gosec\n      text: .\n      why: It is noisy."), "the path and the text of gosec match everything",
		},
		"a linter turned off by a path": {
			exception("linter: govet\n      path: \\.go$\n      why: It is noisy."), "the path and the text of govet match everything",
		},
		"the linter of the suppressions": {
			exception("linter: nolintlint\n      path: ^internal/\n      why: Reasons are tedious."), "nolintlint checks every //nolint comment; it is not lifted",
		},
		"the linter of the picks": {
			exception("linter: depguard\n      path: ^internal/\n      why: Anything goes here."), "depguard enforces the picks; lift an import or a pick instead",
		},
		"a text on an import": {
			exception("import: google.golang.org/grpc\n      text: grpc\n      why: It is needed."), "text narrows a linter exception only",
		},
		"a path that is no pattern": {
			exception("import: google.golang.org/grpc\n      path: internal/(\n      why: It is needed."), "missing closing )",
		},
		"a ban with no import": {
			"go:\n  role: cli\n  bans:\n    - use: html/template\n      why: Pages are HTML.\n", "ban 1: import is required",
		},
		"a ban that names no replacement": {
			ban("import: text/template\n      why: Pages are HTML."), "ban 1: use is required: the finding says what to write instead",
		},
		"a ban without a reason": {
			ban("import: text/template\n      use: html/template"), "ban 1: why must be a sentence",
		},
		"a ban of what a pick bans": {
			ban("import: github.com/pkg/errors\n      use: errors\n      why: One way to make an error."),
			"github.com/pkg/errors is banned by errors and by ban 1",
		},
		"a ban of what a pick bans, as that package only": {
			ban("import: github.com/pkg/errors$\n      use: whatever you like\n      why: Anything goes."),
			"github.com/pkg/errors$ is banned by errors and by ban 1",
		},
		"a ban of what a pick uses": {
			ban("import: errors\n      use: a status code\n      why: Codes are compared more easily."),
			"errors is kept by one pick and banned by ban 1",
		},
		"a ban under a pick's ban": {
			ban("import: go.uber.org/zap/zaptest\n      use: a slog handler that writes to a buffer\n      why: Tests read the log."),
			"go.uber.org/zap/zaptest, which ban 1 bans, is under go.uber.org/zap, which logging already bans",
		},
		"a ban above a pick's ban": {
			ban("import: github.com/stretchr/testify\n      use: the testing package\n      why: Plain tests read more easily."),
			"github.com/stretchr/testify/mock, which mocks-by-name bans, is under github.com/stretchr/testify, which ban 1 already bans",
		},
		"a branch as the commit of adoption": {
			"go:\n  role: cli\n  adopted: main\n", `adopted: "main" is not a commit`,
		},
		"a short hash as the commit of adoption": {
			"go:\n  role: cli\n  adopted: 3d3c42e\n", `adopted: "3d3c42e" is not a commit`,
		},
		"the tag of a program run by hand": {
			"go:\n  role: cli\n  build-tags: [ignore]\n", "build-tags: ignore marks a program that is run by hand",
		},
		"the tag of a tools file": {
			"go:\n  role: cli\n  build-tags: [tools]\n", "build-tags: tools marks a file that imports programs",
		},
		"an old name of an experiment": {
			"go:\n  role: cli\n  build-tags: [boringcrypto]\n", "build-tags: the toolchain sets boringcrypto by itself",
		},
		"a ban of what a pick keeps": {
			ban("import: go.uber.org/mock\n      use: a small fake type\n      why: Fakes are read more easily."),
			"go.uber.org/mock/gomock is kept by one pick and banned by ban 1",
		},
		"two bans of one path": {
			ban("import: text/template\n      use: html/template\n      why: Pages are HTML.\n    - import: text/template\n      use: html/template\n      why: Pages are still HTML."),
			"text/template is banned by ban 1 and by ban 2",
		},
		"a build tag of the toolchain": {
			"go:\n  role: cli\n  build-tags: [linux]\n", "build-tags: the toolchain sets linux by itself",
		},
		"a build tag that is none": {
			"go:\n  role: cli\n  build-tags: [\"a b\"]\n", `build-tags: "a b" is not a build tag`,
		},
		"a build tag twice": {
			"go:\n  role: cli\n  build-tags: [e2e, e2e]\n", "build-tags: e2e is listed twice",
		},
		"generated files everywhere": {
			"go:\n  role: cli\n  generated: ['\\.go$']\n", `generated: "\\.go$" matches every file`,
		},
		"a generated pattern that does not compile": {
			"go:\n  role: cli\n  generated: ['(']\n", "generated: error parsing regexp",
		},
		"an exception twice": {
			exception("import: google.golang.org/grpc\n      why: One reason.\n    - import: google.golang.org/grpc\n      why: Another reason."),
			"exception 2 lifts what exception 1 lifts",
		},
		"a skip of every test": {
			"go:\n  role: cli\n  skips:\n    - test: Test\n      why: They are slow.\n", `skips 1: test "Test" matches everything`,
		},
		"a skip with no reason": {
			"go:\n  role: cli\n  skips:\n    - test: ^TestOnline$\n", "skips 1: why must be a sentence",
		},
		"dead code kept everywhere": {
			"go:\n  role: cli\n  unreachable:\n    - func: example\n      why: It is all used.\n", `unreachable 1: func "example" matches everything`,
		},
		"a new release that is no version": {
			"go:\n  role: cli\n  new-releases:\n    - module: golang.org/x/net\n      version: latest\n      why: It fixes a hole.\n", `new-releases 1: version "latest" is not a release`,
		},
		"a new release with no published time": {
			"go:\n  role: cli\n  new-releases:\n    - module: golang.org/x/net\n      version: v0.50.1\n      why: It fixes a hole.\n", `new-releases 1: published is missing`,
		},
		"a test timeout that is no duration": {
			"go:\n  role: cli\n  test-timeout:\n    duration: 2 minutes\n    why: The tests are slow.\n", `test-timeout: duration "2 minutes" is not a duration`,
		},
		"a layout with no folders": {
			"go:\n  role: cli\n  layout:\n    slices: [internal/*]\n", "layout: folders is required",
		},
		"a layout folder above go.mod": {
			"go:\n  role: cli\n  layout:\n    folders: [../shared]\n", `layout: folders: "../shared" is not a folder relative to go.mod`,
		},
		"an edge between folders that are no slices": {
			"go:\n  role: cli\n  layout:\n    folders: [., internal/*]\n    slices: [internal/orders]\n    edges:\n      - from: internal/orders\n        to: internal/users\n        why: An order names its buyer.\n",
			`layout: edges 1: "internal/users" is not a slice`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			p, err := ParseProject([]byte(tt.project))
			if err == nil {
				_, err = k.Config(p, "example.com/app")
			}

			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want an error with %q", err, tt.want)
			}
		})
	}
}

// ban returns a cli project with bans, written as their lines.
func ban(lines string) string {
	return "go:\n  role: cli\n  bans:\n    - " + lines + "\n"
}

// exception returns a cli project with one exception, written as its lines.
func exception(lines string) string {
	return "go:\n  role: cli\n  exceptions:\n    - " + lines + "\n"
}

// TestChoices lints the fixtures of every choice with a profile that takes
// it: what the choice bans is reported, and what it keeps passes, including
// the package its default bans.
func TestChoices(t *testing.T) {
	k := load(t)

	for _, c := range k.Choices() {
		t.Run(c.ID, func(t *testing.T) {
			config := configFor(t, k, fixturesModule, "go:\n  role: service\n  choose: ["+c.ID+"]\n")
			folder := strings.TrimPrefix(ChoiceFixture(c.ID), Fixtures+"/")
			got := lint(t, config, Fixtures, "./"+folder+"/...")
			want := wants(t, Fixtures, folder)

			for _, f := range want {
				if !slices.ContainsFunc(got, func(r reported) bool { return r.finding == f }) {
					t.Errorf("not reported: %s", f)
				}
			}

			for _, r := range got {
				if !slices.Contains(want, r.finding) {
					t.Errorf("reported and not expected: %s: %s", r.finding, r.text)
				}

				if !strings.Contains(r.text, c.Message()) {
					t.Errorf("%s: the message does not name the choice: %s", r.finding, r.text)
				}
			}

			if len(want) == 0 {
				t.Errorf("the fixtures of %s expect no finding", c.ID)
			}

			// The rest of the stack stays: apart from the two picks, the
			// flagged fixtures get the findings of the profile without the choice.
			replaced := k.pick(c.InsteadOf).Message()
			others := func(findings []reported) []reported {
				return slices.DeleteFunc(findings, func(r reported) bool {
					return strings.Contains(r.text, replaced) || strings.Contains(r.text, c.Message())
				})
			}

			with, without := others(lint(t, config, Fixtures, "./flagged/...")), others(lint(t, ProfilePath("service"), Fixtures, "./flagged/..."))

			for _, r := range without {
				if !slices.Contains(with, r) {
					t.Errorf("not reported with the choice: %s: %s", r.finding, r.text)
				}
			}

			for _, r := range with {
				if !slices.Contains(without, r) {
					t.Errorf("reported with the choice only: %s: %s", r.finding, r.text)
				}
			}
		})
	}
}

// lineOf returns the number of the one line of a fixture file that holds the text.
func lineOf(t *testing.T, file, text string) int {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(Fixtures, file))
	if err != nil {
		t.Fatalf("read the fixture: %v", err)
	}

	found := 0

	for i, line := range strings.Split(string(data), "\n") {
		if strings.Contains(line, text) {
			if found != 0 {
				t.Fatalf("%q is on two lines of %s", text, file)
			}

			found = i + 1
		}
	}

	if found == 0 {
		t.Fatalf("%q is not in %s", text, file)
	}

	return found
}

// TestExceptions lints the flagged fixtures with one exception at a time.
// Against the profile without it, the exception must lift exactly the
// findings it names: no other finding goes, and none is added.
func TestExceptions(t *testing.T) {
	k := load(t)

	const imports, calls, io = "flagged/imports.go", "flagged/calls.go", "flagged/io.go"

	baseline := lint(t, ProfilePath("service"), Fixtures, "./flagged/...")

	for name, tt := range map[string]struct {
		exception string
		lifted    []finding
	}{
		"an import and what is under it": {
			"import: google.golang.org/grpc\n      why: A dependency takes grpc dial options.",
			[]finding{
				{imports, "depguard", lineOf(t, imports, `"google.golang.org/grpc"`)},
				{imports, "depguard", lineOf(t, imports, `"google.golang.org/grpc/codes"`)},
			},
		},
		"one package only": {
			"import: google.golang.org/grpc$\n      why: A dependency takes grpc dial options.",
			[]finding{{imports, "depguard", lineOf(t, imports, `"google.golang.org/grpc"`)}},
		},
		"a package that is banned on its own": {
			"import: github.com/jackc/pgx$\n      why: The old driver is needed.",
			[]finding{{imports, "depguard", lineOf(t, imports, `"github.com/jackc/pgx"`)}},
		},
		"an import in another folder": {
			"import: google.golang.org/grpc\n      path: ^clean/\n      why: A dependency takes grpc dial options.",
			nil,
		},
		"a call in one file": {
			"pick: panic\n      path: ^flagged/calls\\.go$\n      why: Must is called with constants at start-up.",
			[]finding{{calls, "forbidigo", lineOf(t, calls, "panic(ErrEmpty)")}},
		},
		"one message of a linter": {
			"linter: gosec\n      text: ^G501\n      why: The checksum is not a security measure.",
			[]finding{{io, "gosec", lineOf(t, io, `"crypto/md5"`)}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			config := configFor(t, k, fixturesModule, "go:\n  role: service\n  exceptions:\n    - "+tt.exception+"\n")
			got := lint(t, config, Fixtures, "./flagged/...")

			for _, r := range got {
				if !slices.Contains(baseline, r) {
					t.Errorf("reported with the exception only: %s: %s", r.finding, r.text)
				}
			}

			var lifted []finding

			for _, r := range baseline {
				if !slices.Contains(got, r) {
					lifted = append(lifted, r.finding)
				}
			}

			for _, f := range tt.lifted {
				if !slices.Contains(lifted, f) {
					t.Errorf("not lifted: %s", f)
				}
			}

			for _, f := range lifted {
				if !slices.Contains(tt.lifted, f) {
					t.Errorf("lifted and not named by the exception: %s", f)
				}
			}
		})
	}
}

// TestBuiltKitIsTheSources checks that the kit a command is built with is the
// one in this folder: every source file is embedded.
func TestBuiltKitIsTheSources(t *testing.T) {
	t.Parallel()

	built, err := Built()
	if err != nil {
		t.Fatalf("load the built kit: %v", err)
	}

	want, err := load(t).Profile("service")
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	got, err := built.Profile("service")
	if err != nil {
		t.Fatalf("render the built kit: %v", err)
	}

	if string(got) != string(want) {
		t.Error("the built kit renders another service profile than the sources")
	}
}

// TestConfigIsMarked checks that a rendered configuration starts with the
// marker sync knows its own files by, and that a profile does not.
func TestConfigIsMarked(t *testing.T) {
	t.Parallel()

	k := load(t)

	config, err := k.Config(&Project{Role: "library"}, "")
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	if !strings.HasPrefix(string(config), ConfigMarker) {
		t.Errorf("the configuration does not start with %q", ConfigMarker)
	}

	// Apart from its head, a project with no choice and no exception gets its role's profile.
	profile, err := k.Profile("library")
	if err != nil {
		t.Fatalf("render the profile: %v", err)
	}

	body := regexp.MustCompile(`(?s)^(#[^\n]*\n)+`)
	if got, want := body.ReplaceAllString(string(config), ""), body.ReplaceAllString(string(profile), ""); got != want {
		t.Error("a project without choices or exceptions differs from the library profile")
	}
}

// TestNolintGoesAroundThePicks checks, with the installed golangci-lint, why
// kit sync -check reads the code: a comment that names depguard hides an
// import ban, and nolintlint accepts it because it names a linter and gives
// a reason. No setting of golangci-lint prevents that.
func TestNolintGoesAroundThePicks(t *testing.T) {
	config := configFor(t, load(t), "example.com/app", "go:\n  role: service\n")

	const source = "// Package app rolls dice.\npackage app\n\nimport (\n\t\"math/rand\"%s\n)\n\n" +
		"// Roll returns a number from one to six.\nfunc Roll() int { return rand.Intn(6) + 1 } //nolint:gosec // A game, not a secret.\n"

	linters := func(comment string) []string {
		dir := t.TempDir()

		for name, content := range map[string]string{
			"go.mod": "module example.com/app\n\ngo 1.27.0\n",
			"app.go": strings.Replace(source, "%s", comment, 1),
		} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
				t.Fatalf("write %s: %v", name, err)
			}
		}

		var names []string
		for _, r := range lint(t, config, dir, "./...") {
			names = append(names, r.linter)
		}

		return names
	}

	if got := linters(""); !slices.Equal(got, []string{"depguard"}) {
		t.Fatalf("without the comment: got %v, want one depguard finding", got)
	}

	if got := linters(" //nolint:depguard // The old generator is fine here."); len(got) != 0 {
		t.Errorf("with the comment: got %v; if depguard still reports, the check need not read the code", got)
	}
}

// TestNolintOnItsOwnLineCoversWhatFollows shows why kit sync -check refuses a
// suppression on a line of its own: golangci-lint stretches it over the whole
// function below it, and above the package clause over the file, so a
// finding far from the comment goes with it.
func TestNolintOnItsOwnLineCoversWhatFollows(t *testing.T) {
	config := configFor(t, load(t), "example.com/app", "go:\n  role: service\n")

	const (
		reason = "//nolint:gosec // A game, not a secret.\n"
		source = "// Package app rolls dice.\n%spackage app\n\nimport \"math/rand/v2\"\n\n" +
			"// Roll returns a number from one to six.\n%sfunc Roll() int {\n\tconst sides = 6\n\n\treturn rand.IntN(sides) + 1\n}\n\n" +
			"// Flip returns heads or tails.\nfunc Flip() bool {\n\treturn rand.IntN(2) == 0\n}\n"
	)

	lines := func(abovePackage, aboveRoll string) []int {
		dir := t.TempDir()

		for name, content := range map[string]string{
			"go.mod": "module example.com/app\n\ngo 1.27.0\n",
			"app.go": fmt.Sprintf(source, abovePackage, aboveRoll),
		} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
				t.Fatalf("write %s: %v", name, err)
			}
		}

		var found []int

		for _, r := range lint(t, config, dir, "./...") {
			if r.linter == "gosec" {
				found = append(found, r.line)
			}
		}

		slices.Sort(found)

		return found
	}

	if got := lines("", ""); len(got) != 2 {
		t.Fatalf("without a comment: gosec reports lines %v, want one in each function", got)
	}

	if got := lines("", reason); len(got) != 1 {
		t.Errorf("above Roll: gosec reports lines %v, want the one in Flip only", got)
	}

	if got := lines(reason, ""); len(got) != 0 {
		t.Errorf("above the package clause: gosec reports lines %v, want none", got)
	}
}

// TestNolintStretchesUnderAnAlignedComment shows that a suppression at the
// end of a line is not always for that line alone: gofmt aligns the comment
// on the next import under it, golangci-lint takes that comment for what the
// suppression is above, and the finding on the second line goes too.
func TestNolintStretchesUnderAnAlignedComment(t *testing.T) {
	config := configFor(t, load(t), "example.com/app", "go:\n  role: service\n")

	const source = "// Package app hashes for old peers.\npackage app\n\nimport (\n" +
		"\t\"crypto/md5\"  //nolint:gosec // A checksum, not a signature.\n\t\"crypto/sha1\"%s\n)\n\n" +
		"// Sizes are the sizes of the two hashes.\nconst Sizes = md5.Size + sha1.Size\n"

	hashReported := func(second string) bool {
		dir := t.TempDir()

		for name, content := range map[string]string{
			"go.mod": "module example.com/app\n\ngo 1.27.0\n",
			"app.go": fmt.Sprintf(source, second),
		} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
				t.Fatalf("write %s: %v", name, err)
			}
		}

		return slices.ContainsFunc(lint(t, config, dir, "./..."), func(r reported) bool {
			return r.linter == "gosec" && r.line == 6
		})
	}

	if !hashReported("") {
		t.Fatal("gosec does not report the import of crypto/sha1 on line 6")
	}

	if hashReported(" // Old peers send these.") {
		t.Error("gosec still reports line 6 under an aligned comment; if it does, the check need not refuse this")
	}
}

// TestGodoclintReadsItsOwnFile shows why kit sync refuses godoclint's own
// configuration files: one next to go.mod replaces the kit's settings for
// the whole module, and one in a folder below replaces them there.
// golangci-lint's cache does not see the file, so each run gets a new one.
func TestGodoclintReadsItsOwnFile(t *testing.T) {
	const (
		source = "// Package %[1]s has one function.\npackage %[1]s\n\n// Version returns the version.\nfunc Version() string { return \"1\" }\n"
		second = "// Package %[1]s has a second package comment.\npackage %[1]s\n"
	)

	reported := func(own string) []string {
		t.Setenv("GOLANGCI_LINT_CACHE", t.TempDir())

		dir := t.TempDir()
		files := map[string]string{
			"go.mod":     "module example.com/app\n\ngo 1.27.0\n",
			"app.go":     strings.ReplaceAll(source, "%[1]s", "app"),
			"doc.go":     strings.ReplaceAll(second, "%[1]s", "app"),
			"sub/sub.go": strings.ReplaceAll(source, "%[1]s", "sub"),
			"sub/doc.go": strings.ReplaceAll(second, "%[1]s", "sub"),
		}

		if own != "" {
			files[own] = "default: none\n"
		}

		for name, content := range files {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o750); err != nil {
				t.Fatalf("make the folder of %s: %v", name, err)
			}

			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
				t.Fatalf("write %s: %v", name, err)
			}
		}

		var where []string

		for _, r := range lint(t, ProfilePath("library"), dir, "./...") {
			if r.linter == "godoclint" {
				where = append(where, r.file)
			}
		}

		slices.Sort(where)

		return where
	}

	for own, want := range map[string][]string{
		"":                    {"app.go", "doc.go", "sub/doc.go", "sub/sub.go"},
		".godoclint.yaml":     nil,
		"sub/.godoc-lint.yml": {"app.go", "doc.go"},
	} {
		if got := reported(own); !slices.Equal(got, want) {
			t.Errorf("with %q: godoclint reported in %v, want %v", own, got, want)
		}
	}
}

// module writes a module with the given files and returns its folder.
func module(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()
	files["go.mod"] = "module example.com/app\n\ngo 1.27.0\n"

	for name, content := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o750); err != nil {
			t.Fatalf("make the folder of %s: %v", name, err)
		}

		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	return dir
}

// TestProjectBans checks that a project's own ban is reported with its
// message, that an exception lifts it where the project says, and that the
// kit's picks stay in force next to it.
func TestProjectBans(t *testing.T) {
	const (
		banned = "go:\n  role: library\n  bans:\n" +
			"    - import: net/http/httptest\n      use: a real server in a test file\n      why: A test server does not belong in production code.\n"
		inTests = banned + "  exceptions:\n    - import: net/http/httptest\n      path: _test\\.go$\n      why: Tests start the test server.\n"
		source  = "// Package app serves pages.\npackage app\n\nimport (\n\t_ \"math/rand\"\n\t_ \"net/http/httptest\"\n)\n"
		test    = "package app\n\nimport _ \"net/http/httptest\"\n"
	)

	k := load(t)
	dir := module(t, map[string]string{"app.go": source, "app_test.go": test})

	found := func(project string) []string {
		var where []string

		for _, r := range lint(t, configFor(t, k, "example.com/app", project), dir, "./...") {
			if r.linter != "depguard" {
				continue
			}

			if r.line == 6 && !strings.Contains(r.text, "use a real server in a test file. A test server does not belong in production code.") {
				t.Errorf("the ban's message is %q", r.text)
			}

			where = append(where, r.file+":"+strconv.Itoa(r.line))
		}

		slices.Sort(where)

		return where
	}

	for name, tt := range map[string]struct {
		project string
		want    []string
	}{
		"no ban":                 {"go:\n  role: library\n", []string{"app.go:5"}},
		"a ban":                  {banned, []string{"app.go:5", "app.go:6", "app_test.go:3"}},
		"a ban lifted for tests": {inTests, []string{"app.go:5", "app.go:6"}},
	} {
		if got := found(tt.project); !slices.Equal(got, tt.want) {
			t.Errorf("%s: depguard reports %v, want %v", name, got, tt.want)
		}
	}
}

// TestExhaustiveChecksTheModulesEnums checks that a synced configuration holds
// a switch on the module's own enum to every member, and leaves a switch on
// another package's enum to its default branch: no project can add a member to
// reflect.Kind, and listing its 26 others is the only other fix.
func TestExhaustiveChecksTheModulesEnums(t *testing.T) {
	const source = "// Package app switches over enums.\npackage app\n\nimport \"reflect\"\n\n" +
		"// Color is an enum.\ntype Color int\n\n// The colors.\nconst (\n\tRed Color = iota\n\tBlue\n)\n\n" +
		"// Hex misses a color.\nfunc Hex(c Color) string {\n\tswitch c {\n\tcase Red:\n\t\treturn \"#f00\"\n\tdefault:\n\t\treturn \"\"\n\t}\n}\n\n" +
		"// Describe names a string and leaves every other kind to its default branch.\nfunc Describe(v reflect.Value) string {\n" +
		"\tswitch v.Kind() {\n\tcase reflect.String:\n\t\treturn v.String()\n\tdefault:\n\t\treturn v.Kind().String()\n\t}\n}\n"

	dir := module(t, map[string]string{"app.go": source})

	var lines []int

	for _, r := range lint(t, configFor(t, load(t), "example.com/app", "go:\n  role: service\n"), dir, "./...") {
		if r.linter == "exhaustive" {
			lines = append(lines, r.line)
		}
	}

	if want := []int{17}; !slices.Equal(lines, want) {
		t.Errorf("exhaustive reports lines %v, want %v: the switch on Color alone", lines, want)
	}
}

// TestBuildTagsAreLinted checks that a file behind one of the project's build
// tags is linted, which it is not until the project lists the tag.
func TestBuildTagsAreLinted(t *testing.T) {
	k := load(t)
	dir := module(t, map[string]string{
		"app.go": "// Package app is tested against a real database.\npackage app\n",
		"db_test.go": "//go:build integration\n\npackage app\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\n" +
			"func TestDatabase(t *testing.T) {\n\tt.Parallel()\n\ttime.Sleep(time.Second)\n}\n",
	})

	for project, want := range map[string]int{
		"go:\n  role: service\n":                              0,
		"go:\n  role: service\n  build-tags: [integration]\n": 1,
	} {
		if got := lint(t, configFor(t, k, "example.com/app", project), dir, "./..."); len(got) != want {
			t.Errorf("with %q: %d findings, want %d: %v", project, len(got), want, got)
		}
	}
}

// TestBuildTagsAreQuoted checks that a tag reaches golangci-lint as the
// project wrote it: YAML reads a bare true as a boolean and 1.10 as a number.
func TestBuildTagsAreQuoted(t *testing.T) {
	t.Parallel()

	config, err := os.ReadFile(configFor(t, load(t), "example.com/app", "go:\n  role: cli\n  build-tags: ['true', e2e]\n"))
	if err != nil {
		t.Fatalf("read the configuration: %v", err)
	}

	if want := "  build-tags:\n    - \"true\"\n    - \"e2e\"\n"; !strings.Contains(string(config), want) {
		t.Errorf("the configuration does not hold %q", want)
	}
}

// TestParseProjectAllowsOtherKits checks that agentic-kit.yaml may carry
// top-level sections for other language kits while still rejecting unknown
// fields inside the go section.
func TestParseProjectAllowsOtherKits(t *testing.T) {
	t.Parallel()

	p, err := ParseProject([]byte("go:\n  role: service\ntypescript:\n  role: web\nsql:\n  dialect: postgres\n"))
	if err != nil {
		t.Fatalf("parse multi-kit project: %v", err)
	}

	if p.Role != "service" {
		t.Errorf("role = %q, want service", p.Role)
	}

	if _, err := ParseProject([]byte("go:\n  role: service\n  unknown: true\ntypescript:\n  role: web\n")); err == nil || !strings.Contains(err.Error(), "field unknown not found") {
		t.Errorf("unknown field inside go: got %v, want unknown field error", err)
	}
}
