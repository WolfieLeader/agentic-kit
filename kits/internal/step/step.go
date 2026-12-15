// Package step is what every kit's checks share: the repository a run of
// kit reads, the commands the checks run, and the answers a step gives.
package step

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v4"
)

// ProjectFile is the file a project describes its use of the kits in.
const ProjectFile = "agentic-kit.yaml"

// GitHubAPI is where kit asks GitHub: when a release was published, and
// whether a repository is public.
const GitHubAPI = "https://api.github.com"

// TestZone is the local time zone the tests run in: 12:45 or 13:45 ahead of
// UTC, so a test that reads local time as UTC, or as whole hours, fails on
// every machine and not only on one abroad.
const TestZone = "Pacific/Chatham"

// Repo is the repository one run of kit reads.
type Repo struct {
	// Module is the project's folder: the one with agentic-kit.yaml.
	Module string
	// Dir is the top of the git repository the project is in. The checks
	// that are not about one module read all of it.
	Dir string
	// Files are the files of the repository that git does not ignore, with
	// forward slashes, relative to Dir.
	Files []string
}

// Inapplicable is what a step returns when the project has nothing for it to check.
type Inapplicable string

func (s Inapplicable) Error() string { return string(s) }

// Note is what a step returns when it passed and has something to say, such
// as an exception that has ended on its own.
type Note string

func (n Note) Error() string { return string(n) }

// leftRunning is how long a command's output stays open after the command
// itself has ended, for a process it started and left behind.
const leftRunning = 5 * time.Second

// Output runs a command in dir and returns what it wrote to standard Output.
// When the command fails, the error holds everything it printed.
func Output(ctx context.Context, dir, name string, args ...string) (string, error) {
	return OutputFrom(ctx, dir, "", name, args...)
}

// OutputFrom is output for a command that reads its input.
func OutputFrom(ctx context.Context, dir, input, name string, args ...string) (string, error) {
	stdout, stderr, err := Execute(ctx, dir, input, nil, name, args...)
	if err != nil {
		return "", Failure(stdout, stderr, err)
	}

	return stdout, nil
}

// Installed fails when the command is not on PATH.
func Installed(name string) error {
	if _, err := exec.LookPath(name); err != nil {
		return fmt.Errorf("%s is not installed: tools/README.md in the kit's repository lists the tools and how to install them", name)
	}

	return nil
}

// Overrides reports whether a variable of the environment changes what a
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
func Overrides(variable string) bool {
	name, _, _ := strings.Cut(variable, "=")

	return name == "GOFLAGS" || name == "SHELLCHECK_OPTS" ||
		strings.HasPrefix(name, "GOLANGCI_") && name != "GOLANGCI_LINT_CACHE" ||
		strings.HasPrefix(name, "GOOSE_") || strings.HasPrefix(name, "HADOLINT_") || strings.HasPrefix(name, "ZIZMOR_") ||
		strings.HasPrefix(name, "TF_") || strings.HasPrefix(name, "TOFU_") || strings.HasPrefix(name, "TFLINT_") || name == "TERRAFORM_CONFIG"
}

// Execute runs a command in dir with input and the environment added to the
// kit's own, less what overrides a check, and returns what it wrote to
// standard output and to standard error, also when it fails.
func Execute(ctx context.Context, dir, input string, env []string, name string, args ...string) (stdout, stderr string, err error) {
	if err = Installed(name); err != nil {
		return "", "", err
	}

	// One buffer each: the two are written at the same time.
	var out, said bytes.Buffer

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(input)
	cmd.Stdout = &out
	cmd.Stderr = &said
	cmd.Env = append(slices.DeleteFunc(os.Environ(), Overrides), env...)
	// A generator or a test may leave a process running that holds the
	// output open: the command has ended, and its verdict stands.
	cmd.WaitDelay = leftRunning

	if err = cmd.Run(); err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		return out.String(), said.String(), fmt.Errorf("%s: %w", name, err)
	}

	return out.String(), said.String(), nil
}

// Failure is the error of a command that failed: everything it printed, or
// how it ended when it printed nothing.
func Failure(stdout, stderr string, err error) error {
	if said := strings.TrimSpace(strings.TrimSpace(stdout) + "\n" + strings.TrimSpace(stderr)); said != "" {
		return errors.New(said)
	}

	return err
}

// Tool runs a command in dir for its verdict alone.
func Tool(ctx context.Context, dir, name string, args ...string) error {
	_, err := Output(ctx, dir, name, args...)

	return err
}

// Matched returns the repository files that satisfy match.
func (r *Repo) Matched(match func(string) bool) []string {
	var files []string

	for _, file := range r.Files {
		if match(file) {
			files = append(files, file)
		}
	}

	return files
}

