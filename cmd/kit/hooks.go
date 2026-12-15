package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// hookMarker is the second line of a hook the command wrote. A hook without
// it is somebody else's, and is left alone.
const hookMarker = "# Written by kit hooks: run it again to change this file."

var (
	// A scope may be a ticket key, such as ABC-123.
	conventionalHeader = regexp.MustCompile(`^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\([A-Za-z0-9][A-Za-z0-9._/-]*\))?!?: .+$`)
	autosquashPrefix   = regexp.MustCompile(`^((fixup|squash|amend)! )+`)
	commitAITrailer    = regexp.MustCompile(`(?i)(co-authored-by\s*:[^\n]*(claude|anthropic|codex|openai|copilot|gemini|cursor)|generated\s+with\s+\[?claude)`)
)

// hookRuns says what each hook runs: fast checks before a commit, message and
// branch checks on commit-msg, protected-branch + clean-tree + full checks
// before a push, and an install of the kit the agent hooks run after git
// changes the tree, which may change the kit's version.
func hookRuns() map[string]string {
	return map[string]string{
		"pre-commit":    "check -fast",
		"commit-msg":    `hook-commit-msg "$1"`,
		"pre-push":      `hook-pre-push "$2"`,
		"post-checkout": "hook-install",
		"post-merge":    "hook-install",
		"post-rewrite":  "hook-install",
	}
}

// hooks writes the git hooks of the repository the project is in.
func hooks(ctx context.Context, dir string, out io.Writer) error {
	c, err := newChecker(ctx, dir, false, false)
	if err != nil {
		return err
	}

	folder, err := c.hooksFolder(ctx)
	if err != nil {
		return err
	}

	within, err := filepath.Rel(c.repo, c.module)
	if err != nil {
		return fmt.Errorf("find the project in the repository: %w", err)
	}

	if err = os.MkdirAll(folder, 0o750); err != nil {
		return fmt.Errorf("create the hooks folder: %w", err)
	}

	root, err := os.OpenRoot(folder)
	if err != nil {
		return fmt.Errorf("open the hooks folder: %w", err)
	}

	var problems []error

	for _, name := range slices.Sorted(maps.Keys(hookRuns())) {
		problems = append(problems, writeHook(root, name, filepath.ToSlash(within), out))
	}

	problems = append(problems, root.Close())
	if err = errors.Join(problems...); err != nil {
		return err
	}

	return hookInstall(ctx, dir, out)
}

// hookCommitMsg enforces commit hygiene: no direct commits on main/master,
// Conventional Commits header format, no AI attribution trailers, and
// Finding: trailers that name a class from the list.
func hookCommitMsg(ctx context.Context, dir, msgFile string) error {
	if msgFile == "" {
		return errors.New("usage: kit hook-commit-msg <commit-msg-file>")
	}

	if branch, err := output(ctx, dir, "git", "symbolic-ref", "--short", "HEAD"); err == nil {
		b := strings.TrimSpace(branch)
		if b == "main" || b == "master" {
			return fmt.Errorf("direct commits on %s are refused: create a feature branch", b)
		}
	}

	raw, err := readCommitMessage(ctx, dir, msgFile)
	if err != nil {
		return err
	}

	classes, err := projectFindingClasses(dir)
	if err != nil {
		return err
	}

	return validateCommitMessage(string(raw), classNames(classes))
}

func readCommitMessage(ctx context.Context, dir, msgFile string) ([]byte, error) {
	candidates := []string{msgFile}
	if !filepath.IsAbs(msgFile) {
		candidates = []string{filepath.Join(dir, msgFile)}
		if top, err := output(ctx, dir, "git", "rev-parse", "--show-toplevel"); err == nil {
			candidates = append(candidates, filepath.Join(strings.TrimSpace(top), msgFile))
		}
	}

	for _, p := range candidates {
		root, err := os.OpenRoot(filepath.Dir(p))
		if err != nil {
			continue
		}

		data, readErr := root.ReadFile(filepath.Base(p))
		closeErr := root.Close()
		if readErr == nil {
			return data, closeErr
		}
	}

	return nil, fmt.Errorf("read commit message file %s: not found", msgFile)
}

