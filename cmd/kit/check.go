package main

import (
	"bytes"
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
	"time"

	actions "github.com/WolfieLeader/agentic-kit/kits/github-actions"
	kit "github.com/WolfieLeader/agentic-kit/kits/go"
	"go.yaml.in/yaml/v4"
)

// govulncheck is the release of the dependency scan the check runs. It has no
// binary release: the go command builds it, and checks it against go.sum's
// public record.
const govulncheck = "golang.org/x/vuln/cmd/govulncheck@v1.10.0"

// A step is one check or fix step of `kit`.
type step struct {
	name string
	// fast steps read files and nothing else: no network, and none of the
	// project's code runs. The fast run, which the pre-commit hook makes, is
	// these.
	fast bool
	run  func(*checker, context.Context) error
}

func steps() []step {
	return []step{
		{"kit sync", true, (*checker).synced},
		{"modules", true, (*checker).modules},
		{"golangci-lint", true, goOnly((*checker).lint)},
		{"kit-vet", true, goOnly((*checker).vet)},
		{"typescript toolchain", true, tsOnly((*checker).tsToolchain)},
		{"oxfmt", true, tsOnly((*checker).oxfmt)},
		{"oxlint", true, tsOnly((*checker).oxlint)},
		{"type check", true, tsOnly((*checker).typeCheck)},
		{"html-css toolchain", true, htmlOnly((*checker).htmlToolchain)},
		{"html-css format", true, htmlOnly((*checker).htmlFormat)},
		{"stylelint", true, htmlOnly((*checker).stylelint)},
		{"html-validate", true, htmlOnly((*checker).htmlValidate)},
		{"gitleaks", true, (*checker).secrets},
		{"typos", true, (*checker).spelling},
		{"lychee", true, (*checker).links},
		{"rumdl", true, (*checker).markdown},
		{"skills", true, (*checker).skills},
		{"eval results", true, (*checker).evalResults},
		{"hidden text", true, (*checker).hiddenText},
		{"actionlint", true, (*checker).workflows},
		{"zizmor", true, (*checker).workflowAudit},
		{"github actions", true, (*checker).workflowChecks},
		{"shellcheck", true, (*checker).shell},
		{"shfmt", true, (*checker).shellFormat},
		{"hadolint", true, (*checker).dockerfiles},
		{"checkmake", true, (*checker).makefiles},
		{"squawk", true, (*checker).migrations},
		{"migration history", true, (*checker).migrationHistory},
		{"sqlc", true, (*checker).sqlQueries},
		{"buf", true, (*checker).protos},
		{"kubernetes", true, (*checker).manifests},
		{"terraform checks", true, terraformOnly((*checker).terraformChecks)},
		{"terraform fmt", true, terraformOnly((*checker).terraformFormat)},
		{"tflint", true, terraformOnly((*checker).tflint)},
		{"terraform validate", false, terraformOnly((*checker).terraformValidate)},
		{"go mod tidy", false, goOnly((*checker).tidy)},
		{"go generate", false, goOnly((*checker).generated)},
		{"go test", false, goOnly((*checker).tests)},
		{"vitest", false, tsOnly((*checker).vitest)},
	}
}

// auditSteps are the checks that ask the network: databases of known
// vulnerabilities change every day, so their answer does too. kit check stays
// offline and gives the same answer every run; kit audit runs these.
func auditSteps() []step {
	return []step{
		{"govulncheck", false, goOnly((*checker).dependencies)},
		{"osv-scanner", false, (*checker).lockfiles},
		{"zizmor online", false, (*checker).workflowAuditOnline},
		{"terraform init", false, terraformOnly((*checker).terraformInit)},
	}
}

func fixSteps() []step {
	return []step{
		{"kit sync", true, (*checker).syncConfig},
		{"golangci-lint", true, goOnly((*checker).lintFix)},
		{"oxlint", true, tsOnly((*checker).oxlintFix)},
		{"oxfmt", true, tsOnly((*checker).oxfmtFix)},
		{"html-css format", true, htmlOnly((*checker).htmlFormatFix)},
		{"shfmt", true, (*checker).shellFix},
		{"buf", true, (*checker).protosFix},
		{"rumdl", true, (*checker).markdownFix},
	}
}

// inapplicable is what a step returns when the project has nothing for it to check.
type inapplicable string

func (s inapplicable) Error() string { return string(s) }

// goOnly runs a step of the Go kit in a folder with a go.mod, and skips it
// in any other.
func goOnly(run func(*checker, context.Context) error) func(*checker, context.Context) error {
	return func(c *checker, ctx context.Context) error {
		if !c.goModule {
			return inapplicable("no go.mod here")
		}

		return run(c, ctx)
	}
}

