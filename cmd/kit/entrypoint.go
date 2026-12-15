package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
	"mvdan.cc/sh/v3/syntax"

	"github.com/WolfieLeader/agentic-kit/harness"
	actions "github.com/WolfieLeader/agentic-kit/kits/github-actions"
)

// The workflow rules (gap row 25):
//   - A required workflow has no paths filter. When a filter skips it, the
//     required status never arrives and the pull request waits forever, so
//     a required job decides inside itself what to run.
//   - A step runs the kit's entrypoint, never the linter or go test itself:
//     those run with the kit's pinned configuration only through kit check.

// filters are the keys of a trigger that skip a workflow for some changes
// (docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax).
var filters = []string{"paths", "paths-ignore", "branches-ignore"}

// filteredEvents are the triggers whose filters skip a required check.
var filteredEvents = []string{"pull_request", "pull_request_target", "push", "merge_group"}

// githubExpression is ${{ … }}, which the shell parser cannot read.
var githubExpression = regexp.MustCompile(`\$\{\{.*?\}\}`)

type workflowFile struct {
	On   any `yaml:"on"`
	Jobs map[string]struct {
		Name  string `yaml:"name"`
		Steps []struct {
			Name string `yaml:"name"`
			Run  string `yaml:"run"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

// entrypoint checks the workflows against the rules above.
func (c *checker) entrypoint(_ context.Context) error {
	files := c.matched(actions.Workflow)
	if len(files) == 0 {
		return inapplicable("the repository has no workflow")
	}

	root, err := os.OpenRoot(c.repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	defer func() { _ = root.Close() }()

	required, err := requiredChecks(root, c.matched(ruleset))
	if err != nil {
		return err
	}

	var problems []string

	for _, file := range files {
		data, err := root.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read %s: %w", file, err)
		}

		var w workflowFile
		if err = yaml.Unmarshal(data, &w); err != nil {
			// actionlint reports a workflow it cannot read.
			continue
		}

		problems = append(problems, filteredRequired(file, &w, required)...)

		if !harness.Marked(data) {
			problems = append(problems, directCalls(file, &w)...)
		}
	}

	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "\n"))
	}

	return nil
}

func ruleset(file string) bool {
	return path.Dir(file) == ".github/rulesets" && path.Ext(file) == ".json"
}

// requiredChecks returns the status checks the branch rules in the
// repository require, and the kit's own.
func requiredChecks(root *os.Root, files []string) ([]string, error) {
	required := []string{harness.CheckJob}

	for _, file := range files {
		data, err := root.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", file, err)
		}

		var rules struct {
			Rules []struct {
				Type       string `json:"type"`
				Parameters struct {
					Checks []struct {
						Context string `json:"context"`
					} `json:"required_status_checks"`
				} `json:"parameters"`
			} `json:"rules"`
		}

		if err = json.Unmarshal(data, &rules, json.RejectUnknownMembers(false)); err != nil {
			return nil, fmt.Errorf("parse %s: %w", file, err)
		}

		for _, r := range rules.Rules {
			for _, check := range r.Parameters.Checks {
				if r.Type == "required_status_checks" && !slices.Contains(required, check.Context) {
					required = append(required, check.Context)
				}
			}
		}
	}

	return required, nil
}

// filteredRequired reports a workflow with a required job and a trigger
// filter.
func filteredRequired(file string, w *workflowFile, required []string) []string {
	var jobs []string

	for id, job := range w.Jobs {
		name := job.Name
		if name == "" {
			name = id
		}

		if slices.Contains(required, name) {
			jobs = append(jobs, name)
		}
	}

	triggers, ok := w.On.(map[string]any)
	if len(jobs) == 0 || !ok {
		return nil
	}

	var problems []string

	for _, event := range filteredEvents {
		settings, ok := triggers[event].(map[string]any)
		if !ok {
			continue
		}

		for _, f := range filters {
			if _, set := settings[f]; set {
				problems = append(problems, fmt.Sprintf("%s: %s has %s, and runs the required check %s: "+
					"a skipped required check leaves the pull request waiting forever. Remove the filter, and decide inside the job what to run",
					file, event, f, strings.Join(jobs, ", ")))
			}
		}
	}

	slices.Sort(problems)

	return problems
}

// directCalls reports steps that run the linter or go test themselves.
func directCalls(file string, w *workflowFile) []string {
	var problems []string

	for _, id := range slices.Sorted(maps.Keys(w.Jobs)) {
		for i, step := range w.Jobs[id].Steps {
			if step.Run == "" {
				continue
			}

			for _, call := range calls(step.Run) {
				name := step.Name
				if name == "" {
					name = fmt.Sprintf("step %d", i+1)
				}

				problems = append(problems, fmt.Sprintf("%s: job %s, %s runs %s: run `go tool kit check`, which runs it with the kit's pinned configuration",
					file, id, name, call))
			}
		}
	}

	return problems
}

// calls returns the commands of a step's script that the entrypoint owns.
func calls(script string) []string {
	parsed, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(githubExpression.ReplaceAllString(script, "x")), "")
	if err != nil {
		// shellcheck, through actionlint, reports a script it cannot read.
		return nil
	}

	var found []string

	syntax.Walk(parsed, func(node syntax.Node) bool {
		call, ok := node.(*syntax.CallExpr)
		if !ok {
			return true
		}

		var words []string
		for _, w := range call.Args {
			words = append(words, w.Lit())
		}

		if command := owned(words); command != "" {
			found = append(found, command)
		}

		return true
	})

	return found
}

// owned names the command when words run one the entrypoint owns.
func owned(words []string) string {
	// Skip what only sets up the command: env, and go tool.
	for len(words) > 0 && (words[0] == "env" || strings.Contains(words[0], "=")) {
		words = words[1:]
	}

	if len(words) >= 2 && words[0] == "go" && words[1] == "tool" {
		words = words[2:]
	}

	switch {
	case len(words) == 0:
		return ""
	case path.Base(words[0]) == "golangci-lint":
		return "golangci-lint"
	case words[0] == "go" && len(words) > 1 && (words[1] == "test" || words[1] == "vet"):
		return "go " + words[1]
	}

	return ""
}