func validateCommitMessage(raw string, classes []string) error {
	var bodyLines []string
	for line := range strings.Lines(raw) {
		trimmed := strings.TrimRight(line, "\r\n")
		// git commit -v puts the diff below this line; git drops it all.
		if trimmed == "# ------------------------ >8 ------------------------" {
			break
		}

		if strings.HasPrefix(trimmed, "#") {
			continue
		}

		bodyLines = append(bodyLines, trimmed)
	}

	text := strings.TrimSpace(strings.Join(bodyLines, "\n"))
	if text == "" {
		return errors.New("commit message is empty")
	}

	var problems []error

	header, _, _ := strings.Cut(text, "\n")
	// A fixup!, squash! or amend! subject names the commit it folds into.
	header = autosquashPrefix.ReplaceAllString(strings.TrimSpace(header), "")
	if !strings.HasPrefix(header, "Merge ") && !strings.HasPrefix(header, "Revert ") && !conventionalHeader.MatchString(header) {
		problems = append(problems, fmt.Errorf("commit subject %q does not follow Conventional Commits (e.g. feat(go): add analyzer)", header))
	}

	if commitAITrailer.MatchString(text) {
		problems = append(problems, errors.New("AI attribution trailers are not allowed in commit messages"))
	}

	problems = append(problems, validateFindings(text, classes)...)

	return errors.Join(problems...)
}

// hookPrePush refuses pushes to main/master, refuses pushing commits HEAD
// does not hold or with uncommitted tracked changes, refuses private terms,
// and runs the full `kit check` suite. remote is the URL git pushes to.
func hookPrePush(ctx context.Context, dir, remote string, api githubAPI, stdin io.Reader, out io.Writer) error {
	if err := checkPushRefs(ctx, dir, stdin); err != nil {
		return err
	}

	dirty, err := output(ctx, dir, "git", "status", "--porcelain", "--untracked-files=no")
	if err != nil {
		return fmt.Errorf("check working tree: %w", err)
	}

	if strings.TrimSpace(dirty) != "" {
		return errors.New("tracked files have uncommitted changes: commit or stash them before pushing so kit check verifies what is pushed")
	}

	if err = leakCheck(ctx, dir, remote, api); err != nil {
		return err
	}

	return check(ctx, dir, false, false, out)
}

// checkPushRefs reads the lines git gives the hook, each `<local ref>
// <local object> <remote ref> <remote object>` (githooks(5), pre-push).
func checkPushRefs(ctx context.Context, dir string, stdin io.Reader) error {
	if stdin == nil {
		return nil
	}

	const maxRefs = 1 << 20

	data, err := io.ReadAll(io.LimitReader(stdin, maxRefs))
	if err != nil {
		return fmt.Errorf("read pushed refs: %w", err)
	}

	var pushed strings.Builder

	for line := range strings.Lines(string(data)) {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}

		remoteRef := fields[2]
		if remoteRef == "refs/heads/main" || remoteRef == "refs/heads/master" {
			return fmt.Errorf("direct pushes to %s are refused: push a branch and open a pull request", remoteRef)
		}

		// A deleted ref sends nothing: its object is all zeros.
		if strings.Trim(fields[1], "0") != "" {
			pushed.WriteString(fields[1] + "\n")
		}
	}

	if pushed.Len() == 0 {
		return nil
	}

	// kit check reads HEAD and its history: a commit HEAD does not hold
	// would leave unchecked.
	outside, err := outputFrom(ctx, dir, pushed.String(), "git", "rev-list", "--max-count=1", "--stdin", "^HEAD")
	if err != nil {
		return fmt.Errorf("compare the pushed commits with HEAD: %w", err)
	}

	if outside = strings.TrimSpace(outside); outside != "" {
		return fmt.Errorf("the push sends commit %s, which HEAD does not hold, and kit check reads only HEAD: check out the branch you push, and push it from there", outside)
	}

	return nil
}