// checker is one run of the checks over a project.
type checker struct {
	// module is the project's folder: the one with go.mod.
	module string
	// repo is the top of the git repository the project is in. The checks
	// that are not about Go read all of it.
	repo string
	// files are the files of the repository that git does not ignore, with
	// forward slashes, relative to repo. symlinks are its symbolic links, which
	// files leaves out, folders its submodules and repositories of their own,
	// which git lists as one entry, linked the names files, links and folders
	// take in the folders links point to, and loops the links among those that
	// point at a folder that holds them, which are not followed.
	files    []string
	symlinks []string
	folders  []string
	linked   []string
	loops    []string
	// tooManyNames says that links give the files agents read more names
	// than the skills and hidden text steps read.
	tooManyNames error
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
		chosen = slices.DeleteFunc(chosen, func(s step) bool { return !s.fast })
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
func (c *checker) run(ctx context.Context, chosen []step, out io.Writer) error {
	var failed []string

	for _, s := range chosen {
		err := s.run(c, ctx)

		var nothing inapplicable

		switch {
		case errors.As(err, &nothing):
			if !c.quiet {
				err = say(out, "skip  %s: %s\n", s.name, nothing)
			} else {
				err = nil
			}
		case err != nil:
			failed = append(failed, s.name)
			err = say(out, "FAIL  %s\n%s\n", s.name, indent(err.Error()))
		case !c.quiet:
			err = say(out, "ok    %s\n", s.name)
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

	repo, err := output(ctx, module, "git", "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("the project is not in a git repository, and the checks read what git tracks: %w", err)
	}

	c := &checker{module: module, repo: strings.TrimSpace(repo), fast: fast, quiet: quiet}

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

		flags, err = output(ctx, module, "go", "env", "GOFLAGS")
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

// list reads the files git tracks or would add, and the names they take
// through linked folders. A file that is tracked and deleted from the folder is
// left out.
func (c *checker) list(ctx context.Context) error {
	tracked, err := output(ctx, c.repo, "git", "ls-files", "-z", "--stage")
	if err != nil {
		return fmt.Errorf("list the repository's files: %w", err)
	}

	untracked, err := output(ctx, c.repo, "git", "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return fmt.Errorf("list the repository's files: %w", err)
	}

	root, err := os.OpenRoot(c.repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	c.files, c.symlinks, c.folders = c.files[:0], c.symlinks[:0], c.folders[:0]

	// A submodule is an entry of mode 160000, whether its folder is checked
	// out, empty or missing.
	for entry := range strings.SplitSeq(strings.TrimRight(tracked, "\x00"), "\x00") {
		if mode, name, ok := strings.Cut(entry, "\t"); ok && strings.HasPrefix(mode, "160000 ") {
			c.folders = append(c.folders, name)
		} else if ok {
			c.sort(root, name)
		}
	}

	// git lists a repository of its own inside the folder as one entry that
	// ends in a slash.
	for name := range strings.SplitSeq(strings.TrimRight(untracked, "\x00"), "\x00") {
		if folder, ok := strings.CutSuffix(name, "/"); !ok {
			c.sort(root, name)
		} else if !c.worktree(ctx, root, folder) {
			c.folders = append(c.folders, folder)
		}
	}

	for _, list := range []*[]string{&c.files, &c.symlinks, &c.folders} {
		slices.Sort(*list)
		*list = slices.Compact(*list)
	}

	c.linked, c.loops, c.tooManyNames = c.throughLinks(root)

	return root.Close()
}

// sort adds a name git lists to the files or the links.
func (c *checker) sort(root *os.Root, name string) {
	info, err := root.Lstat(name)

	switch {
	case err != nil:
	case info.Mode().IsRegular():
		c.files = append(c.files, name)
	case info.Mode()&fs.ModeSymlink != 0:
		c.symlinks = append(c.symlinks, name)
	}
}

// worktree says whether a folder is a worktree of the repository itself, as
// claude --worktree makes in .claude/worktrees (code.claude.com/docs/en/worktrees):
// its .git file names a folder in the repository's .git/worktrees.
func (c *checker) worktree(ctx context.Context, root *os.Root, folder string) bool {
	data, err := root.ReadFile(path.Join(folder, ".git"))
	if err != nil {
		return false
	}

	gitdir, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir: ")
	if !ok {
		return false
	}

	if !filepath.IsAbs(gitdir) {
		gitdir = filepath.Join(c.repo, folder, gitdir)
	}

	common, err := output(ctx, c.repo, "git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return false
	}

	worktrees, err := filepath.EvalSymlinks(filepath.Join(strings.TrimSpace(common), "worktrees"))
	if err == nil {
		gitdir, err = filepath.EvalSymlinks(filepath.Dir(gitdir))
	}

	return err == nil && gitdir == worktrees
}

// maxLinkedNames is how many names linked folders may give the files agents
// read before the steps that read them fail.
const maxLinkedNames = 100_000

// throughLinks returns the names the repository's files, links and folders
// take in the folders its links point to that the skills and hidden text
// steps may read, agentsRead: .claude/skills/x/SKILL.md for tools/x/SKILL.md,
// through .claude/skills/x -> ../../../tools/x, and the links that point at a
// folder that holds them, which it does not follow. A link in a linked folder
// is followed too. A folder is expanded once for each context of the names
// it takes, which says all the checks read in a name: folders linked into
// each other give every path through them a name, and there are more of
// those than any check can read.
func (c *checker) throughLinks(root *os.Root) ([]string, []string, error) {
	var (
		names, loops []string
		queue        = slices.Clone(c.symlinks)
		expanded     = map[string]bool{}
		contexts     = linkContexts{repo: c.repo, plugin: map[string]bool{}, skill: map[string]bool{}}
	)

	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]

		folder, inside := resolve(c.repo, name)
		if !inside {
			continue
		}

		if info, err := root.Stat(folder); err != nil || !info.IsDir() {
			continue
		}

		if holder, ok := resolve(c.repo, path.Dir(name)); ok && (holder == folder || under(folder, holder)) {
			loops = append(loops, name)

			continue
		}

		key := folder + "\x00" + contexts.of(name)
		if expanded[key] {
			continue
		}

		expanded[key] = true
		more, links := c.expand(name, folder)
		names, queue = append(names, slices.DeleteFunc(more, func(name string) bool { return !agentsRead(name) })...), append(queue, links...)

		if len(names) > maxLinkedNames {
			return nil, nil, fmt.Errorf("the links in the repository give the files agents read more than %d names, as folders linked into each other do: "+
				"link fewer folders into each other", maxLinkedNames)
		}
	}

	slices.Sort(names)

	return slices.Compact(names), loops, nil
}

// expand returns the names a folder's files, submodules and links take under
// a link's name, and the names of the links among them.
func (c *checker) expand(name, folder string) ([]string, []string) {
	var names, links []string

	for _, list := range [][]string{c.files, c.folders, c.symlinks} {
		for _, entry := range list {
			if rel, in := within(folder, entry); in {
				names = append(names, name+"/"+rel)
			}
		}
	}

	for _, link := range c.symlinks {
		if rel, in := within(folder, link); in {
			links = append(links, name+"/"+rel)
		}
	}

	return names, links
}

// agentsRead says whether the skills or hidden text step may read a name: it
// is in a folder of meaningful, or is a SKILL.md or an instruction file. A
// plugin's other parts are found by where their names point, which a file
// of the repository's own name points at too.
func agentsRead(name string) bool {
	return inFolder(name, meaningful...) ||
		slices.ContainsFunc(append([]string{"SKILL.md"}, agentFileNames...), func(file string) bool { return strings.EqualFold(path.Base(name), file) })
}

// under says whether a repository name is inside a folder of it.
func under(folder, name string) bool {
	_, in := within(folder, name)

	return in
}

// meaningful are the folder names the checks give a meaning to in a name.
var meaningful = []string{".claude", ".agents", ".cursor", ".github", ".claude-plugin", "skills", "commands", "agents"}

// linkContexts sums up names for throughLinks, and remembers which folders
// are plugins and skills.
type linkContexts struct {
	repo          string
	plugin, skill map[string]bool
}

// of returns the context of a name: its last three folders in lower case,
// each without a meaning to the checks as *, marked + when it is a plugin and
// ! when it holds a SKILL.md, and the set of what its folders say, in any
// order: each name of meaningful among them, a plugin, a skill, and the
// skills, commands, agents or .claude-plugin folder right in a .claude
// folder or a plugin. The names below two names of the same context are
// skills, commands, subagents, plugin parts and files agents read alike, and
// there are few contexts however folders link into each other.
func (l linkContexts) of(name string) string {
	parts := strings.Split(name, "/")
	marked := make([]string, len(parts))

	var flags []string

	for i, part := range parts {
		prefix := strings.Join(parts[:i+1], "/")
		if marked[i] = strings.ToLower(part); !slices.Contains(meaningful, marked[i]) {
			marked[i] = "*"
		}

		base := marked[i]
		if base != "*" {
			flags = append(flags, base)
		}

		if i > 0 && base != "*" && (strings.TrimRight(marked[i-1], "+!") == ".claude" || strings.Contains(marked[i-1], "+")) {
			flags = append(flags, marked[i-1]+"/"+base)
		}

		if l.holds(l.plugin, prefix, ".claude-plugin") {
			marked[i] += "+"
			flags = append(flags, "+")
		}

		if l.holds(l.skill, prefix, "SKILL.md") {
			marked[i] += "!"
			flags = append(flags, "!")
		}
	}

	slices.Sort(flags)

	return strings.Join(slices.Compact(flags), " ") + " | " + strings.Join(marked[max(0, len(marked)-3):], "/")
}

// holds says, once for each folder, whether it holds an entry of the name.
func (l linkContexts) holds(known map[string]bool, dir, name string) bool {
	held, ok := known[dir]
	if !ok {
		held = hasEntry(l.repo, dir, name)
		known[dir] = held
	}

	return held
}

// within returns the path of a repository name inside a folder of it, and
// whether the name is inside.
func within(folder, name string) (string, bool) {
	if folder == "." {
		return name, true
	}

	return strings.CutPrefix(name, folder+"/")
}

// names are every name a file of the repository is read by: its files, its
// links, the folders git lists as one entry, and the names in linked folders.
func (c *checker) names() []string {
	return slices.Concat(c.files, c.symlinks, c.folders, c.linked)
}

// leftRunning is how long a command's output stays open after the command
// itself has ended, for a process it started and left behind.
const leftRunning = 5 * time.Second

// output runs a command in dir and returns what it wrote to standard output.
// When the command fails, the error holds everything it printed.
func output(ctx context.Context, dir, name string, args ...string) (string, error) {
	return outputFrom(ctx, dir, "", name, args...)
}

// outputFrom is output for a command that reads its input.
func outputFrom(ctx context.Context, dir, input, name string, args ...string) (string, error) {
	stdout, stderr, err := execute(ctx, dir, input, nil, name, args...)
	if err != nil {
		return "", failure(stdout, stderr, err)
	}

	return stdout, nil
}

// installed fails when the command is not on PATH.
func installed(name string) error {
	if _, err := exec.LookPath(name); err != nil {
		return fmt.Errorf("%s is not installed: tools/README.md in the kit's repository lists the tools and how to install them", name)
	}

	return nil
}

// overrides reports whether a variable of the environment changes what a
// tool checks. The kit sets what it needs itself, and none of these reaches
// a tool. Every variable of a tool's prefix goes, those a later release adds
// too:
//   - GOFLAGS: the go command takes flags from it (cmd/go/internal/base/goflags.go:41),
//     and so do golangci-lint and kit-vet, which load packages with it.
//     -run=^$ runs no test.
//   - GOLANGCI_DIFF_PROCESSOR_PATCH: golangci-lint v2.16.0 reports only the
//     findings in the lines this patch changes (pkg/result/processors/diff.go:43).
//     GOLANGCI_LINT_CACHEPROG names a program that answers for the cache, so
//     it could answer with no findings. GOLANGCI_LINT_CACHE, only where the
//     cache is, stays (internal/go/cache/default_gcil.go).
//   - HADOLINT_NOFAIL, HADOLINT_IGNORE and the others turn hadolint v2.16.1's
//     rules and its exit code off (src/Hadolint/Config/Environment.hs:21).
//   - ZIZMOR_CONFIG: zizmor v1.33.1 reads this file in place of the
//     repository's zizmor.yml (crates/zizmor/src/cli.rs:252).
//   - SHELLCHECK_OPTS: shellcheck v0.12.0 takes options from it, -e among
//     them (shellcheck.hs:202), and actionlint runs shellcheck too.
//   - TF_CLI_ARGS and TF_CLI_ARGS_<command> add flags to every Terraform and
//     OpenTofu command, TF_DATA_DIR and TF_CLI_CONFIG_FILE move what they
//     read, TERRAFORM_CONFIG is the old name of the latter, and
//     TFLINT_CONFIG_FILE and TFLINT_PLUGIN_DIR do the same for TFLint
//     v0.66.0 (docs/user-guide/environment_variables.md).
func overrides(variable string) bool {
	name, _, _ := strings.Cut(variable, "=")

	return name == "GOFLAGS" || name == "SHELLCHECK_OPTS" ||
		strings.HasPrefix(name, "GOLANGCI_") && name != "GOLANGCI_LINT_CACHE" ||
		strings.HasPrefix(name, "HADOLINT_") || strings.HasPrefix(name, "ZIZMOR_") ||
		strings.HasPrefix(name, "TF_") || strings.HasPrefix(name, "TOFU_") || strings.HasPrefix(name, "TFLINT_") || name == "TERRAFORM_CONFIG"
}

// execute runs a command in dir with input and the environment added to the
// kit's own, less what overrides a check, and returns what it wrote to
// standard output and to standard error, also when it fails.
func execute(ctx context.Context, dir, input string, env []string, name string, args ...string) (stdout, stderr string, err error) {
	if err = installed(name); err != nil {
		return "", "", err
	}

	// One buffer each: the two are written at the same time.
	var out, said bytes.Buffer

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(input)
	cmd.Stdout = &out
	cmd.Stderr = &said
	cmd.Env = append(slices.DeleteFunc(os.Environ(), overrides), env...)
	// A generator or a test may leave a process running that holds the
	// output open: the command has ended, and its verdict stands.
	cmd.WaitDelay = leftRunning

	if err = cmd.Run(); err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		return out.String(), said.String(), fmt.Errorf("%s: %w", name, err)
	}

	return out.String(), said.String(), nil
}

// failure is the error of a command that failed: everything it printed, or
// how it ended when it printed nothing.
func failure(stdout, stderr string, err error) error {
	if said := strings.TrimSpace(strings.TrimSpace(stdout) + "\n" + strings.TrimSpace(stderr)); said != "" {
		return errors.New(said)
	}

	return err
}

// tool runs a command in dir for its verdict alone.
func tool(ctx context.Context, dir, name string, args ...string) error {
	_, err := output(ctx, dir, name, args...)

	return err
}

// matched returns the repository files that satisfy match.
func (c *checker) matched(match func(string) bool) []string {
	var files []string

	for _, file := range c.files {
		if match(file) {
			files = append(files, file)
		}
	}

	return files
}

// over runs a tool on the files that match, or skips when none does.
func (c *checker) over(ctx context.Context, what string, match func(string) bool, name string, args ...string) error {
	return c.overFrom(ctx, what, match, "", name, args...)
}

// overFrom is over for a tool that reads input, such as the kit's default
// settings when the step names noSettings.
func (c *checker) overFrom(ctx context.Context, what string, match func(string) bool, input, name string, args ...string) error {
	files := c.matched(match)
	if len(files) == 0 {
		return inapplicable("the repository has no " + what)
	}

	// A name is passed with ./ before it: a file called --version is a file.
	for i, file := range files {
		files[i] = "./" + file
	}

	_, err := outputFrom(ctx, c.repo, input, name, append(args, files...)...)

	return err
}

// noSettings is what a step names as a tool's settings file when the
// repository has none: the step writes the kit's default settings, or none, on
// the tool's standard input. A tool that finds no file of the project goes on
// to one of the user's, outside the repository.
const noSettings = "/dev/stdin"

// topFile returns the first of the names that is a file at the top of the
// repository, with ./ before it, or "".
func (c *checker) topFile(names ...string) string {
	for _, name := range names {
		if slices.Contains(c.files, name) {
			return "./" + name
		}
	}

	return ""
}

func (c *checker) synced(context.Context) error {
	return c.runSync(true)
}

func (c *checker) syncConfig(context.Context) error {
	return c.runSync(false)
}

func (c *checker) runSync(checkOnly bool) error {
	root, err := os.OpenRoot(c.module)
	if err != nil {
		return fmt.Errorf("open the project folder: %w", err)
	}

	return errors.Join(sync(root, checkOnly, io.Discard), syncTerraform(root, checkOnly, io.Discard), root.Close())
}

// modules finds the Go modules of the repository that no run of the checks
// reads. The Go steps run ./... in the project's folder, and ./... leaves out
// a folder with a go.mod of its own (`go help packages`). Such a module is a
// project with its own agentic-kit.yaml and its own run, or test data in a
// testdata folder, which ./... leaves out as well.
func (c *checker) modules(context.Context) error {
	within, err := filepath.Rel(c.repo, c.module)
	if err != nil {
		return fmt.Errorf("find the project in the repository: %w", err)
	}

	own := path.Join(filepath.ToSlash(within), "go.mod")

	others := c.matched(func(file string) bool { return path.Base(file) == "go.mod" && file != own })
	if len(others) == 0 {
		return inapplicable("the repository has no other go.mod")
	}

	var unchecked []string

	for _, file := range others {
		folder := path.Dir(file)
		if !slices.Contains(strings.Split(folder, "/"), "testdata") && !slices.Contains(c.files, path.Join(folder, kit.ProjectFile)) {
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

	version, err := output(ctx, c.module, "golangci-lint", "version", "--short")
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
	return tool(ctx, c.module, "golangci-lint", "run", "--allow-serial-runners", "./...")
}

// lintFix runs golangci-lint's formatters and auto-fixers, reporting any
// findings that require a manual fix.
func (c *checker) lintFix(ctx context.Context) error {
	if err := c.checkLintVersion(ctx); err != nil {
		return err
	}

	return tool(ctx, c.module, "golangci-lint", "run", "--fix", "--allow-serial-runners", "./...")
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

	stdout, stderr, err := execute(ctx, c.module, "", env, command[0], command[1:]...)
	if err != nil {
		return failure(stdout, stderr, err)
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
	root, err := os.OpenRoot(c.module)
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
	root, err := os.OpenRoot(c.module)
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
		head, err := output(ctx, c.repo, "git", "rev-parse", "--verify", "--end-of-options", "HEAD^{commit}")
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
	empty, err := output(ctx, c.repo, "git", "hash-object", "-t", "tree", os.DevNull)
	if err != nil {
		return fmt.Errorf("name the empty tree: %w", err)
	}

	found, said, err := execute(ctx, c.repo, "", []string{"GIT_ATTR_SOURCE=" + strings.TrimSpace(empty)}, "gitleaks", args...)
	if err != nil {
		return failure(found, said, err)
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
	files := c.matched(prose)
	if len(files) == 0 {
		return inapplicable("the repository has no Markdown or text file")
	}

	args := []string{"--format", "brief", "--force-exclude", "--isolated", "--file-list", "-"}
	if config := c.topFile("typos.toml", "_typos.toml", ".typos.toml", "Cargo.toml", "pyproject.toml"); config != "" {
		args = append(args, "--config", config)
	}

	_, err := outputFrom(ctx, c.repo, strings.Join(files, "\n"), "typos", args...)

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

	root, err := os.OpenRoot(c.repo)
	if err != nil {
		return nil, fmt.Errorf("open the repository: %w", err)
	}

	shells := map[string]string{}

	for _, file := range c.files {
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
		if err = installed("shellcheck"); err != nil {
			return err
		}
	}

	// shellcheck stops at a zsh script with SC1071
	// (src/ShellCheck/Parser.hs:3472 and 3505): shfmt alone reads those.
	checked := func(file string) bool {
		shell, is := shells[file]

		return is && shell != "zsh"
	}

	err = c.overJudged(ctx, "shell script shellcheck reads", checked, shellcheckIgnore, "shellcheck", "--norc", "--color=never")
	if len(steps) == 0 {
		return err
	}

	var (
		problems []error
		nothing  inapplicable
	)

	if !errors.As(err, &nothing) {
		problems = append(problems, err)
	}

	// A run step's disable directive turns checks off as a script's does.
	problems = append(problems, c.judgeLines(c.matched(actions.Action), shellcheckIgnore))

	for _, step := range steps {
		problems = append(problems, step.check(ctx, c.repo))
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

	return c.over(ctx, "shell script", script, "shfmt", flag)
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
	files := c.matched(actions.Action)
	if len(files) == 0 {
		return nil, nil
	}

	root, err := os.OpenRoot(c.repo)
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

	out, said, err := execute(ctx, dir, script, nil, "shellcheck", "--norc", "--format=json", "--external-sources",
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

// dockerfile matches the names hadolint is given to lint: every name that
// begins with Dockerfile (docs/INTEGRATION.md, v2.16.1) or Containerfile,
// which its pre-commit hook lints too, up to a dot, a dash or an underscore,
// and one that ends in .Dockerfile, the name Docker's documentation gives a
// second Dockerfile, or .containerfile, in any letter case.
// <name>.dockerignore is the ignore file of a Dockerfile.
func dockerfile(file string) bool {
	name := path.Base(file)
	lower := strings.ToLower(name)

	if strings.HasSuffix(lower, ".dockerignore") {
		return false
	}

	for _, prefix := range []string{"Dockerfile", "Containerfile"} {
		if rest, found := strings.CutPrefix(name, prefix); found && (rest == "" || strings.IndexByte(".-_", rest[0]) >= 0) {
			return true
		}
	}

	return strings.HasSuffix(lower, ".dockerfile") || strings.HasSuffix(lower, ".containerfile")
}

// dockerfiles runs hadolint with the settings file at the top of the
// repository alone. Without -c it reads one in the folder it runs in, and
// then the user's own (src/Hadolint/Config/Configfile.hs, v2.16.1).
func (c *checker) dockerfiles(ctx context.Context) error {
	files := c.matched(dockerfile)
	if len(files) == 0 {
		return inapplicable("the repository has no Dockerfile")
	}

	config := c.topFile(".hadolint.yaml", ".hadolint.yml")
	if config != "" {
		if err := c.hadolintSettings(config); err != nil {
			return err
		}
	}

	judged := c.judgeLines(files, hadolintComment)

	// hadolint passes a file with findings of the levels info and style unless
	// it is told not to. Its ignore comments are not read: an exception goes to
	// .hadolint.yaml.
	args := []string{"--no-color", "--failure-threshold", "style", "--disable-ignore-pragma", "--config", cmp.Or(config, noSettings)}
	for _, file := range files {
		args = append(args, "./"+file)
	}

	// An empty file is no YAML to hadolint: settings that set nothing are {}.
	found, warned, err := execute(ctx, c.repo, "{}", nil, "hadolint", args...)
	if err != nil {
		return errors.Join(judged, failure(found, warned, err))
	}

	// hadolint prints a settings file it cannot parse, and lints without it (app/Main.hs).
	if strings.Contains(warned, "Error parsing your config file") {
		return errors.Join(judged, fmt.Errorf("hadolint cannot parse %s and ran without it: fix the file\n%s", config, strings.TrimSpace(warned)))
	}

	return judged
}

// hadolintSettings refuses the settings with which hadolint can pass a
// Dockerfile that breaks a rule: no-fail, and a format, since the codeclimate
// and codacy ones exit 0 (app/Main.hs, v2.16.1) and the formats of the file
// add to the one on the command line (src/Hadolint/Config/Configuration.hs).
func (c *checker) hadolintSettings(config string) error {
	data, err := c.read(config)
	if err != nil {
		return err
	}

	var settings map[string]any
	if err = yaml.Unmarshal(data, &settings); err != nil {
		return fmt.Errorf("parse %s: %w", config, err)
	}

	var refused []string

	for _, key := range []string{"no-fail", "format", "formats"} {
		if _, is := settings[key]; is {
			refused = append(refused, fmt.Sprintf("%s: %s can make hadolint pass a Dockerfile that breaks a rule: remove it", config, key))
		}
	}

	if len(refused) > 0 {
		return errors.New(strings.Join(refused, "\n"))
	}

	return nil
}

// read reads a file of the repository.
func (c *checker) read(name string) ([]byte, error) {
	root, err := os.OpenRoot(c.repo)
	if err != nil {
		return nil, fmt.Errorf("open the repository: %w", err)
	}

	data, err := root.ReadFile(name)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("read %s: %w", name, err), root.Close())
	}

	return data, root.Close()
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
	if config := c.topFile("checkmake.ini"); config != "" {
		return c.over(ctx, "Makefile", makefile, "checkmake", "--config", config)
	}

	return c.overFrom(ctx, "Makefile", makefile, checkmakeDefaults, "checkmake", "--config", noSettings)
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
	files := c.matched(markdownFile)
	if len(files) == 0 {
		return inapplicable("the repository has no Markdown file")
	}

	args := []string{"--config", cmp.Or(c.topFile("lychee.toml"), noSettings), "--offline", "--no-progress", "--mode", "plain", "--include-fragments"}
	for _, file := range files {
		args = append(args, "./"+globEscaper.Replace(file))
	}

	return tool(ctx, c.repo, "lychee", args...)
}

func (c *checker) hasRumdlConfig() bool {
	return slices.ContainsFunc(c.files, func(file string) bool {
		base := path.Base(file)

		return base == ".rumdl.toml" || base == "rumdl.toml"
	})
}

func (c *checker) markdown(ctx context.Context) error {
	if !c.hasRumdlConfig() {
		return inapplicable("the repository has no .rumdl.toml")
	}

	// rumdl drops a rule it does not know, such as an unknown name under
	// enable, with a warning and passes (src/cli_types.rs, v0.4.1).
	return c.overJudged(ctx, "Markdown file", markdownFile, markdownIgnore, "rumdl", "check", "--no-cache", "--deny-config-warnings")
}

func (c *checker) markdownFix(ctx context.Context) error {
	if !c.hasRumdlConfig() {
		return inapplicable("the repository has no .rumdl.toml")
	}

	return c.over(ctx, "Markdown file", markdownFile, "rumdl", "fmt", "--no-cache")
}

func (c *checker) skills(context.Context) error {
	if c.tooManyNames != nil {
		return c.tooManyNames
	}

	root, err := os.OpenRoot(c.repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	names := c.names()

	unlisted := c.unlisted(root, agentReads(names))
	if err = root.Close(); err != nil {
		return err
	}

	if len(unlisted) == 0 && !slices.ContainsFunc(names, func(name string) bool {
		return skillFile(name) || claudeKind(c.repo, name) != "" || pluginManifest(name)
	}) {
		return inapplicable("the repository has no SKILL.md, command, subagent or plugin")
	}

	if len(unlisted) > 0 {
		err = errors.New(strings.Join(unlisted, "\n"))
	}

	return errors.Join(err, checkSkills(c.repo, names))
}

func sqlMigration(file string) bool {
	if path.Ext(file) != ".sql" {
		return false
	}

	return slices.ContainsFunc(strings.Split(path.Dir(file), "/"), func(part string) bool {
		return part == "migrations" || part == "drizzle"
	})
}

func (c *checker) squawkConfig() string {
	for _, name := range []string{".squawk.toml", "squawk.toml"} {
		if slices.Contains(c.files, name) {
			return "./" + name
		}
	}

	return os.DevNull
}

// sqlcConfig matches the files sqlc reads its settings from
// (internal/cmd/generate.go, v1.31.1).
func sqlcConfig(file string) bool {
	base := path.Base(file)

	return base == "sqlc.yaml" || base == "sqlc.yml" || base == "sqlc.json"
}

func (c *checker) sqlQueries(ctx context.Context) error {
	configs := c.matched(sqlcConfig)
	if len(configs) == 0 {
		return inapplicable("the repository has no sqlc.yaml, sqlc.yml or sqlc.json")
	}

	var problems []error

	for _, file := range configs {
		dir := filepath.Join(c.repo, filepath.FromSlash(path.Dir(file)))
		if err := tool(ctx, dir, "sqlc", "vet", "--no-remote", "-f", "./"+path.Base(file)); err != nil {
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
	configs := c.matched(bufConfig)
	if len(configs) == 0 {
		return inapplicable("the repository has no buf.yaml")
	}

	problems := []error{c.judgeLines(c.matched(protoFile), bufIgnore)}

	// buf reads only the files of a module of its buf.yaml.
	listed := map[string]bool{}

	for _, file := range configs {
		dir := filepath.Join(c.repo, filepath.FromSlash(path.Dir(file)))
		problems = append(problems,
			tool(ctx, dir, "buf", "lint"),
			tool(ctx, dir, "buf", "format", "-d", "--exit-code"),
		)

		files, err := output(ctx, dir, "buf", "ls-files")
		problems = append(problems, err)

		for line := range strings.Lines(files) {
			listed[path.Join(path.Dir(file), filepath.ToSlash(strings.TrimSpace(line)))] = true
		}
	}

	for _, file := range c.matched(protoFile) {
		if !listed[file] {
			problems = append(problems, fmt.Errorf("%s: is in no module of a buf.yaml, so buf neither lints nor formats it: add its folder to a module", file))
		}
	}

	return errors.Join(problems...)
}

func (c *checker) protosFix(ctx context.Context) error {
	configs := c.matched(bufConfig)
	if len(configs) == 0 {
		return inapplicable("the repository has no buf.yaml")
	}

	var problems []error

	for _, file := range configs {
		dir := filepath.Join(c.repo, filepath.FromSlash(path.Dir(file)))
		problems = append(problems, tool(ctx, dir, "buf", "format", "-w"))
	}

	return errors.Join(problems...)
}

func (c *checker) tidy(ctx context.Context) error {
	return tool(ctx, c.module, "go", "mod", "tidy", "-diff")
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
		return inapplicable("no file has a //go:generate line")
	}

	if err = tool(ctx, c.module, "go", "generate", "./..."); err != nil {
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

	within, err := filepath.Rel(c.repo, c.module)
	if err != nil {
		return nil, fmt.Errorf("find the project in the repository: %w", err)
	}

	root, err := os.OpenRoot(c.module)
	if err != nil {
		return nil, fmt.Errorf("open the project folder: %w", err)
	}

	files := map[string]content{}
	prefix := filepath.ToSlash(within) + "/"

	for _, file := range c.files {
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

// testZone is the local time zone the tests run in: 12:45 or 13:45 ahead of
// UTC, so a test that reads local time as UTC, or as whole hours, fails on
// every machine and not only on one abroad.
const testZone = "Pacific/Chatham"

// tests runs the tests in testZone, and fails a package whose tests did not
// run. When a TestMain returns without calling m.Run, the test binary exits
// with the code only m.Run sets, still 0 (go1.27.5,
// src/cmd/go/internal/load/test.go:884), and go test reports ok. The events
// of -json show whether a test ran.
func (c *checker) tests(ctx context.Context) error {
	stdout, stderr, err := execute(ctx, c.module, "", nil, "go", "test", "-json", "-race", "-count=1", "-shuffle=on", "-exec", "env TZ="+testZone, "./...")
	text, unrun := readTests(stdout)

	var problems []error

	if err != nil {
		problems = append(problems, failure(text, stderr, err))
	}

	for _, pkg := range unrun {
		problems = append(problems, fmt.Errorf("%s: its TestMain returned before m.Run, so its tests did not run: call m.Run on every path through TestMain", pkg))
	}

	return errors.Join(problems...)
}

// testEvent is a line of go test -json: a test event (`go doc test2json`), or
// a build event, which names its package in ImportPath (`go help buildjson`).
type testEvent struct {
	Action  string `json:"Action"`
	Package string `json:"Package"`
	Test    string `json:"Test"`
	Output  string `json:"Output"`
}

// noTestsToRun is the line m.Run prints when it finds no test to run
// (go1.27.5, src/testing/testing.go:2607). go test looks for the same line
// (src/cmd/go/internal/test/test.go:1395).
const noTestsToRun = "testing: warning: no tests to run\n"

// readTests reads the events of go test -json. It returns the text plain go
// test prints: the output of a test that failed, everything a package that
// failed printed, the last line of every other package, and the build's
// output. It also returns the packages that passed without running m.Run: no
// test ran, and m.Run did not say it found none.
func readTests(stream string) (string, []string) {
	type key struct{ pkg, test string }

	var (
		events []testEvent
		failed = map[key]bool{}
		ran    = map[string]bool{}
		last   = map[string]int{}
		passed []string
	)

	for line := range strings.Lines(stream) {
		var e testEvent
		if json.Unmarshal([]byte(line), &e) != nil {
			e = testEvent{Action: "output", Output: line}
		}

		switch {
		case e.Action == "run", e.Output == noTestsToRun:
			ran[e.Package] = true
		case e.Action == "fail":
			failed[key{e.Package, e.Test}] = true
		case e.Action == "pass" && e.Test == "":
			passed = append(passed, e.Package)
		}

		if e.Test == "" && e.Output != "" {
			last[e.Package] = len(events)
		}

		events = append(events, e)
	}

	var text strings.Builder

	for i, e := range events {
		if e.Package == "" || failed[key{e.Package, e.Test}] || e.Test == "" && last[e.Package] == i {
			text.WriteString(e.Output)
		}
	}

	var unrun []string

	for _, pkg := range passed {
		if !ran[pkg] {
			unrun = append(unrun, pkg)
		}
	}

	return text.String(), unrun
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
	files := c.matched(func(file string) bool {
		return slices.Contains(osvLockfiles(), path.Base(file)) && !slices.Contains(strings.Split(file, "/"), "testdata")
	})
	if len(files) == 0 {
		return inapplicable("the repository has no lockfile osv-scanner reads, other than go.mod")
	}

	// Empty settings override every osv-scanner.toml, whose ignores would lift
	// findings outside agentic-kit.yaml (pkg/osvscanner/osvscanner.go:179 at v2.7.1).
	args := []string{"scan", "source", "--format=table", "--config", noSettings}
	for _, file := range files {
		args = append(args, "--lockfile=./"+file)
	}

	return tool(ctx, c.repo, "osv-scanner", args...)
}

func (c *checker) dependencies(ctx context.Context) error {
	tags, err := c.buildTags()
	if err != nil {
		return err
	}

	// govulncheck v1.10.0 loads the packages with the tags of its -tags
	// (internal/scan/flags.go:44, internal/vulncheck/packages.go:201).
	return tool(ctx, c.module, "go", "run", govulncheck, "-tags="+tags, "./...")
}
