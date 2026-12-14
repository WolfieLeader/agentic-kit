package main

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
)

// zizmorAudits are the audits the kit keeps beyond zizmor's regular persona,
// which leaves each of these findings out:
//   - artipacked: an explicit persist-credentials: true;
//   - excessive-permissions: a write permission granted to the whole workflow;
//   - secrets-outside-env: a secret read by a job that names no environment;
//   - template-injection: any ${{ }} expansion in a run script, even one no
//     attacker sets, such as ${{ matrix.go }}: a value goes through env:, so
//     that the form an attacker can use never looks normal to an agent that
//     copies it;
//   - unpinned-images: a container image pinned by tag, not by digest.
//
// The auditor persona's other findings stay off: anonymous-definition,
// concurrency-limits and undocumented-permissions are style, misfeature is
// noisy by zizmor's own account, self-hosted-runner is a project's choice, and
// stale-action-refs needs the network (docs.zizmor.sh/audits). So does
// ref-version-mismatch in zizmor 1.33.1: offline, it reports neither a missing
// nor a wrong version comment, at any persona.
var zizmorAudits = []string{
	"artipacked", "excessive-permissions", "secrets-outside-env", "template-injection", "unpinned-images",
}

// zizmorFinding is the part of a finding in zizmor's JSON output the kit
// reports.
type zizmorFinding struct {
	Ident          string `json:"ident"`
	Desc           string `json:"desc"`
	Determinations struct {
		Persona string `json:"persona"`
	} `json:"determinations"`
	Locations []struct {
		Symbolic struct {
			Key struct {
				Local struct {
					Path string `json:"verbatim_path"`
				} `json:"Local"`
			} `json:"key"`
			Annotation string `json:"annotation"`
			Kind       string `json:"kind"`
		} `json:"symbolic"`
		Concrete struct {
			Location struct {
				Start struct {
					Row    int `json:"row"`
					Column int `json:"column"`
				} `json:"start_point"`
			} `json:"location"`
		} `json:"concrete"`
	} `json:"locations"`
}

// workflowAudit runs zizmor over the workflows, composite actions and
// Dependabot configuration with every audit on, and reports the regular
// findings and the ones zizmorAudits keeps.
func (c *checker) workflowAudit(ctx context.Context) error {
	files := c.matched(zizmorInput)
	if len(files) == 0 {
		return inapplicable("the repository has no workflow, GitHub action or Dependabot configuration")
	}

	args := []string{"--offline", "--strict-collection", "--no-progress", "--color", "never", "--persona", "auditor", "--format", "json"}
	for _, file := range files {
		// A file called --version is a file.
		args = append(args, "./"+file)
	}

	stdout, stderr, err := command(ctx, c.repo, "", "zizmor", args...)
	judged := c.judgeLines(files, zizmorIgnore)

	// 11 to 14: findings, by the highest severity (docs.zizmor.sh/usage).
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() < 11 || exit.ExitCode() > 14) {
		return errors.Join(judged, fmt.Errorf("zizmor: %w\n%s", err, strings.TrimSpace(stderr)))
	}

	var found []zizmorFinding
	if err = json.Unmarshal([]byte(stdout), &found); err != nil {
		return errors.Join(judged, fmt.Errorf("read zizmor's findings: %w", err))
	}

	return errors.Join(judged, zizmorProblems(found))
}

// zizmorProblems reports each finding the kit keeps at its primary location,
// in the order of the files' lines.
func zizmorProblems(found []zizmorFinding) error {
	type problem struct {
		path        string
		row, column int
		text        string
	}

	var problems []problem

	for _, finding := range found {
		if len(finding.Locations) == 0 ||
			(finding.Determinations.Persona != "Regular" && !slices.Contains(zizmorAudits, finding.Ident)) {
			continue
		}

		at := finding.Locations[0]

		for _, location := range finding.Locations {
			if location.Symbolic.Kind == "Primary" {
				at = location

				break
			}
		}

		path := strings.TrimPrefix(at.Symbolic.Key.Local.Path, "./")
		row, column := at.Concrete.Location.Start.Row+1, at.Concrete.Location.Start.Column+1
		problems = append(problems, problem{path, row, column, fmt.Sprintf("%s:%d:%d: %s: %s (%s)",
			path, row, column, finding.Ident, at.Symbolic.Annotation, finding.Desc)})
	}

	if len(problems) == 0 {
		return nil
	}

	slices.SortFunc(problems, func(a, b problem) int {
		return cmp.Or(cmp.Compare(a.path, b.path), cmp.Compare(a.row, b.row), cmp.Compare(a.column, b.column), cmp.Compare(a.text, b.text))
	})

	lines := make([]string, 0, len(problems))
	for _, p := range problems {
		lines = append(lines, p.text)
	}

	return errors.New(strings.Join(slices.Compact(lines), "\n"))
}
