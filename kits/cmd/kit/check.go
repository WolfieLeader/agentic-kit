package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/docker"
	actions "github.com/WolfieLeader/agentic-kit/kits/github-actions"
	kit "github.com/WolfieLeader/agentic-kit/kits/go"
	hc "github.com/WolfieLeader/agentic-kit/kits/html-css"
	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
	"github.com/WolfieLeader/agentic-kit/kits/kubernetes"
	sqlkit "github.com/WolfieLeader/agentic-kit/kits/sql"
	"github.com/WolfieLeader/agentic-kit/kits/terraform"
	ts "github.com/WolfieLeader/agentic-kit/kits/typescript"
	"go.yaml.in/yaml/v4"
)

// govulncheck is the release of the dependency scan the check runs. It has no
// binary release: the go command builds it, and checks it against go.sum's
// public record.
const govulncheck = "golang.org/x/vuln/cmd/govulncheck@v1.10.0"

// A step is one check or fix step of `kit`.
type kitStep struct {
	name string
	// fast steps read files and nothing else: no network, and none of the
	// project's code runs. The fast run, which the pre-commit hook makes, is
	// these.
	fast bool
	run  func(*checker, context.Context) error
}

func steps() []kitStep {
	return []kitStep{
		{"kit sync", true, (*checker).synced},
		{"modules", true, (*checker).modules},
		{"golangci-lint", true, goOnly((*checker).lint)},
		{"kit-vet", true, goOnly((*checker).vet)},
		{"test files", true, goOnly((*checker).testFiles)},
		{"architecture", true, goOnly((*checker).architecture)},
		{"deadcode", false, goOnly((*checker).deadCode)},
		{"typescript toolchain", true, repoStep(ts.CheckToolchain)},
		{"oxfmt", true, repoStep(ts.Oxfmt)},
		{"oxlint", true, repoStep(ts.Oxlint)},
		{"type check", true, repoStep(ts.TypeCheck)},
		{"html-css toolchain", true, repoStep(hc.CheckToolchain)},
		{"html-css format", true, repoStep(hc.Format)},
		{"stylelint", true, repoStep(hc.Stylelint)},
		{"html-validate", true, repoStep(hc.HTMLValidate)},
		{"gitleaks", true, (*checker).secrets},
		{"typos", true, (*checker).spelling},
		{"lychee", true, (*checker).links},
		{"rumdl", true, (*checker).markdown},
		{"actionlint", true, repoStep(actions.Actionlint)},
		{"zizmor", true, repoStep(actions.Zizmor)},
		{"github actions", true, repoStep(actions.Checks)},
		{"shellcheck", true, (*checker).shell},
		{"shfmt", true, (*checker).shellFormat},
		{"docker", true, repoStep(docker.Check)},
		{"checkmake", true, (*checker).makefiles},
		{"squawk", true, repoStep(sqlkit.Squawk)},
		{"goose", true, repoStep(sqlkit.Goose)},
		{"drizzle", true, repoStep(sqlkit.CheckDrizzle)},
		{"migration runner", true, repoStep(sqlkit.MigrationRunner)},
		{"migration history", true, repoStep(sqlkit.MigrationHistory)},
		{"sqlc", true, (*checker).sqlQueries},
		{"buf", true, (*checker).protos},
		{"kubernetes", true, repoStep(kubernetes.Manifests)},
		{"terraform checks", true, repoStep(terraform.Checks)},
		{"terraform fmt", true, repoStep(terraform.Format)},
		{"tflint", true, repoStep(terraform.TFLint)},
		{"terraform validate", false, repoStep(terraform.Validate)},
		{"go mod tidy", false, goOnly((*checker).tidy)},
		{"go generate", false, goOnly((*checker).generated)},
		{"go test", false, goOnly((*checker).tests)},
		{"vitest", false, repoStep(ts.Vitest)},
	}
}

// auditSteps are the checks that ask the network: databases of known
// vulnerabilities change every day, so their answer does too. kit check stays
// offline and gives the same answer every run; kit audit runs these.
func auditSteps() []kitStep {
	return []kitStep{
		{"govulncheck", false, goOnly((*checker).dependencies)},
		{"osv-scanner", false, (*checker).lockfiles},
		{"docker images", false, repoStep(docker.ScanImages)},
		{"zizmor online", false, repoStep(actions.ZizmorOnline)},
		{"terraform init", false, repoStep(terraform.Init)},
		{"release age", false, goOnly((*checker).releaseAge)},
	}
}

func fixSteps() []kitStep {
	return []kitStep{
		{"kit sync", true, (*checker).syncConfig},
		{"golangci-lint", true, goOnly((*checker).lintFix)},
		{"oxlint", true, repoStep(ts.OxlintFix)},
		{"oxfmt", true, repoStep(ts.OxfmtFix)},
		{"html-css format", true, repoStep(hc.FormatFix)},
		{"shfmt", true, (*checker).shellFix},
		{"buf", true, (*checker).protosFix},
		{"drizzle", true, repoStep(sqlkit.FixDrizzle)},
		{"rumdl", true, (*checker).markdownFix},
	}
}

// repoStep runs a step a kit's package holds over the checker's repository.
func repoStep(run func(context.Context, *step.Repo) error) func(*checker, context.Context) error {
	return func(c *checker, ctx context.Context) error { return run(ctx, &c.Repo) }
}

