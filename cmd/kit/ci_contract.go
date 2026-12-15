package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/harness"
)

// ciContract checks that a pull request which changes a file that decides
// what checks the code carries the critical label, so the owner reads it.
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

	critical := criticalChanges(strings.Split(strings.TrimRight(changed, "\x00"), "\x00"), own.CriticalPaths())
	labeled := slices.ContainsFunc(pr.Labels, func(l ciLabel) bool { return l.Name == harness.CriticalLabel })

	if len(critical) > 0 && !labeled {
		return fmt.Errorf("this pull request changes what checks the code, so it needs the %q label, which the owner adds after reading it:\n  %s",
			harness.CriticalLabel, strings.Join(critical, "\n  "))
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
