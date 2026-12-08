package main

import (
	"bytes"
	"context"
	"crypto/sha256"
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

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

// govulncheck is the release of the dependency scan the check runs. It has no
// binary release: the go command builds it, and checks it against go.sum's
// public record.
const govulncheck = "golang.org/x/vuln/cmd/govulncheck@v1.10.0"

// A step is one check of `kit check`.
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
		{"golangci-lint", true, (*checker).lint},
		{"gitleaks", true, (*checker).secrets},
		{"typos", true, (*checker).spelling},
		{"actionlint", true, (*checker).workflows},
		{"zizmor", true, (*checker).workflowAudit},
		{"shellcheck", true, (*checker).shell},
		{"shfmt", true, (*checker).shellFormat},
		{"hadolint", true, (*checker).dockerfiles},
		{"checkmake", true, (*checker).makefiles},
		{"go mod tidy", false, (*checker).tidy},
		{"go generate", false, (*checker).generated},
		{"go test", false, (*checker).tests},
		{"govulncheck", false, (*checker).dependencies},
	}
}

// inapplicable is what a step returns when the project has nothing for it to check.
type inapplicable string

func (s inapplicable) Error() string { return string(s) }

// checker is one run of the checks over a project.
type checker struct {
	// module is the project's folder: the one with go.mod.
	module string
	// repo is the top of the git repository the project is in. The checks
	// that are not about Go read all of it.
	repo string
	// files are the files of the repository that git does not ignore, with
	// forward slashes, relative to repo.
	files []string
	fast  bool
}

// check runs the project's checks: all of them, or the fast ones.
func check(ctx context.Context, dir string, fast bool, out io.Writer) error {
	c, err := newChecker(ctx, dir, fast)
	if err != nil {
		return err
	}

	chosen := steps()
	if fast {
		chosen = slices.DeleteFunc(chosen, func(s step) bool { return !s.fast })
	}

	return c.run(ctx, chosen, out)
}

