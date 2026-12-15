package main

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/url"
	"path"

	"github.com/WolfieLeader/agentic-kit/harness"
)

// actionsApp is the GitHub Actions app: a status counts only when it posted
// it, as the branch rules require.
const actionsApp = 15368

// ciBase fails a pull request stacked on another branch until the exact
// commit it is stacked on carries a passing kit check. Without it, a stack
// merges into the default branch on the strength of a base nobody checked.
func ciBase(ctx context.Context, run *ciRun, out io.Writer) error {
	if !run.pullRequest() {
		return say(out, "not a pull request: no base to trust\n")
	}

	pr := run.event.PullRequest
	if pr.Base.Ref == run.event.Repository.DefaultBranch {
		return say(out, "the base is %s, which the branch rules guard\n", pr.Base.Ref)
	}

	query := url.Values{"check_name": {harness.CheckJob}, "per_page": {"100"}}
	endpoint := path.Join("repos", run.repo, "commits", pr.Base.SHA, "check-runs") + "?" + query.Encode()

	data, err := run.api(ctx, endpoint)
	if err != nil {
		return err
	}

	// docs.github.com/en/rest/checks/runs#list-check-runs-for-a-git-reference
	var checks struct {
		Runs []struct {
			Conclusion string `json:"conclusion"`
			App        struct {
				ID int `json:"id"`
			} `json:"app"`
		} `json:"check_runs"`
	}

	if err = json.Unmarshal(data, &checks, json.RejectUnknownMembers(false)); err != nil {
		return fmt.Errorf("parse the check runs: %w", err)
	}

	for _, c := range checks.Runs {
		if c.App.ID == actionsApp && c.Conclusion == "success" {
			return say(out, "base %s at %s passed %s\n", pr.Base.Ref, pr.Base.SHA, harness.CheckJob)
		}
	}

	return fmt.Errorf("this pull request is stacked on %s, and its commit %s has no passing %s: "+
		"wait for the base's check to pass, or fix it, then run this check again", pr.Base.Ref, pr.Base.SHA, harness.CheckJob)
}
