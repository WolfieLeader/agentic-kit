package main

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"
)

// checkWorkflow is the workflow whose passing runs a tree is looked up in.
const checkWorkflow = "kit.yml"

// ciTree looks for a passing run of the kit's workflow on a commit with the
// same git tree as the one checked out, and sets the step output checked to
// true when there is one: the same files passed the same checks, so the run
// posts its status without running them again. A rebase that changes no
// file, or a merge of a branch that was up to date, keeps the tree.
func ciTree(ctx context.Context, run *ciRun, out io.Writer) error {
	tree, said, err := execute(ctx, run.dir, "", nil, "git", "rev-parse", "HEAD^{tree}")
	if err != nil {
		return fmt.Errorf("read the tree: %w: %s", err, said)
	}

	tree = strings.TrimSpace(tree)

	query := url.Values{"status": {"success"}, "per_page": {"100"}}
	endpoint := path.Join("repos", run.repo, "actions/workflows", checkWorkflow, "runs") + "?" + query.Encode()

	data, err := run.api(ctx, endpoint)
	if err != nil {
		return err
	}

	// docs.github.com/en/rest/actions/workflow-runs#list-workflow-runs-for-a-workflow
	var runs struct {
		Runs []struct {
			URL    string `json:"html_url"`
			Commit struct {
				Tree string `json:"tree_id"`
			} `json:"head_commit"`
		} `json:"workflow_runs"`
	}

	if err = json.Unmarshal(data, &runs, json.RejectUnknownMembers(false)); err != nil {
		return fmt.Errorf("parse the workflow runs: %w", err)
	}

	for _, r := range runs.Runs {
		if r.Commit.Tree == tree {
			if err = say(out, "tree %s passed in %s: the checks are not run again\n", tree, r.URL); err != nil {
				return err
			}

			return run.setOutput("checked", "true")
		}
	}

	if err = say(out, "no passing run checked tree %s: the checks run\n", tree); err != nil {
		return err
	}

	return run.setOutput("checked", "false")
}