// run runs the steps one after the other and reports every one: whoever
// fixes one failure sees the others too.
func (c *checker) run(ctx context.Context, chosen []step, out io.Writer) error {
	var failed []string

	for _, s := range chosen {
		err := s.run(c, ctx)

		var nothing inapplicable

		switch {
		case errors.As(err, &nothing):
			err = say(out, "skip  %s: %s\n", s.name, nothing)
		case err != nil:
			failed = append(failed, s.name)
			err = say(out, "FAIL  %s\n%s\n", s.name, indent(err.Error()))
		default:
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

func newChecker(ctx context.Context, dir string, fast bool) (*checker, error) {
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

	c := &checker{module: module, repo: strings.TrimSpace(repo), fast: fast}

	err = c.list(ctx)

	return c, err
}

// list reads the files git tracks or would add. A file that is tracked and
// deleted from the folder is left out.
func (c *checker) list(ctx context.Context) error {
	listed, err := output(ctx, c.repo, "git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return fmt.Errorf("list the repository's files: %w", err)
	}

	root, err := os.OpenRoot(c.repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	c.files = c.files[:0]

	for name := range strings.SplitSeq(strings.TrimRight(listed, "\x00"), "\x00") {
		if info, err := root.Lstat(name); err == nil && info.Mode().IsRegular() {
			c.files = append(c.files, name)
		}
	}

	slices.Sort(c.files)
	c.files = slices.Compact(c.files)

	return root.Close()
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
	if _, err := exec.LookPath(name); err != nil {
		return "", fmt.Errorf("%s is not installed: tools/README.md in the kit's repository lists the tools and how to install them", name)
	}

	// One buffer each: the two are written at the same time.
	var stdout, stderr bytes.Buffer

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(input)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	// A generator or a test may leave a process running that holds the
	// output open: the command has ended, and its verdict stands.
	cmd.WaitDelay = leftRunning

	if err := cmd.Run(); err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		said := strings.TrimSpace(strings.TrimSpace(stdout.String()) + "\n" + strings.TrimSpace(stderr.String()))
		if said != "" {
			return "", errors.New(said)
		}

		return "", fmt.Errorf("%s: %w", name, err)
	}

	return stdout.String(), nil
}

// tool runs a command in dir for its verdict alone.
func tool(ctx context.Context, dir, name string, args ...string) error {
	_, err := output(ctx, dir, name, args...)

	return err
}

// over runs a tool on the files that match, or skips when none does.
func (c *checker) over(ctx context.Context, what string, match func(string) bool, name string, args ...string) error {
	var files []string

	for _, file := range c.files {
		if match(file) {
			files = append(files, file)
		}
	}

	if len(files) == 0 {
		return inapplicable("the repository has no " + what)
	}

	// A name is passed with ./ before it: a file called --version is a file.
	for i, file := range files {
		files[i] = "./" + file
	}

	return tool(ctx, c.repo, name, append(args, files...)...)
}

func (c *checker) synced(context.Context) error {
	root, err := os.OpenRoot(c.module)
	if err != nil {
		return fmt.Errorf("open the project folder: %w", err)
	}

	return errors.Join(sync(root, true, io.Discard), root.Close())
}

// lint runs golangci-lint, after checking that it is the release the
// configuration was rendered for: another one has other linters and checks.
func (c *checker) lint(ctx context.Context) error {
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

	// golangci-lint lets one run at a time work, and a second one gives up
	// after five seconds. With this it waits: a hook is not failed by the
	// run an editor started.
	return tool(ctx, c.module, "golangci-lint", "run", "--allow-serial-runners", "./...")
}

// secrets scans what is about to be committed in the fast run, and every
// commit the repository holds in the full one.
func (c *checker) secrets(ctx context.Context) error {
	args := []string{"git", "--no-banner", "--no-color", "--redact", "--verbose"}
	if c.fast {
		args = append(args, "--pre-commit", "--staged")
	}

	return tool(ctx, c.repo, "gitleaks", args...)
}

// spelling hands typos the list of files: by itself it walks the folder and
// leaves out every file and folder whose name begins with a dot. With
// --force-exclude the project's typos.toml still takes files out.
func (c *checker) spelling(ctx context.Context) error {
	_, err := outputFrom(ctx, c.repo, strings.Join(c.files, "\n"), "typos", "--format", "brief", "--force-exclude", "--file-list", "-")

	return err
}

func workflow(file string) bool {
	ext := path.Ext(file)

	return path.Dir(file) == ".github/workflows" && (ext == ".yml" || ext == ".yaml")
}

func (c *checker) workflows(ctx context.Context) error {
	return c.over(ctx, "workflow", workflow, "actionlint", "-no-color")
}

// workflowAudit runs zizmor without the audits that ask GitHub: they need a
// token, and the same commit would pass or fail with the state of other
// repositories.
func (c *checker) workflowAudit(ctx context.Context) error {
	return c.over(ctx, "workflow", workflow, "zizmor", "--offline", "--no-progress", "--color", "never")
}

// scripts returns a matcher for the shell scripts shfmt finds: by extension,
// and by the first line of a file without one.
func (c *checker) scripts(ctx context.Context) (func(string) bool, error) {
	found, err := output(ctx, c.repo, "shfmt", "-f", ".")
	if err != nil {
		return nil, err
	}

	scripts := strings.Split(filepath.ToSlash(found), "\n")

	return func(file string) bool { return slices.Contains(scripts, file) }, nil
}

func (c *checker) shell(ctx context.Context) error {
	script, err := c.scripts(ctx)
	if err != nil {
		return err
	}

	return c.over(ctx, "shell script", script, "shellcheck", "--color=never")
}

func (c *checker) shellFormat(ctx context.Context) error {
	script, err := c.scripts(ctx)
	if err != nil {
		return err
	}

	return c.over(ctx, "shell script", script, "shfmt", "-d")
}

func (c *checker) dockerfiles(ctx context.Context) error {
	dockerfile := func(file string) bool {
		name := path.Base(file)

		return name == "Dockerfile" || strings.HasPrefix(name, "Dockerfile.") || strings.HasSuffix(name, ".Dockerfile")
	}

	// hadolint passes a file with findings of the levels info and style unless it is told not to.
	return c.over(ctx, "Dockerfile", dockerfile, "hadolint", "--no-color", "--failure-threshold", "style")
}

func (c *checker) makefiles(ctx context.Context) error {
	makefile := func(file string) bool {
		name := path.Base(file)

		return name == "Makefile" || name == "GNUmakefile" || path.Ext(name) == ".mk"
	}

	return c.over(ctx, "Makefile", makefile, "checkmake")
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

func (c *checker) tests(ctx context.Context) error {
	return tool(ctx, c.module, "go", "test", "-race", "./...")
}

func (c *checker) dependencies(ctx context.Context) error {
	return tool(ctx, c.module, "go", "run", govulncheck, "./...")
}
