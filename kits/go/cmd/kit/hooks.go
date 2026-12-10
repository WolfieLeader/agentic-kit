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
	"slices"
	"strings"
)

// hookMarker is the second line of a hook the command wrote. A hook without
// it is somebody else's, and is left alone.
const hookMarker = "# Written by kit hooks: run it again to change this file."

// hookRuns says what each hook runs: the fast checks before a commit, which
// happens often, and all of them before a push.
func hookRuns() map[string]string {
	return map[string]string{"pre-commit": "check -fast", "pre-push": "check"}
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

	return errors.Join(append(problems, root.Close())...)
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