// goOnly runs a step of the Go kit in a folder with a go.mod, and skips it
// in any other.
func goOnly(run func(*checker, context.Context) error) func(*checker, context.Context) error {
	return func(c *checker, ctx context.Context) error {
		if !c.goModule {
			return step.Inapplicable("no go.mod here")
		}

		return run(c, ctx)
	}
}

// checker is one run of the checks over a project.
type checker struct {
	step.Repo
	// shells maps each shell script of the repository to its shell, once
	// they are found.
	shells map[string]string
	// goModule says that the project folder has a go.mod: the Go kit's
	// steps run only then.
	goModule bool
	fast     bool
	quiet    bool
}

// check runs the project's checks: all of them, or the fast ones.
func check(ctx context.Context, dir string, fast, quiet bool, out io.Writer) error {
	if err := hasProjectFile(dir); err != nil {
		return err
	}

	c, err := newChecker(ctx, dir, fast, quiet)
	if err != nil {
		return err
	}

	chosen := steps()
	if fast {
		chosen = slices.DeleteFunc(chosen, func(s kitStep) bool { return !s.fast })
	}

	return c.run(ctx, chosen, out)
}

// fix syncs the configuration and applies safe mechanical fixes offline.
func fix(ctx context.Context, dir string, out io.Writer) error {
	if err := hasProjectFile(dir); err != nil {
		return err
	}

	c, err := newChecker(ctx, dir, true, false)
	if err != nil {
		return err
	}

	return c.run(ctx, fixSteps(), out)
}

// audit runs the checks that ask the network.
func audit(ctx context.Context, dir string, quiet bool, out io.Writer) error {
	if err := hasProjectFile(dir); err != nil {
		return err
	}

	c, err := newChecker(ctx, dir, false, quiet)
	if err != nil {
		return err
	}

	return c.run(ctx, auditSteps(), out)
}

// hasProjectFile fails when the folder has no readable agentic-kit.yaml, or
// one with a section no kit reads.
func hasProjectFile(dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("open the project folder: %w", err)
	}

	_, _, err = projectFile(root)

	return errors.Join(err, root.Close())
}

// run runs the steps one after the other and reports every one: whoever
// fixes one failure sees the others too. With quiet set, only failing steps
// are printed.
func (c *checker) run(ctx context.Context, chosen []kitStep, out io.Writer) error {
	var failed []string

	for _, s := range chosen {
		err := s.run(c, ctx)

		var (
			nothing step.Inapplicable
			noted   step.Note
		)

		switch {
		case errors.As(err, &nothing):
			if !c.quiet {
				err = step.Say(out, "skip  %s: %s\n", s.name, nothing)
			} else {
				err = nil
			}
		case errors.As(err, &noted):
			if !c.quiet {
				err = step.Say(out, "note  %s\n%s\n", s.name, indent(string(noted)))
			} else {
				err = nil
			}
		case err != nil:
			failed = append(failed, s.name)
			err = step.Say(out, "FAIL  %s\n%s\n", s.name, indent(err.Error()))
		case !c.quiet:
			err = step.Say(out, "ok    %s\n", s.name)
		}

		if err != nil {
			return err
		}
	}

	if len(failed) > 0 {
		return fmt.Errorf("%d of the checks failed: %s", len(failed), strings.Join(failed, ", "))
	}

	return nil
}

func indent(text string) string {
	return "      " + strings.ReplaceAll(strings.TrimRight(text, "\n"), "\n", "\n      ")
}

func newChecker(ctx context.Context, dir string, fast, quiet bool) (*checker, error) {
	// git prints the repository's path with its links resolved, and the two
	// paths are compared below.
	module, err := filepath.Abs(dir)
	if err == nil {
		module, err = filepath.EvalSymlinks(module)
	}

	if err != nil {
		return nil, fmt.Errorf("find the project folder: %w", err)
	}

	repo, err := step.Output(ctx, module, "git", "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("the project is not in a git repository, and the checks read what git tracks: %w", err)
	}

	c := &checker{Module: module, Dir: strings.TrimSpace(repo), fast: fast, quiet: quiet}

	if _, err = os.Stat(filepath.Join(module, "go.mod")); err == nil {
		c.goModule = true
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("look for go.mod: %w", err)
	}

	if c.goModule {
		// The go command reads GOFLAGS from the file go env -w writes when the
		// variable is empty (cmd/go/internal/cfg/cfg.go:437), so taking it out
		// of the environment does not clear it.
		var flags string

		flags, err = step.Output(ctx, module, "go", "env", "GOFLAGS")
		if err != nil {
			return nil, fmt.Errorf("read the go command's GOFLAGS: %w", err)
		}

		if flags = strings.TrimSpace(flags); flags != "" {
			return nil, fmt.Errorf("the go command's configuration sets GOFLAGS to %q, and every go command of the checks would take it: kit check sets the flags it needs itself. Remove it with go env -u GOFLAGS", flags)
		}
	}

	err = c.list(ctx)

	return c, err
}

