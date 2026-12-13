package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// zizmorAudits are the audits the kit keeps beyond zizmor's regular persona,
// which leaves each of these findings out:
//   - artipacked: an explicit persist-credentials: true;
//   - excessive-permissions: a write permission granted to the whole workflow;
//   - ref-version-mismatch: a pinned action with no version comment;
//   - secrets-outside-env: a secret read by a job that names no environment;
//   - template-injection: any ${{ }} expansion in a run script;
//   - unpinned-images: a container image pinned by tag, not by digest.
//
// The auditor persona's other findings stay off: anonymous-definition,
// concurrency-limits and undocumented-permissions are style, misfeature is
// noisy by zizmor's own account, self-hosted-runner is a project's choice, and
// stale-action-refs needs the network (docs.zizmor.sh/audits).
var zizmorAudits = []string{
	"artipacked", "excessive-permissions", "ref-version-mismatch", "secrets-outside-env", "template-injection", "unpinned-images",
}

// zizmorFinding is the part of a finding in zizmor's JSON output the kit
// reports.
type zizmorFinding struct {
	Ident          string `json:"ident"`
	Desc           string `json:"desc"`
	Ignored        bool   `json:"ignored"`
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

	var found []zizmorFinding
	if decodeErr := json.Unmarshal([]byte(stdout), &found); decodeErr != nil || (err != nil && len(found) == 0) {
		said := strings.TrimSpace(stderr)
		if said == "" && decodeErr != nil {
			said = decodeErr.Error()
		}

		return errors.Join(c.judgeLines(files, zizmorIgnore), fmt.Errorf("zizmor: %w\n%s", errors.Join(err, decodeErr), said))
	}

	return errors.Join(c.judgeLines(files, zizmorIgnore), zizmorProblems(found))
}

// zizmorProblems reports each finding the kit keeps at its primary location.
func zizmorProblems(found []zizmorFinding) error {
	var problems []string

	for _, finding := range found {
		if finding.Ignored || len(finding.Locations) == 0 ||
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

		problems = append(problems, fmt.Sprintf("%s:%d:%d: %s: %s (%s)",
			strings.TrimPrefix(at.Symbolic.Key.Local.Path, "./"), at.Concrete.Location.Start.Row+1, at.Concrete.Location.Start.Column+1,
			finding.Ident, at.Symbolic.Annotation, finding.Desc))
	}

	if len(problems) == 0 {
		return nil
	}

	slices.Sort(problems)

	return errors.New(strings.Join(slices.Compact(problems), "\n"))
}
