package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/harness"
	kit "github.com/WolfieLeader/agentic-kit/kits/go"
	hc "github.com/WolfieLeader/agentic-kit/kits/html-css"
)

// goLockfiles are the files whose change asks for an audit of a Go module's
// dependencies.
var goLockfiles = []string{"**/go.mod", "**/go.sum"}

// syncHarness writes the agent harness at the top of the repository, or
// with check compares it with the files there. The harness is on when the
// agentic-kit.yaml at the top has a harness section: it needs no go.mod, so
// a repository with no Go, or with its modules in folders below, has it
// too. A harness section below the top is an error, and so are the
// harness's files when it is off: the agents still run them.
func syncHarness(ctx context.Context, dir string, check bool, out io.Writer) error {
	here, top, err := repositoryTop(dir)
	if err != nil || top == "" {
		return err
	}

	if here != top {
		if on, err := harnessSection(here); err != nil || on {
			return errors.Join(err, harnessBelow(here, top))
		}
	}

	on, err := harnessSection(top)
	if err != nil {
		return err
	}

	root, err := os.OpenRoot(top)
	if err != nil {
		return fmt.Errorf("open the top of the repository: %w", err)
	}

	defer func() { _ = root.Close() }()

	if !on {
		return harnessOff(root)
	}

	project, err := harnessProject(root)
	if err != nil {
		return err
	}

	if err = harness.Sync(root, project, check, out); err != nil || check {
		return err
	}

	return installKit(ctx, top, out)
}

// repositoryTop returns the folder with its links resolved, and the top
// of the repository it is in: the nearest folder up with a .git, a folder
// or a worktree's file. Outside a repository the top is "".
func repositoryTop(dir string) (string, string, error) {
	here, err := filepath.Abs(dir)
	if err == nil {
		here, err = filepath.EvalSymlinks(here)
	}

	if err != nil {
		return "", "", fmt.Errorf("find the project folder: %w", err)
	}

	for d := here; ; d = filepath.Dir(d) {
		_, err := os.Lstat(filepath.Join(d, ".git"))

		switch {
		case err == nil:
			return here, d, nil
		case !errors.Is(err, fs.ErrNotExist):
			return "", "", fmt.Errorf("look for .git: %w", err)
		case filepath.Dir(d) == d:
			return here, "", nil
		}
	}
}

// harnessSection reports whether the folder's agentic-kit.yaml has a
// harness section. No file is no section.
func harnessSection(dir string) (bool, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return false, fmt.Errorf("open %s: %w", dir, err)
	}

	defer func() { _ = root.Close() }()

	if _, err = root.Stat(kit.ProjectFile); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	_, keys, err := projectFile(root)

	return slices.Contains(keys, "harness"), err
}

func harnessBelow(here, top string) error {
	return fmt.Errorf("%s in %s has a harness section, and the harness belongs to the top of the repository: "+
		"move the section to %s", kit.ProjectFile, here, filepath.Join(top, kit.ProjectFile))
}

// harnessOff fails when the harness is off and its files are still there:
// the agents run their hooks, and the kit no longer keeps them working.
func harnessOff(root *os.Root) error {
	left, err := harness.Leftovers(root)
	if err != nil || len(left) == 0 {
		return err
	}

	return fmt.Errorf("the harness is off, as %s at the top of the repository has no harness section, and the kit wrote %s, which agents still run: "+
		"add `harness: {}` to %s and run `go tool kit sync`, or take the kit's files, section and entries out",
		kit.ProjectFile, strings.Join(left, ", "), kit.ProjectFile)
}

// harnessProject reads what the harness is rendered from: the harness
// section, and the Go kit when the top folder is a Go module.
func harnessProject(root *os.Root) (*harness.Project, error) {
	data, keys, err := projectFile(root)
	if err != nil {
		return nil, err
	}

	own, err := harness.ParseSection(data)
	if err != nil {
		return nil, err
	}

	project := &harness.Project{Own: own}

	// The kits that run npm tools, which CI installs from pnpm-lock.yaml.
	var node []harness.Kit

	for _, k := range []struct{ section, name string }{{"typescript", "TypeScript"}, {hc.Section, "HTML and CSS"}} {
		if slices.Contains(keys, k.section) {
			node = append(node, harness.Kit{Name: k.name, Lockfiles: []string{"**/pnpm-lock.yaml"}, Node: true})
		}
	}

	goProject, _, err := goModule(root)

	switch {
	case errors.Is(err, errNoGoModule):
		project.Kits = node

		return project, nil
	case err != nil:
		return nil, err
	}

	k, err := kit.Built()
	if err != nil {
		return nil, fmt.Errorf("load the kit: %w", err)
	}

	goKit := harness.Kit{Name: "Go", Lockfiles: goLockfiles, Servers: []harness.Server{harness.Gopls()}}
	for _, p := range k.PicksFor(goProject.Role, goProject.Choose...) {
		goKit.Picks = append(goKit.Picks, harness.Pick{Job: p.Job, Use: p.Use})
	}

	project.Kits = append([]harness.Kit{goKit}, node...)

	return project, nil
}