// list reads the files git tracks or would add. A file that is tracked and
// deleted from the folder is left out, and so are links, submodules and
// repositories of their own.
func (c *checker) list(ctx context.Context) error {
	tracked, err := step.Output(ctx, c.Dir, "git", "ls-files", "-z", "--stage")
	if err != nil {
		return fmt.Errorf("list the repository's files: %w", err)
	}

	untracked, err := step.Output(ctx, c.Dir, "git", "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return fmt.Errorf("list the repository's files: %w", err)
	}

	root, err := os.OpenRoot(c.Dir)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	c.Files = c.Files[:0]

	// A submodule is an entry of mode 160000, whether its folder is checked
	// out, empty or missing.
	for entry := range strings.SplitSeq(strings.TrimRight(tracked, "\x00"), "\x00") {
		if mode, name, ok := strings.Cut(entry, "\t"); ok && !strings.HasPrefix(mode, "160000 ") {
			c.add(root, name)
		}
	}

	// git lists a repository of its own inside the folder as one entry that
	// ends in a slash.
	for name := range strings.SplitSeq(strings.TrimRight(untracked, "\x00"), "\x00") {
		if !strings.HasSuffix(name, "/") {
			c.add(root, name)
		}
	}

	slices.Sort(c.Files)
	c.Files = slices.Compact(c.Files)

	return root.Close()
}

// add adds a name git lists to the files when it is a regular file.
func (c *checker) add(root *os.Root, name string) {
	if info, err := root.Lstat(name); err == nil && info.Mode().IsRegular() {
		c.Files = append(c.Files, name)
	}
}

func (c *checker) synced(ctx context.Context) error {
	return sync(c.Module, true, io.Discard)
}

func (c *checker) syncConfig(ctx context.Context) error {
	return sync(c.Module, false, io.Discard)
}

// modules finds the Go modules of the repository that no run of the checks
// reads. The Go steps run ./... in the project's folder, and ./... leaves out
// a folder with a go.mod of its own (`go help packages`). Such a module is a
// project with its own agentic-kit.yaml and its own run, or test data in a
// testdata folder, which ./... leaves out as well.
func (c *checker) modules(context.Context) error {
	within, err := filepath.Rel(c.Dir, c.Module)
	if err != nil {
		return fmt.Errorf("find the project in the repository: %w", err)
	}

	own := path.Join(filepath.ToSlash(within), "go.mod")

	others := c.Matched(func(file string) bool { return path.Base(file) == "go.mod" && file != own })
	if len(others) == 0 {
		return step.Inapplicable("the repository has no other go.mod")
	}

	var unchecked []string

	for _, file := range others {
		folder := path.Dir(file)
		if !slices.Contains(strings.Split(folder, "/"), "testdata") && !slices.Contains(c.Files, path.Join(folder, kit.ProjectFile)) {
			unchecked = append(unchecked, file)
		}
	}

	if len(unchecked) == 0 {
		return nil
	}

	return fmt.Errorf("no run of the checks reads these modules: the Go steps stop at a folder with a go.mod of its own. "+
		"Write an %s next to each go.mod and run kit check in its folder, or move a module that is test data into a folder named testdata.\n%s",
		kit.ProjectFile, strings.Join(unchecked, "\n"))
}

// checkLintVersion checks that the installed golangci-lint is the release the
// configuration was rendered for: another one has other linters and checks.
func (c *checker) checkLintVersion(ctx context.Context) error {
	k, err := kit.Built()
	if err != nil {
		return fmt.Errorf("load the kit: %w", err)
	}

	version, err := step.Output(ctx, c.Module, "golangci-lint", "version", "--short")
	if err != nil {
		return err
	}

	if got := "v" + strings.TrimSpace(version); got != k.Version {
		return fmt.Errorf("golangci-lint is %s, and the kit pins %s", got, k.Version)
	}

	return nil
}

// lint runs golangci-lint, after checking its pinned version.
func (c *checker) lint(ctx context.Context) error {
	if err := c.checkLintVersion(ctx); err != nil {
		return err
	}

	// golangci-lint lets one run at a time work, and a second one gives up
	// after five seconds. With this it waits: a hook is not failed by the
	// run an editor started.
	return step.Tool(ctx, c.Module, "golangci-lint", "run", "--allow-serial-runners", "./...")
}

// lintFix runs golangci-lint's formatters and auto-fixers, reporting any
// findings that require a manual fix.
func (c *checker) lintFix(ctx context.Context) error {
	if err := c.checkLintVersion(ctx); err != nil {
		return err
	}

	return step.Tool(ctx, c.Module, "golangci-lint", "run", "--fix", "--allow-serial-runners", "./...")
}

// vet runs kit-vet (custom Go static analyzers + x/tools passes omitted from
// golangci-lint's govet): the go.mod tool, or else the one on PATH. Without
// either it fails, as every other missing tool does.
func (c *checker) vet(ctx context.Context) error {
	// The project's go.mod pins its kit-vet; one on PATH may be another release.
	command := []string{"go", "tool", "kit-vet", "./..."}

	if !c.hasGoModTool("kit-vet") {
		if _, err := exec.LookPath("kit-vet"); err != nil {
			return errors.New("kit-vet is not installed, and the kit's own analyzers would go unrun: " +
				"go get -tool github.com/WolfieLeader/agentic-kit/kits/go/analyzers/cmd/kit-vet (kits/go/analyzers/README.md)")
		}

		command = []string{"kit-vet", "./..."}
	}

	project, err := c.project()
	if err != nil {
		return err
	}

	// Some analyzers skip what a role does on purpose, such as a cli that
	// catches only SIGINT. An environment variable, not a flag: a kit-vet
	// pinned at an older release ignores it instead of failing.
	env := []string{roleEnv + "=" + project.Role}

	// kit-vet takes -tags and does nothing with it (x/tools v0.54.0,
	// go/analysis/internal/analysisflags/flags.go:86). The go command it
	// loads the packages with takes the tags from GOFLAGS.
	if len(project.Tags) > 0 {
		env = append(env, "GOFLAGS=-tags="+strings.Join(project.Tags, ","))
	}

	stdout, stderr, err := step.Execute(ctx, c.Module, "", env, command[0], command[1:]...)
	if err != nil {
		return step.Failure(stdout, stderr, err)
	}

	return nil
}