// Over runs a tool on the files that match, or skips when none does.
func (r *Repo) Over(ctx context.Context, what string, match func(string) bool, name string, args ...string) error {
	return r.OverFrom(ctx, what, match, "", name, args...)
}

// OverFrom is over for a tool that reads input, such as the kit's default
// settings when the step names noSettings.
func (r *Repo) OverFrom(ctx context.Context, what string, match func(string) bool, input, name string, args ...string) error {
	files := r.Matched(match)
	if len(files) == 0 {
		return Inapplicable("the repository has no " + what)
	}

	// A name is passed with ./ before it: a file called --version is a file.
	for i, file := range files {
		files[i] = "./" + file
	}

	_, err := OutputFrom(ctx, r.Dir, input, name, append(args, files...)...)

	return err
}

// NoSettings is what a step names as a tool's settings file when the
// repository has none: the step writes the kit's default settings, or none, on
// the tool's standard input. A tool that finds no file of the project goes on
// to one of the user's, outside the repository.
const NoSettings = "/dev/stdin"

// TopFile returns the first of the names that is a file at the top of the
// repository, with ./ before it, or "".
func (r *Repo) TopFile(names ...string) string {
	for _, name := range names {
		if slices.Contains(r.Files, name) {
			return "./" + name
		}
	}

	return ""
}

// Read reads a file of the repository.
func (r *Repo) Read(name string) ([]byte, error) {
	root, err := os.OpenRoot(r.Dir)
	if err != nil {
		return nil, fmt.Errorf("open the repository: %w", err)
	}

	data, err := root.ReadFile(name)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("read %s: %w", name, err), root.Close())
	}

	return data, root.Close()
}

// ReadModule reads a file of the project, relative to go.mod.
func (r *Repo) ReadModule(name string) ([]byte, error) {
	root, err := os.OpenRoot(r.Module)
	if err != nil {
		return nil, fmt.Errorf("open the project folder: %w", err)
	}

	data, err := root.ReadFile(name)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("read %s: %w", name, err), root.Close())
	}

	return data, root.Close()
}

// List reads the files git tracks or would add. A file that is tracked and
// deleted from the folder is left out, and so are links, submodules and
// repositories of their own.
func (r *Repo) List(ctx context.Context) error {
	tracked, err := Output(ctx, r.Dir, "git", "ls-files", "-z", "--stage")
	if err != nil {
		return fmt.Errorf("list the repository's files: %w", err)
	}

	untracked, err := Output(ctx, r.Dir, "git", "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return fmt.Errorf("list the repository's files: %w", err)
	}

	root, err := os.OpenRoot(r.Dir)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	r.Files = r.Files[:0]

	// A submodule is an entry of mode 160000, whether its folder is checked
	// out, empty or missing.
	for entry := range strings.SplitSeq(strings.TrimRight(tracked, "\x00"), "\x00") {
		if mode, name, ok := strings.Cut(entry, "\t"); ok && !strings.HasPrefix(mode, "160000 ") {
			r.add(root, name)
		}
	}

	// git lists a repository of its own inside the folder as one entry that
	// ends in a slash.
	for name := range strings.SplitSeq(strings.TrimRight(untracked, "\x00"), "\x00") {
		if !strings.HasSuffix(name, "/") {
			r.add(root, name)
		}
	}

	slices.Sort(r.Files)
	r.Files = slices.Compact(r.Files)

	return root.Close()
}

// add adds a name git lists to the files when it is a regular file.
func (r *Repo) add(root *os.Root, name string) {
	if info, err := root.Lstat(name); err == nil && info.Mode().IsRegular() {
		r.Files = append(r.Files, name)
	}
}

// Indent puts a step's output under its line.
func Indent(text string) string {
	return "      " + strings.ReplaceAll(strings.TrimRight(text, "\n"), "\n", "\n      ")
}

// Sections reads the module's project file and the names of the sections it
// holds. kit has checked the file before any step runs.
func (r *Repo) Sections() ([]byte, []string, error) {
	data, err := r.ReadModule(ProjectFile)
	if err != nil {
		return nil, nil, err
	}

	keys, err := SectionNames(data)

	return data, keys, err
}

// SectionNames returns the names of the sections a project file holds.
func SectionNames(data []byte) ([]string, error) {
	var top map[string]yaml.Node
	if err := yaml.Unmarshal(data, &top); err != nil {
		return nil, fmt.Errorf("parse %s: %w", ProjectFile, err)
	}

	return slices.Sorted(maps.Keys(top)), nil
}

// A Judge returns the problem with each line of a file, by index, that holds a
// suppression the kit refuses.
type Judge func(lines []string) map[int]string