// harnessOn reports whether the repository the folder is in has the
// harness on, and returns its top.
func harnessOn(dir string) (string, bool, error) {
	_, top, err := repositoryTop(dir)
	if err != nil || top == "" {
		return "", false, err
	}

	on, err := harnessSection(top)

	return top, on, err
}

// kitExecutable returns the running kit's file. Tests point it at a kit
// they build.
var kitExecutable = os.Executable

// installKit copies the running kit into git's common folder, where the
// agent hooks run it: every worktree of a clone shares it, and no go
// command stands between a hook and the guard. A new file is renamed into
// place, so a hook never runs half a file.
func installKit(ctx context.Context, dir string, out io.Writer) error {
	common, err := output(ctx, dir, "git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return fmt.Errorf("find git's common folder: %w", err)
	}

	target := filepath.Join(strings.TrimSpace(common), filepath.FromSlash(harness.KitBinary))

	exe, err := kitExecutable()
	if err != nil {
		return fmt.Errorf("find the kit's own file: %w", err)
	}

	data, err := readWhole(exe)
	if err != nil {
		return err
	}

	if have, err := readWhole(target); err == nil && bytes.Equal(have, data) {
		return nil
	}

	folder := filepath.Dir(target)
	if err = os.MkdirAll(folder, 0o750); err != nil {
		return fmt.Errorf("make %s: %w", folder, err)
	}

	tmp, err := os.CreateTemp(folder, ".kit-*")
	if err != nil {
		return fmt.Errorf("install the kit: %w", err)
	}

	_, err = tmp.Write(data)
	err = errors.Join(err, tmp.Chmod(0o755), tmp.Close())

	if err == nil {
		err = os.Rename(tmp.Name(), target)
	}

	if err != nil {
		return errors.Join(fmt.Errorf("install the kit at %s: %w", target, err), os.Remove(tmp.Name()))
	}

	return say(out, "installed the kit the agent hooks run at %s\n", target)
}

// hookInstall installs the kit after git changes the tree, as a checkout,
// merge or rebase may change the kit's version.
func hookInstall(ctx context.Context, dir string, out io.Writer) error {
	top, on, err := harnessOn(dir)
	if err != nil || !on {
		return err
	}

	return installKit(ctx, top, out)
}

// readWhole reads a file by its path.
func readWhole(name string) ([]byte, error) {
	root, err := os.OpenRoot(filepath.Dir(name))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}

	data, err := root.ReadFile(filepath.Base(name))

	return data, errors.Join(err, root.Close())
}

// stopPayload is what Claude Code and Codex send a Stop hook on stdin
// (code.claude.com/docs/en/hooks#stop-input,
// developers.openai.com/codex/hooks).
type stopPayload struct {
	// Active says that the agent goes on because a Stop hook blocked it.
	Active bool `json:"stop_hook_active"`
}

// stopVerdict is the answer that keeps the agent going with the reason as
// its next instruction.
type stopVerdict struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

// stopTail is how many lines of the failing check go back to the agent.
const stopTail = 40

// hookStop runs when an agent ends its turn. When the work tree has changes
// and kit check -fast fails, it hands the failure back to the agent once.
// An error of its own exits 1, which both agents report and then let the
// turn end.
func hookStop(ctx context.Context, dir string, stdin io.Reader, out io.Writer) error {
	var payload stopPayload
	if err := json.UnmarshalRead(stdin, &payload); err != nil {
		return fmt.Errorf("read the hook's input: %w", err)
	}

	// The agent already had one try at the failure: a second block would
	// keep it going in circles.
	if payload.Active {
		return nil
	}

	status, said, err := execute(ctx, dir, "", nil, "git", "status", "--porcelain")
	if err != nil {
		return fmt.Errorf("git status: %w: %s", err, said)
	}

	if strings.TrimSpace(status) == "" {
		return nil
	}

	var report bytes.Buffer

	err = check(ctx, dir, true, true, &report)
	if err == nil {
		return nil
	}

	lines := strings.Split(strings.TrimRight(report.String(), "\n"), "\n")
	if len(lines) > stopTail {
		lines = lines[len(lines)-stopTail:]
	}

	reason := "kit check -fast fails on the work tree:\n" + strings.Join(lines, "\n") + "\n" + err.Error() +
		"\nFix the cause, or say plainly that the check is red and why you stop."

	if err := json.MarshalWrite(out, stopVerdict{Decision: "block", Reason: reason}); err != nil {
		return fmt.Errorf("write the hook's answer: %w", err)
	}

	return nil
}