// roleEnv names the variable that tells kit-vet the project's role
// (analyzers.RoleEnv; TestVetPassesTheRole fails when the two differ).
const roleEnv = "AGENTIC_KIT_ROLE"

// buildTags returns the project's build tags, as -tags takes them.
func (c *checker) buildTags() (string, error) {
	project, err := c.project()
	if err != nil {
		return "", err
	}

	return strings.Join(project.Tags, ","), nil
}

// project reads the project's agentic-kit.yaml.
func (c *checker) project() (*kit.Project, error) {
	root, err := os.OpenRoot(c.Module)
	if err != nil {
		return nil, fmt.Errorf("open the project folder: %w", err)
	}

	project, _, _, err := render(root)
	if err = errors.Join(err, root.Close()); err != nil {
		return nil, err
	}

	return project, nil
}

func (c *checker) hasGoModTool(name string) bool {
	root, err := os.OpenRoot(c.Module)
	if err != nil {
		return false
	}

	data, readErr := root.ReadFile("go.mod")
	_ = root.Close()
	if readErr != nil {
		return false
	}

	suffix := "/" + name
	inBlock := false

	for line := range strings.Lines(string(data)) {
		text, _, _ := strings.Cut(line, "//")
		fields := strings.Fields(text)
		if len(fields) == 0 {
			continue
		}

		switch {
		case fields[0] == "tool" && len(fields) >= 2 && fields[1] == "(":
			inBlock = true
		case inBlock && fields[0] == ")":
			inBlock = false
		case fields[0] == "tool" && len(fields) >= 2 && strings.HasSuffix(fields[1], suffix):
			return true
		case inBlock && strings.HasSuffix(fields[0], suffix):
			return true
		}
	}

	return false
}

// secrets scans what is about to be committed in the fast run, and every
// commit HEAD holds in the full one.
func (c *checker) secrets(ctx context.Context) error {
	// A gitleaks:allow comment is not read: a false positive goes to .gitleaksignore.
	args := []string{"git", "--no-banner", "--no-color", "--redact", "--verbose", "--ignore-gitleaks-allow"}
	if c.fast {
		args = append(args, "--pre-commit", "--staged")
	} else {
		// By name, HEAD could also be a file or another ref, and git would
		// then read neither.
		head, err := step.Output(ctx, c.Dir, "git", "rev-parse", "--verify", "--end-of-options", "HEAD^{commit}")
		if err != nil {
			return fmt.Errorf("find the commit HEAD names: %w", err)
		}

		// gitleaks v8.30.1 reads every ref by default (--all,
		// sources/git.go:93), so the answer would depend on which branches
		// the clone has: each branch's own run reads its commits. A merge
		// shows what it adds to merging its parents, a conflict's resolution
		// included, which git log leaves out by default.
		args = append(args, "--log-opts=--full-history --diff-merges=remerge --diff-filter=tuxdb "+strings.TrimSpace(head)+" --")
	}

	// A .gitattributes line can mark a file binary or turn its diff off, and
	// git then shows gitleaks none of its lines: attributes come from the
	// empty tree, and git tells binary files by their bytes.
	empty, err := step.Output(ctx, c.Dir, "git", "hash-object", "-t", "tree", os.DevNull)
	if err != nil {
		return fmt.Errorf("name the empty tree: %w", err)
	}

	found, said, err := step.Execute(ctx, c.Dir, "", []string{"GIT_ATTR_SOURCE=" + strings.TrimSpace(empty)}, "gitleaks", args...)
	if err != nil {
		return step.Failure(found, said, err)
	}

	// gitleaks logs an error from git, stops reading and still exits 0
	// (sources/git.go:262, cmd/git.go:93): a scan that logged one has not
	// read the history.
	for line := range strings.Lines(said) {
		if strings.Contains(line, " ERR ") {
			return errors.New("gitleaks stopped before the end: " + strings.TrimSpace(line))
		}
	}

	return nil
}

// spelling hands typos the prose files: by itself it walks the folder and
// leaves out every file and folder whose name begins with a dot. Code is left
// out: what typos reports there is mostly encoded data and fixtures that
// misspell on purpose, and fixing those breaks them, while a typo in a name or
// a comment is no bug. With --force-exclude the project's typos.toml still
// takes files out.
//
// For each file, typos v1.53.0 reads the settings of the nearest folder above
// it with a typos.toml, _typos.toml or .typos.toml, or a Cargo.toml or
// pyproject.toml that has a typos section, even above the repository
// (crates/typos-cli/src/config.rs, policy.rs): settings in a folder below
// replace the repository's for its files. With --isolated it reads none of
// them, and the step names the file at the top.
func (c *checker) spelling(ctx context.Context) error {
	files := c.Matched(prose)
	if len(files) == 0 {
		return step.Inapplicable("the repository has no Markdown or text file")
	}

	args := []string{"--format", "brief", "--force-exclude", "--isolated", "--file-list", "-"}
	if config := c.TopFile("typos.toml", "_typos.toml", ".typos.toml", "Cargo.toml", "pyproject.toml"); config != "" {
		args = append(args, "--config", config)
	}

	_, err := step.OutputFrom(ctx, c.Dir, strings.Join(files, "\n"), "typos", args...)

	return err
}

