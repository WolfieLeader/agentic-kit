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
	"strings"

	"github.com/WolfieLeader/agentic-kit/harness"
	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

// goLockfiles are the files whose change asks for an audit of a Go module's
// dependencies.
var goLockfiles = []string{"**/go.mod", "**/go.sum"}

// syncHarness writes the agent harness, or with check compares it with the
// files in the folder.
func syncHarness(root *os.Root, check bool, out io.Writer) error {
	p, err := harnessProject(root)
	if errors.Is(err, errNoHarness) {
		return nil
	}

	if err != nil {
		return err
	}

	return harness.Sync(root, p, check, out)
}

// errNoHarness says that the project folder gets no harness.
var errNoHarness = errors.New("no harness here: the harness goes at the top of a repository with a go.mod")

// harnessProject returns what the harness is rendered from, or errNoHarness. The harness belongs to a repository, so it is
// written only at the top of one. It runs the kit with go tool, so only next
// to a go.mod; without one, syncGo has said so.
func harnessProject(root *os.Root) (*harness.Project, error) {
	if _, err := root.Stat(".git"); errors.Is(err, fs.ErrNotExist) {
		return nil, errNoHarness
	}

	data, _, err := projectFile(root)
	if err != nil {
		return nil, err
	}

	own, err := harness.ParseSection(data)
	if err != nil {
		return nil, err
	}

	project, _, err := goModule(root)
	if errors.Is(err, errNoGoModule) {
		return nil, errNoHarness
	}

	if err != nil {
		return nil, err
	}

	k, err := kit.Built()
	if err != nil {
		return nil, fmt.Errorf("load the kit: %w", err)
	}

	goKit := harness.Kit{Name: "Go", Lockfiles: goLockfiles, Servers: []harness.Server{harness.Gopls()}}
	for _, p := range k.PicksFor(project.Role, project.Choose...) {
		goKit.Picks = append(goKit.Picks, harness.Pick{Job: p.Job, Use: p.Use})
	}

	return &harness.Project{Kits: []harness.Kit{goKit}, Own: own}, nil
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