// hooksFolder asks git where the repository's hooks are: the folder every
// worktree shares, or the one core.hooksPath names. A folder outside the
// repository serves other repositories too, and a hook written there would
// run this project's checks on their commits.
func (c *checker) hooksFolder(ctx context.Context) (string, error) {
	var folders [2]string

	for i, name := range []string{"hooks", "."} {
		folder, err := output(ctx, c.module, "git", "rev-parse", "--git-path", name)
		if err != nil {
			return "", fmt.Errorf("find the hooks folder: %w", err)
		}

		folder = strings.TrimSpace(folder)
		if !filepath.IsAbs(folder) {
			folder = filepath.Join(c.module, folder)
		}

		// A folder that is not there yet has no links to follow.
		if resolved, err := filepath.EvalSymlinks(folder); err == nil {
			folder = resolved
		}

		folders[i] = folder
	}

	hooks, gitDir := folders[0], folders[1]

	common, err := output(ctx, c.module, "git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", fmt.Errorf("find the repository's own folder: %w", err)
	}

	for _, home := range []string{c.repo, gitDir, strings.TrimSpace(common)} {
		if inside, err := filepath.Rel(home, hooks); err == nil && filepath.IsLocal(inside) {
			return hooks, nil
		}
	}

	return "", fmt.Errorf("git keeps this repository's hooks in %s, outside the repository (core.hooksPath): other repositories use that folder too. "+
		"Call `go tool kit check` from the hook there that serves this repository", hooks)
}

// hook is the script of one hook. git starts a hook at the top of the
// repository; the script moves to the project and hands over to the kit,
// which the project's go.mod pins as a tool.
func hook(within, command string) string {
	return "#!/bin/sh\n" + hookMarker + "\n" + enter(within) + "exec go tool kit " + command + "\n"
}

// enter is the start of a hook's last line: the move to the project.
func enter(within string) string {
	return "cd '" + strings.ReplaceAll(within, "'", `'\''`) + "' && "
}

// writeHook writes a hook that is not there, or replaces the one an earlier
// version of the command wrote for this project. Any other hook stays.
func writeHook(root *os.Root, name, within string, out io.Writer) error {
	command := hookRuns()[name]
	script := hook(within, command)

	have, err := root.ReadFile(name)

	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("read the %s hook: %w", name, err)
	case string(have) == script:
		return say(out, "the %s hook is up to date\n", name)
	default:
		if err = replaceable(name, string(have), within, command); err != nil {
			return err
		}
	}

	// A hook is a program: git runs it only when it may be executed.
	if err = root.WriteFile(name, []byte(script), 0o755); err != nil {
		return fmt.Errorf("write the %s hook: %w", name, err)
	}

	return say(out, "wrote the %s hook\n", name)
}

// replaceable says why a hook that is there may not be replaced, or nil.
func replaceable(name, have, within, command string) error {
	// What somebody adds to a hook of their own to run this project's checks.
	byHand := "(" + enter(within) + "go tool kit " + command + ")"

	lines := strings.Split(have, "\n")
	if len(lines) < 2 || lines[1] != hookMarker {
		return fmt.Errorf("the %s hook was not written by kit hooks: add `%s` to it, or remove it and run kit hooks again", name, byHand)
	}

	// What the command writes: three lines, the last one for one project.
	if len(lines) != 4 || lines[3] != "" || !strings.Contains(lines[2], " && exec go tool kit ") {
		return fmt.Errorf("the %s hook was changed by hand, and kit hooks would undo that: remove the hook, or its second line to keep it", name)
	}

	if !strings.HasPrefix(lines[2], enter(within)) {
		other, _, _ := strings.Cut(strings.TrimPrefix(lines[2], "cd "), " && exec ")

		return fmt.Errorf("the %s hook runs the checks of %s, and a hook serves one project: to check both, remove its second line and add `%s` to it",
			name, other, byHand)
	}

	return nil
}