// prose matches the files people read as text: Markdown, plain text and the
// other documentation formats.
func prose(file string) bool {
	switch path.Ext(file) {
	case ".md", ".mdx", ".markdown", ".txt", ".rst", ".adoc":
		return true
	}

	return false
}

// shellExtensions make a file a shell script: shfmt's (mvdan.cc/sh/v3 v3.15.0,
// fileutil/file.go:20) and shellcheck's (v0.12.0, src/ShellCheck/Data.hs:187-191),
// which reads direnv's .envrc, a name that is all extension, as bash.
var shellExtensions = []string{".sh", ".bash", ".dash", ".ksh", ".mksh", ".bats", ".zsh", ".envrc"}

// shebang matches a first line that names a shell, at any path or through env:
// the shells shfmt knows (fileutil/file.go:17-19) and the ones shellcheck knows
// (src/ShellCheck/Data.hs:163-178).
var shebang = regexp.MustCompile(`^#![ \t]*(?:\S*/)?(?:env(?:[ \t]+(?:-\S*|[A-Za-z_]\w*=\S*))*[ \t]+(?:\S*/)?)?` +
	`(sh|bash|dash|ash|ksh|ksh88|ksh93|oksh|mksh|bats|zsh)(?:\s|$)`)

// shebangBytes is as much of a file as Linux reads for its #! line, and as much
// as shfmt reads (cmd/shfmt/main.go:538-539).
const shebangBytes = 256

// scripts finds the shell scripts among git's files, once for the run, and the
// shell of each: the one the first line names, or else the extension's. A file
// with a shell extension is a script, and so is one with no other extension
// whose first line names a shell; a name that begins with a dot counts like any
// other. shfmt -f is not asked: it leaves out every name that begins with a dot,
// a first line that names a shell outside /bin and /usr/bin, and ksh
// (fileutil/file.go:17-20 and 77).
func (c *checker) scripts() (map[string]string, error) {
	if c.shells != nil {
		return c.shells, nil
	}

	root, err := os.OpenRoot(c.Dir)
	if err != nil {
		return nil, fmt.Errorf("open the repository: %w", err)
	}

	shells := map[string]string{}

	for _, file := range c.Files {
		base := path.Base(file)
		ext := path.Ext(base)
		known := slices.Contains(shellExtensions, ext)

		// As for shfmt, another extension makes a file no script, whatever
		// its first line says.
		if !known && strings.Contains(strings.TrimPrefix(base, "."), ".") {
			continue
		}

		head, err := start(root, file)
		if err != nil {
			return nil, errors.Join(err, root.Close())
		}

		switch named := shebang.FindSubmatch(head); {
		case named != nil:
			shells[file] = string(named[1])
		case known:
			shells[file] = strings.TrimPrefix(ext, ".")
		}
	}

	c.shells = shells

	return shells, root.Close()
}

// start reads the first bytes of a file, where its #! line is.
func start(root *os.Root, file string) ([]byte, error) {
	f, err := root.Open(file)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", file, err)
	}

	head := make([]byte, shebangBytes)

	n, err := io.ReadFull(f, head)
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		err = nil
	}

	if err != nil {
		err = fmt.Errorf("read %s: %w", file, err)
	}

	return head[:n], errors.Join(err, f.Close())
}

// shell runs shellcheck over the scripts and over the run steps of composite
// actions. --norc keeps out .shellcheckrc and the shellcheck.* keys of
// .editorconfig, in the repository, in the folders above it and in the user's
// folders (shellcheck.hs:113-114, 425-430 and 555-558;
// src/ShellCheck/Parser.hs:3361-3364): disable=all in any of them passes every
// script. A finding is accepted where it is, in a script or a run step, with
// a # shellcheck disable= comment that names the codes and the reason.
func (c *checker) shell(ctx context.Context) error {
	shells, err := c.scripts()
	if err != nil {
		return err
	}

	steps, err := c.actionSteps()
	if err != nil {
		return err
	}

	if len(steps) > 0 {
		if err = step.Installed("shellcheck"); err != nil {
			return err
		}
	}

	// shellcheck stops at a zsh script with SC1071
	// (src/ShellCheck/Parser.hs:3472 and 3505): shfmt alone reads those.
	checked := func(file string) bool {
		shell, is := shells[file]

		return is && shell != "zsh"
	}

	err = c.OverJudged(ctx, "shell script shellcheck reads", checked, shellcheckIgnore, "shellcheck", "--norc", "--color=never")
	if len(steps) == 0 {
		return err
	}

	var (
		problems []error
		nothing  step.Inapplicable
	)

	if !errors.As(err, &nothing) {
		problems = append(problems, err)
	}

	// A run step's disable directive turns checks off as a script's does.
	problems = append(problems, c.JudgeLines(c.Matched(actions.Action), shellcheckIgnore))

	for _, s := range steps {
		problems = append(problems, s.check(ctx, c.Dir))
	}

	return errors.Join(problems...)
}

func (c *checker) shellFormat(ctx context.Context) error {
	return c.format(ctx, "-d")
}

func (c *checker) shellFix(ctx context.Context) error {
	return c.format(ctx, "-w")
}

