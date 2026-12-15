package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeAPI answers endpoints from a table, and fails on any other.
func fakeAPI(answers map[string]string) func(context.Context, string) ([]byte, error) {
	return func(_ context.Context, endpoint string) ([]byte, error) {
		for prefix, answer := range answers {
			if strings.HasPrefix(endpoint, prefix) {
				return []byte(answer), nil
			}
		}

		return nil, errors.New("no answer for " + endpoint)
	}
}

// ciRepository is a repository with a main branch and a feature branch on
// it that changes the given files.
func ciRepository(t *testing.T, changes map[string]string) (dir, base string) {
	t.Helper()

	alone(t)

	dir = folder(t, map[string]string{"agentic-kit.yaml": "harness:\n  critical: [\"guard/**\"]\n", "README.md": "# app\n"})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Start")

	out, _, err := execute(t.Context(), dir, "", nil, "git", "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	for name, data := range changes {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err = os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}

		if err = os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Change")

	return dir, strings.TrimSpace(out)
}

func pullRequestRun(dir, baseRef, baseSHA, body string, labels ...string) *ciRun {
	run := &ciRun{dir: dir, repo: "o/r", eventName: "pull_request"}
	run.event.Repository.DefaultBranch = "main"
	run.event.PullRequest = &ciPull{Body: body}
	run.event.PullRequest.Base.Ref = baseRef
	run.event.PullRequest.Base.SHA = baseSHA

	for _, l := range labels {
		run.event.PullRequest.Labels = append(run.event.PullRequest.Labels, ciLabel{Name: l})
	}

	return run
}

// TestCIContract: a change to a check path needs the critical label, and a
// pull request into main names its issue.
func TestCIContract(t *testing.T) {
	for _, c := range []struct {
		name    string
		changes map[string]string
		base    string
		body    string
		labels  []string
		fails   []string
	}{
		{"plain change into main", map[string]string{"app.go": "package app\n"}, "main", "Adds.\n\nCloses #12\n", nil, nil},
		{"no issue line", map[string]string{"app.go": "package app\n"}, "main", "Adds.", nil, []string{"Closes #<issue>"}},
		{"no issue with a reason", map[string]string{"app.go": "package app\n"}, "main", "No issue: a typo.\n", nil, nil},
		{"a workflow without the label", map[string]string{".github/workflows/x.yml": "on: push\n"}, "feature", "", nil, []string{`"critical" label`, ".github/workflows/x.yml"}},
		{"a project path without the label", map[string]string{"guard/rules.go": "package guard\n"}, "feature", "", nil, []string{"guard/rules.go"}},
		{"a lockfile with the label", map[string]string{"go.sum": "x\n"}, "feature", "", []string{"critical"}, nil},
		{"both wrong", map[string]string{"sub/go.mod": "module x\n"}, "main", "", nil, []string{"critical", "Closes"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, base := ciRepository(t, c.changes)

			var out bytes.Buffer
			err := ciContract(t.Context(), pullRequestRun(dir, c.base, base, c.body, c.labels...), &out)

			if len(c.fails) == 0 && err != nil {
				t.Fatalf("contract: %v", err)
			}

			for _, f := range c.fails {
				if err == nil || !strings.Contains(err.Error(), f) {
					t.Errorf("contract: %v, want an error with %q", err, f)
				}
			}
		})
	}
}

// TestCIBase: a stacked pull request needs a passing check, from GitHub
// Actions, on the exact base commit.
func TestCIBase(t *testing.T) {
	t.Parallel()

	const endpoint = "repos/o/r/commits/abc/check-runs"

	for _, c := range []struct {
		name, answer string
		passes       bool
	}{
		{"passed", `{"check_runs":[{"conclusion":"success","app":{"id":15368}}]}`, true},
		{"failed", `{"check_runs":[{"conclusion":"failure","app":{"id":15368}}]}`, false},
		{"another app", `{"check_runs":[{"conclusion":"success","app":{"id":1}}]}`, false},
		{"not yet", `{"check_runs":[]}`, false},
	} {
		run := pullRequestRun(".", "feature", "abc", "")
		run.api = fakeAPI(map[string]string{endpoint: c.answer})

		err := ciBase(t.Context(), run, &bytes.Buffer{})
		if (err == nil) != c.passes {
			t.Errorf("%s: %v", c.name, err)
		}
	}

	// Into the default branch, the branch rules guard the base: no call.
	run := pullRequestRun(".", "main", "abc", "")
	run.api = fakeAPI(nil)

	if err := ciBase(t.Context(), run, &bytes.Buffer{}); err != nil {
		t.Errorf("into main: %v", err)
	}
}

// TestCITree: a passing run on the same tree skips the checks, and any
// other tree runs them.
func TestCITree(t *testing.T) {
	dir, _ := ciRepository(t, map[string]string{"app.go": "package app\n"})

	tree, _, err := execute(t.Context(), dir, "", nil, "git", "rev-parse", "HEAD^{tree}")
	if err != nil {
		t.Fatal(err)
	}

	tree = strings.TrimSpace(tree)

	for _, c := range []struct {
		name, answer, want string
	}{
		{"same tree", `{"workflow_runs":[{"html_url":"u1","head_commit":{"tree_id":"0000"}},{"html_url":"u2","head_commit":{"tree_id":"` + tree + `"}}]}`, "checked=true\n"},
		{"other trees", `{"workflow_runs":[{"html_url":"u1","head_commit":{"tree_id":"0000"}}]}`, "checked=false\n"},
	} {
		output := filepath.Join(t.TempDir(), "output")
		if err = os.WriteFile(output, nil, 0o600); err != nil {
			t.Fatal(err)
		}

		run := &ciRun{dir: dir, repo: "o/r", eventName: "push", output: output}
		run.api = fakeAPI(map[string]string{"repos/o/r/actions/workflows/kit.yml/runs?": c.answer})

		if err = ciTree(t.Context(), run, &bytes.Buffer{}); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}

		if got, readErr := os.ReadFile(output); readErr != nil || string(got) != c.want {
			t.Errorf("%s: output %q, want %q", c.name, got, c.want)
		}
	}
}

// TestCIReadsTheRunner: kit ci reads the event the runner names, and
// refuses to run outside a workflow.
func TestCIReadsTheRunner(t *testing.T) {
	t.Setenv("GITHUB_REPOSITORY", "")

	if err := ci(t.Context(), ".", []string{"tree"}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "GITHUB_REPOSITORY") {
		t.Errorf("outside a workflow: %v", err)
	}

	event := filepath.Join(t.TempDir(), "event.json")
	if err := os.WriteFile(event, []byte(`{"pull_request":{"body":"b","labels":[{"name":"critical"}],"base":{"ref":"main","sha":"s"}},"repository":{"default_branch":"main"}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("GITHUB_REPOSITORY", "o/r")
	t.Setenv("GITHUB_EVENT_NAME", "pull_request")
	t.Setenv("GITHUB_EVENT_PATH", event)

	run, err := ciFromEnv(".")
	if err != nil {
		t.Fatal(err)
	}

	if !run.pullRequest() || run.event.PullRequest.Labels[0].Name != "critical" || run.event.Repository.DefaultBranch != "main" {
		t.Errorf("event = %+v", run.event)
	}

	if err = ci(t.Context(), ".", []string{"deploy"}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), ciUsage) {
		t.Errorf("an unknown step: %v", err)
	}
}
