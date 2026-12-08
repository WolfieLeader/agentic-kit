package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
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
	c, err := newChecker(ctx, dir, false)
	if err != nil {
		return err
	}

	// git answers with the folder that holds the hooks of every worktree, or
	// the one core.hooksPath names.
	folder, err := output(ctx, c.module, "git", "rev-parse", "--git-path", "hooks")
	if err != nil {
		return fmt.Errorf("find the hooks folder: %w", err)
	}

	folder = strings.TrimSpace(folder)
	if !filepath.IsAbs(folder) {
		folder = filepath.Join(c.module, folder)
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

	for name, command := range hookRuns() {
		problems = append(problems, writeHook(root, name, hook(within, command), out))
	}

	return errors.Join(append(problems, root.Close())...)
}

// hook is the script of one hook. git starts a hook at the top of the
// repository; the script moves to the project and hands over to the kit,
// which the project's go.mod pins as a tool.
func hook(within, command string) string {
	quoted := "'" + strings.ReplaceAll(filepath.ToSlash(within), "'", `'\''`) + "'"

	return "#!/bin/sh\n" + hookMarker + "\ncd " + quoted + " && exec go tool kit " + command + "\n"
}

func writeHook(root *os.Root, name, script string, out io.Writer) error {
	have, err := root.ReadFile(name)

	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("read the %s hook: %w", name, err)
	case !bytes.Contains(have, []byte("\n"+hookMarker+"\n")):
		return fmt.Errorf("the %s hook was not written by kit hooks: add `go tool kit %s` to it, or remove it and run kit hooks again",
			name, hookRuns()[name])
	case string(have) == script:
		return say(out, "the %s hook is up to date\n", name)
	}

	// A hook is a program: git runs it only when it may be executed.
	if err := root.WriteFile(name, []byte(script), 0o755); err != nil {
		return fmt.Errorf("write the %s hook: %w", name, err)
	}

	return say(out, "wrote the %s hook\n", name)
}