// format runs shfmt over the scripts. Named on the command line, each is read
// whatever its name, and in the language its extension or first line names,
// else as bash (cmd/shfmt/main.go:310-345 and 393-425).
func (c *checker) format(ctx context.Context, flag string) error {
	shells, err := c.scripts()
	if err != nil {
		return err
	}

	script := func(file string) bool {
		_, is := shells[file]

		return is
	}

	return c.Over(ctx, "shell script", script, "shfmt", flag)
}

// An actionStep is the script of a run step of a composite action.
type actionStep struct {
	file, shell, script string
	// line is where the script begins in the file. The lines of a literal
	// block (run: |) are the file's; any other script is reported at its
	// first line.
	line    int
	literal bool
}

// actionSteps reads the run steps of the composite actions that shellcheck
// reads. Nothing else checks them: actionlint reads workflows alone and
// refuses an action.yml, zizmor runs no shellcheck, and shfmt finds no script
// in YAML.
func (c *checker) actionSteps() ([]actionStep, error) {
	files := c.Matched(actions.Action)
	if len(files) == 0 {
		return nil, nil
	}

	root, err := os.OpenRoot(c.Dir)
	if err != nil {
		return nil, fmt.Errorf("open the repository: %w", err)
	}

	var steps []actionStep

	for _, file := range files {
		found, err := readActionSteps(root, file)
		if err != nil {
			return nil, errors.Join(err, root.Close())
		}

		steps = append(steps, found...)
	}

	return steps, root.Close()
}

func readActionSteps(root *os.Root, file string) ([]actionStep, error) {
	data, err := root.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", file, err)
	}

	// Of the kinds of action, only a composite one has steps.
	var meta struct {
		Runs struct {
			Steps []struct {
				Run   yaml.Node `yaml:"run"`
				Shell string    `yaml:"shell"`
			} `yaml:"steps"`
		} `yaml:"runs"`
	}

	if err = yaml.Unmarshal(data, &meta); err != nil {
		return nil, fmt.Errorf("read %s: %w", file, err)
	}

	var steps []actionStep

	for i := range meta.Runs.Steps {
		run := &meta.Runs.Steps[i].Run
		if run.Kind == yaml.AliasNode {
			run = run.Alias
		}

		shell := actionShell(meta.Runs.Steps[i].Shell)
		if run.IsZero() || shell == "" {
			continue
		}

		var script string
		if err = run.Decode(&script); err != nil {
			return nil, fmt.Errorf("read the run script at %s:%d: %w", file, run.Line, err)
		}

		steps = append(steps, actionStep{file: file, shell: shell, script: script, line: run.Line, literal: run.Style&yaml.LiteralStyle != 0})
	}

	return steps, nil
}

// actionShell returns the shell shellcheck reads a step's script in, or "" for
// a shell it cannot read, as actionlint v1.7.12 picks it for the step of a
// workflow (rule_shellcheck.go:106-122 and 164-173). GitHub asks every run step
// of a composite action to name its shell; one that names none is read as
// bash, the shell of a step that names none in a workflow.
func actionShell(shell string) string {
	switch {
	case shell == "", shell == "bash", strings.HasPrefix(shell, "bash "):
		return "bash"
	case shell == "sh", strings.HasPrefix(shell, "sh "):
		return "sh"
	default:
		return ""
	}
}

// expression matches a GitHub Actions expression.
var expression = regexp.MustCompile(`(?s)\$\{\{.*?\}\}`)

// check runs shellcheck on the script on its input, the way actionlint v1.7.12
// runs it on the script of a workflow's step (rule_shellcheck.go:124-202): an
// expression becomes as many underscores, a first line sets the options GitHub
// runs the shell with, and the checks those make wrong are left out: SC2194,
// SC2050, SC2157 and SC2043 for the underscores, SC2153 and SC2154 for the
// variables of env:, and SC1091 for a file the runner has. An expression that
// spans lines moves the lines after it up, as in actionlint.
func (s actionStep) check(ctx context.Context, dir string) error {
	options := "set -e"
	if s.shell == "bash" {
		options = "set -eo pipefail"
	}

	script := options + "\n" + expression.ReplaceAllStringFunc(s.script, func(e string) string {
		return strings.Repeat("_", len(e))
	}) + "\n"

	out, said, err := step.Execute(ctx, dir, script, nil, "shellcheck", "--norc", "--format=json", "--external-sources",
		"--shell="+s.shell, "--exclude=SC1091,SC2194,SC2050,SC2153,SC2154,SC2157,SC2043", "-")

	// shellcheck exits with 1 when it finds something (shellcheck.1.md, RETURN VALUES).
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		if said = strings.TrimSpace(said); said != "" {
			err = fmt.Errorf("%w\n%s", err, said)
		}

		return err
	}

	var found []struct {
		Line    int    `json:"line"`
		Level   string `json:"level"`
		Code    int    `json:"code"`
		Message string `json:"message"`
	}

	if jsonErr := json.Unmarshal([]byte(out), &found); jsonErr != nil {
		return fmt.Errorf("read what shellcheck found in the script at %s:%d: %w", s.file, s.line, jsonErr)
	}

	if len(found) == 0 {
		return err
	}

	problems := make([]string, 0, len(found))

	for _, f := range found {
		line := s.line
		if s.literal {
			// What shellcheck read begins with the options.
			line += f.Line - 1
		}

		problems = append(problems, fmt.Sprintf("%s:%d: SC%d (%s): %s", s.file, line, f.Code, f.Level, f.Message))
	}

	return errors.New(strings.Join(problems, "\n"))
}