// EachLine judges every line alone.
func EachLine(problem func(line string) string) Judge {
	return func(lines []string) map[int]string {
		found := map[int]string{}

		for i, line := range lines {
			if p := problem(line); p != "" {
				found[i] = p
			}
		}

		return found
	}
}

// Refused refuses every comment pattern matches and names the place for the
// exception instead.
func Refused(pattern *regexp.Regexp, what, instead string) func(string) string {
	return func(line string) string {
		if pattern.MatchString(line) {
			return "inline " + what + " comment: move the exception to " + instead
		}

		return ""
	}
}

// JudgeLines returns each line of the files that judge finds wrong.
func (r *Repo) JudgeLines(files []string, judge Judge) error {
	root, err := os.OpenRoot(r.Dir)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	var found []string

	for _, file := range files {
		data, readErr := root.ReadFile(file)
		if readErr != nil {
			return errors.Join(fmt.Errorf("read %s: %w", file, readErr), root.Close())
		}

		problems := judge(strings.Split(string(data), "\n"))
		for _, i := range slices.Sorted(maps.Keys(problems)) {
			found = append(found, fmt.Sprintf("%s:%d: %s", file, i+1, problems[i]))
		}
	}

	closeErr := root.Close()
	if len(found) > 0 {
		return errors.Join(errors.New(strings.Join(found, "\n")), closeErr)
	}

	return closeErr
}

// OverJudged judges the lines of the files that match, then runs the tool on
// them, or skips when no file matches.
func (r *Repo) OverJudged(ctx context.Context, what string, match func(string) bool, judge Judge, name string, args ...string) error {
	files := r.Matched(match)
	if len(files) == 0 {
		return Inapplicable("the repository has no " + what)
	}

	return errors.Join(r.JudgeLines(files, judge), r.Over(ctx, what, match, name, args...))
}

// Difference names the first line where the file and what the kit renders
// differ.
func Difference(have, want []byte) string {
	haveLines, wantLines := strings.Split(string(have), "\n"), strings.Split(string(want), "\n")

	for i := range max(len(haveLines), len(wantLines)) {
		var a, b string

		if i < len(haveLines) {
			a = haveLines[i]
		}

		if i < len(wantLines) {
			b = wantLines[i]
		}

		if a != b {
			// Quoted, so a difference in white space or in line endings shows.
			return fmt.Sprintf("line %d\n  in the file: %q\n  rendered:    %q", i+1, a, b)
		}
	}

	return ""
}

func Say(out io.Writer, format string, args ...any) error {
	if _, err := fmt.Fprintf(out, format, args...); err != nil {
		return fmt.Errorf("write the result: %w", err)
	}

	return nil
}

// SyncMarked writes one rendered file that opens with marker, or with check
// compares it. A file that does not open with the marker is the project's
// own, and is never overwritten.
func SyncMarked(root *os.Root, name, marker string, want []byte, check bool, out io.Writer) error {
	have, err := root.ReadFile(name)

	switch {
	case errors.Is(err, fs.ErrNotExist) && check:
		return fmt.Errorf("%s is missing: run `kit sync`", name)
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("read %s: %w", name, err)
	case !bytes.HasPrefix(have, []byte(marker)):
		return fmt.Errorf("%s was not written by kit sync: move what the project still needs into %s as exceptions, then remove it", name, ProjectFile)
	case check && !bytes.Equal(have, want):
		return fmt.Errorf("%s is not what the kit renders from %s: run `kit sync` and review the change.\n%s", name, ProjectFile, Difference(have, want))
	case bytes.Equal(have, want):
		return Say(out, "%s is up to date\n", name)
	}

	if err = root.WriteFile(name, want, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}

	return Say(out, "wrote %s\n", name)
}

// GitHubToken is the token the steps that ask the GitHub API send: GH_TOKEN,
// GITHUB_TOKEN, or the one gh is logged in with.
func (r *Repo) GitHubToken(ctx context.Context) (string, error) {
	if token := cmp.Or(os.Getenv("GH_TOKEN"), os.Getenv("GITHUB_TOKEN")); token != "" {
		return token, nil
	}

	said, err := Output(ctx, r.Dir, "gh", "auth", "token")
	if err != nil {
		return "", errors.New("need a GitHub token: set GH_TOKEN, or log in with gh auth login")
	}

	return strings.TrimSpace(said), nil
}

// GlobEscaper escapes what the glob crate reads as a pattern, the way its
// Pattern::escape does (src/lib.rs at v0.3.3, the release squawk and lychee
// lock).
var GlobEscaper = strings.NewReplacer("?", "[?]", "*", "[*]", "[", "[[]", "]", "[]]")
