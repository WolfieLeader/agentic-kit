package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const ciUsage = "usage: kit ci contract | kit ci base | kit ci tree"

// ciRun is what the steps of the kit's CI workflow read: GitHub Actions'
// variables (docs.github.com/en/actions/reference/variables-reference), the
// event that started the run, and the GitHub API.
type ciRun struct {
	dir       string
	repo      string
	eventName string
	event     ciEvent
	// output is the file a step writes its outputs to.
	output string
	// api asks the GitHub API for an endpoint and returns the answer.
	api func(ctx context.Context, endpoint string) ([]byte, error)
}

// ciEvent is the part of a pull_request event the steps read
// (docs.github.com/en/webhooks/webhook-events-and-payloads#pull_request).
type ciEvent struct {
	PullRequest *ciPull `json:"pull_request"`
	Repository  struct {
		DefaultBranch string `json:"default_branch"`
	} `json:"repository"`
}

// ciPull is the pull request of the event.
type ciPull struct {
	Body   string    `json:"body"`
	Labels []ciLabel `json:"labels"`
	Base   struct {
		Ref string `json:"ref"`
		SHA string `json:"sha"`
	} `json:"base"`
}

// ciLabel is a label of a pull request.
type ciLabel struct {
	Name string `json:"name"`
}

// ci runs one step of the kit's CI workflow.
func ci(ctx context.Context, dir string, args []string, out io.Writer) error {
	if len(args) != 1 {
		return errors.New(ciUsage)
	}

	run, err := ciFromEnv(dir)
	if err != nil {
		return err
	}

	switch args[0] {
	case "contract":
		return ciContract(ctx, run, out)
	case "base":
		return ciBase(ctx, run, out)
	case "tree":
		return ciTree(ctx, run, out)
	}

	return errors.New(ciUsage)
}

func ciFromEnv(dir string) (*ciRun, error) {
	run := &ciRun{
		dir:       dir,
		repo:      os.Getenv("GITHUB_REPOSITORY"),
		eventName: os.Getenv("GITHUB_EVENT_NAME"),
		output:    os.Getenv("GITHUB_OUTPUT"),
		api:       ghAPI(dir),
	}

	if run.repo == "" || run.eventName == "" {
		return nil, errors.New("kit ci runs as a step of the kit's workflow on GitHub Actions: GITHUB_REPOSITORY and GITHUB_EVENT_NAME are not set")
	}

	data, err := readAt(os.Getenv("GITHUB_EVENT_PATH"))
	if err != nil {
		return nil, fmt.Errorf("read the event: %w", err)
	}

	if err = json.Unmarshal(data, &run.event, json.RejectUnknownMembers(false)); err != nil {
		return nil, fmt.Errorf("parse the event: %w", err)
	}

	return run, nil
}

// ghAPI asks the GitHub API with gh, which the runner has, as the job's
// token in GH_TOKEN allows.
func ghAPI(dir string) func(ctx context.Context, endpoint string) ([]byte, error) {
	return func(ctx context.Context, endpoint string) ([]byte, error) {
		stdout, stderr, err := execute(ctx, dir, "", nil, "gh", "api", endpoint)
		if err != nil {
			return nil, fmt.Errorf("gh api %s: %w: %s", endpoint, err, strings.TrimSpace(stderr))
		}

		return []byte(stdout), nil
	}
}

// pullRequest reports whether the run is for a pull request.
func (r *ciRun) pullRequest() bool {
	return r.eventName == "pull_request" && r.event.PullRequest != nil
}

// setOutput writes a step output for the steps after it.
func (r *ciRun) setOutput(name, value string) error {
	if r.output == "" {
		return nil
	}

	folder, err := os.OpenRoot(filepath.Dir(r.output))
	if err != nil {
		return fmt.Errorf("open the step's outputs: %w", err)
	}

	f, err := folder.OpenFile(filepath.Base(r.output), os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return errors.Join(fmt.Errorf("open the step's outputs: %w", err), folder.Close())
	}

	_, err = fmt.Fprintf(f, "%s=%s\n", name, value)

	return errors.Join(err, f.Close(), folder.Close())
}

// readAt reads a file a variable of the runner names.
func readAt(name string) ([]byte, error) {
	folder, err := os.OpenRoot(filepath.Dir(name))
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", name, err)
	}

	data, err := folder.ReadFile(filepath.Base(name))

	return data, errors.Join(err, folder.Close())
}