// makefile matches the names checkmake's documentation lints (README.md,
// v0.3.2): the three GNU make reads by itself, and included .mk and .make files.
func makefile(file string) bool {
	name := path.Base(file)

	return name == "Makefile" || name == "makefile" || name == "GNUmakefile" || path.Ext(name) == ".mk" || path.Ext(name) == ".make"
}

// makefiles runs checkmake with checkmake.ini at the top of the repository
// alone: without one it reads $HOME/checkmake.ini (cmd/checkmake/main.go,
// v0.3.2), so the step gives it checkmakeDefaults instead.
func (c *checker) makefiles(ctx context.Context) error {
	if config := c.TopFile("checkmake.ini"); config != "" {
		return c.Over(ctx, "Makefile", makefile, "checkmake", "--config", config)
	}

	return c.OverFrom(ctx, "Makefile", makefile, checkmakeDefaults, "checkmake", "--config", step.NoSettings)
}

// checkmakeDefaults turns off the two rules whose fix makes a Makefile worse:
// minphony asks for all, clean and test targets a project may not have, and
// maxbodylength cuts a recipe up at five lines. checkmake v0.3.2 skips a rule
// whose settings say disabled = true (validator/validator.go:29).
const checkmakeDefaults = "[minphony]\ndisabled = true\n\n[maxbodylength]\ndisabled = true\n"

func markdownFile(file string) bool {
	return path.Ext(file) == ".md"
}

// links runs lychee with lychee.toml at the top of the repository alone:
// without --config it reads the first of lychee.toml, Cargo.toml,
// pyproject.toml and package.json that holds its settings
// (lychee-bin/src/main.rs, config/loaders/mod.rs, v0.24.2). lychee reads a
// path with a glob character as a pattern, and one that matches nothing is
// only a warning (lychee-lib/src/types/input/source.rs), so each path is
// escaped.
func (c *checker) links(ctx context.Context) error {
	files := c.Matched(markdownFile)
	if len(files) == 0 {
		return step.Inapplicable("the repository has no Markdown file")
	}

	args := []string{"--config", cmp.Or(c.TopFile("lychee.toml"), step.NoSettings), "--offline", "--no-progress", "--mode", "plain", "--include-fragments"}
	for _, file := range files {
		args = append(args, "./"+step.GlobEscaper.Replace(file))
	}

	return step.Tool(ctx, c.Dir, "lychee", args...)
}

func (c *checker) hasRumdlConfig() bool {
	return slices.ContainsFunc(c.Files, func(file string) bool {
		base := path.Base(file)

		return base == ".rumdl.toml" || base == "rumdl.toml"
	})
}

func (c *checker) markdown(ctx context.Context) error {
	if !c.hasRumdlConfig() {
		return step.Inapplicable("the repository has no .rumdl.toml")
	}

	// rumdl drops a rule it does not know, such as an unknown name under
	// enable, with a warning and passes (src/cli_types.rs, v0.4.1).
	return c.OverJudged(ctx, "Markdown file", markdownFile, markdownIgnore, "rumdl", "check", "--no-cache", "--deny-config-warnings")
}

func (c *checker) markdownFix(ctx context.Context) error {
	if !c.hasRumdlConfig() {
		return step.Inapplicable("the repository has no .rumdl.toml")
	}

	return c.Over(ctx, "Markdown file", markdownFile, "rumdl", "fmt", "--no-cache")
}

// sqlcConfig matches the files sqlc reads its settings from
// (internal/cmd/generate.go, v1.31.1).
func sqlcConfig(file string) bool {
	base := path.Base(file)

	return base == "sqlc.yaml" || base == "sqlc.yml" || base == "sqlc.json"
}

func (c *checker) sqlQueries(ctx context.Context) error {
	configs := c.Matched(sqlcConfig)
	if len(configs) == 0 {
		return step.Inapplicable("the repository has no sqlc.yaml, sqlc.yml or sqlc.json")
	}

	var problems []error

	for _, file := range configs {
		dir := filepath.Join(c.Dir, filepath.FromSlash(path.Dir(file)))
		if err := step.Tool(ctx, dir, "sqlc", "vet", "--no-remote", "-f", "./"+path.Base(file)); err != nil {
			problems = append(problems, err)
		}
	}

	return errors.Join(problems...)
}

func protoFile(file string) bool {
	return path.Ext(file) == ".proto"
}

func bufConfig(file string) bool {
	return path.Base(file) == "buf.yaml"
}

func (c *checker) protos(ctx context.Context) error {
	configs := c.Matched(bufConfig)
	if len(configs) == 0 {
		return step.Inapplicable("the repository has no buf.yaml")
	}

	problems := []error{c.JudgeLines(c.Matched(protoFile), bufIgnore)}

	// buf reads only the files of a module of its buf.yaml.
	listed := map[string]bool{}

	for _, file := range configs {
		dir := filepath.Join(c.Dir, filepath.FromSlash(path.Dir(file)))
		problems = append(problems,
			step.Tool(ctx, dir, "buf", "lint"),
			step.Tool(ctx, dir, "buf", "format", "-d", "--exit-code"),
		)

		files, err := step.Output(ctx, dir, "buf", "ls-files")
		problems = append(problems, err)

		for line := range strings.Lines(files) {
			listed[path.Join(path.Dir(file), filepath.ToSlash(strings.TrimSpace(line)))] = true
		}
	}

	for _, file := range c.Matched(protoFile) {
		if !listed[file] {
			problems = append(problems, fmt.Errorf("%s: is in no module of a buf.yaml, so buf neither lints nor formats it: add its folder to a module", file))
		}
	}

	return errors.Join(problems...)
}

