package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/harness"
)

// issueLine is the line a pull request into the default branch carries: the
// issue it closes, or why there is none.
var issueLine = regexp.MustCompile(`(?m)^(Closes #[0-9]+|No issue: \S.*?)\s*$`)

// ciContract checks what a pull request must say about itself. A change to
// a file that decides what checks the code needs the critical label, so the
// owner reads it. A pull request into the default branch names the issue it
// closes, or says why there is none.
func ciContract(ctx context.Context, run *ciRun, out io.Writer) error {
	if !run.pullRequest() {
		return say(out, "not a pull request: no contract to check\n")
	}

	pr := run.event.PullRequest

	root, err := os.OpenRoot(run.dir)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	data, _, err := projectFile(root)
	if err = errors.Join(err, root.Close()); err != nil {
		return err
	}

	own, err := harness.ParseSection(data)
	if err != nil {
		return err
	}

	// Three dots: what the pull request changes since it left its base.
	changed, said, err := execute(ctx, run.dir, "", nil, "git", "diff", "--name-only", "-z", "--no-renames", pr.Base.SHA+"...HEAD")
	if err != nil {
		return fmt.Errorf("list the changed files: %w: %s", err, said)
	}

	var problems []error

	critical := criticalChanges(strings.Split(strings.TrimRight(changed, "\x00"), "\x00"), own.CriticalPaths())
	labeled := slices.ContainsFunc(pr.Labels, func(l ciLabel) bool { return l.Name == harness.CriticalLabel })

	if len(critical) > 0 && !labeled {
		problems = append(problems, fmt.Errorf("this pull request changes what checks the code, so it needs the %q label, which the owner adds after reading it:\n  %s",
			harness.CriticalLabel, strings.Join(critical, "\n  ")))
	}

	if pr.Base.Ref == run.event.Repository.DefaultBranch && !issueLine.MatchString(pr.Body) {
		problems = append(problems, fmt.Errorf("a pull request into %s has a line `Closes #<issue>`, or `No issue: <why>`", pr.Base.Ref))
	}

	if err = errors.Join(problems...); err != nil {
		return err
	}

	return say(out, "the pull request's contract holds\n")
}

// criticalChanges returns the changed files that match a critical pattern.
func criticalChanges(changed, patterns []string) []string {
	var critical []string

	for _, file := range changed {
		if slices.ContainsFunc(patterns, func(p string) bool { return harness.Match(p, file) }) {
			critical = append(critical, file)
		}
	}

	return critical
}