func (c *checker) protosFix(ctx context.Context) error {
	configs := c.Matched(bufConfig)
	if len(configs) == 0 {
		return step.Inapplicable("the repository has no buf.yaml")
	}

	var problems []error

	for _, file := range configs {
		dir := filepath.Join(c.Dir, filepath.FromSlash(path.Dir(file)))
		problems = append(problems, step.Tool(ctx, dir, "buf", "format", "-w"))
	}

	return errors.Join(problems...)
}

func (c *checker) tidy(ctx context.Context) error {
	return step.Tool(ctx, c.Module, "go", "mod", "tidy", "-diff")
}

// The go command takes a space or a tab after the directive.
var generateLine = regexp.MustCompile(`(?m)^//go:generate[ \t]`)

// generated runs go generate and fails when that changes a file: what is
// committed is then not what the generators write.
func (c *checker) generated(ctx context.Context) error {
	before, err := c.snapshot(ctx)
	if err != nil {
		return err
	}

	generates := false
	for name, file := range before {
		generates = generates || path.Ext(name) == ".go" && file.generates
	}

	if !generates {
		return step.Inapplicable("no file has a //go:generate line")
	}

	if err = step.Tool(ctx, c.Module, "go", "generate", "./..."); err != nil {
		return err
	}

	after, err := c.snapshot(ctx)
	if err != nil {
		return err
	}

	var changed []string

	for name, file := range after {
		if old, was := before[name]; !was || old.sum != file.sum {
			changed = append(changed, name)
		}
	}

	for name := range before {
		if _, still := after[name]; !still {
			changed = append(changed, name)
		}
	}

	if len(changed) == 0 {
		return nil
	}

	slices.Sort(changed)

	return fmt.Errorf("go generate changed these files, so what is committed is stale: review and commit them.\n%s", strings.Join(changed, "\n"))
}

// content is what the generate step remembers of a file.
type content struct {
	sum       [sha256.Size]byte
	generates bool
}

// snapshot reads the project's files, by their paths relative to the module.
func (c *checker) snapshot(ctx context.Context) (map[string]content, error) {
	if err := c.list(ctx); err != nil {
		return nil, err
	}

	within, err := filepath.Rel(c.Dir, c.Module)
	if err != nil {
		return nil, fmt.Errorf("find the project in the repository: %w", err)
	}

	root, err := os.OpenRoot(c.Module)
	if err != nil {
		return nil, fmt.Errorf("open the project folder: %w", err)
	}

	files := map[string]content{}
	prefix := filepath.ToSlash(within) + "/"

	for _, file := range c.Files {
		name, inside := strings.CutPrefix(file, prefix)
		if within == "." {
			name, inside = file, true
		}

		if !inside {
			continue
		}

		data, err := fs.ReadFile(root.FS(), name)
		if err != nil {
			return nil, errors.Join(fmt.Errorf("read %s: %w", name, err), root.Close())
		}

		files[name] = content{sum: sha256.Sum256(data), generates: generateLine.Match(data)}
	}

	return files, root.Close()
}

// osvLockfiles are the lockfiles and manifests osv-scanner v2.7.1 reads by
// name (docs/supported_languages_and_lockfiles.md:48-62), less go.mod:
// govulncheck owns Go, and reports only what the code can reach.
func osvLockfiles() []string {
	return []string{
		"conan.lock", "pubspec.lock", "mix.lock", "cabal.project.freeze", "stack.yaml.lock",
		"buildscript-gradle.lockfile", "gradle.lockfile", "pom.xml",
		"bun.lock", "package-lock.json", "pnpm-lock.yaml", "yarn.lock",
		"packages.config", "packages.lock.json", "composer.lock",
		"Pipfile.lock", "poetry.lock", "requirements.txt", "pdm.lock", "pylock.toml", "uv.lock",
		"renv.lock", "Gemfile.lock", "gems.locked", "Cargo.lock",
	}
}

// lockfiles scans the repository's lockfiles for dependencies with known
// vulnerabilities. A lockfile in a testdata folder is test data.
func (c *checker) lockfiles(ctx context.Context) error {
	files := c.Matched(func(file string) bool {
		return slices.Contains(osvLockfiles(), path.Base(file)) && !slices.Contains(strings.Split(file, "/"), "testdata")
	})
	if len(files) == 0 {
		return step.Inapplicable("the repository has no lockfile osv-scanner reads, other than go.mod")
	}

	// Empty settings override every osv-scanner.toml, whose ignores would lift
	// findings outside agentic-kit.yaml (pkg/osvscanner/osvscanner.go:179 at v2.7.1).
	args := []string{"scan", "source", "--format=table", "--config", step.NoSettings}
	for _, file := range files {
		args = append(args, "--lockfile=./"+file)
	}

	return step.Tool(ctx, c.Dir, "osv-scanner", args...)
}

func (c *checker) dependencies(ctx context.Context) error {
	tags, err := c.buildTags()
	if err != nil {
		return err
	}

	// govulncheck v1.10.0 loads the packages with the tags of its -tags
	// (internal/scan/flags.go:44, internal/vulncheck/packages.go:201).
	return step.Tool(ctx, c.Module, "go", "run", govulncheck, "-tags="+tags, "./...")
}
