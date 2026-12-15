package terraform

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
)

// Plugins returns, for each cloud ruleset the project turns on, the name of
// its binary and the path TFLint looks for it at in its plugin folder, from
// the version and source of the rendered configuration
// (plugin/discovery.go at v0.66.0).
func (k *Kit) Plugins(p *Project) map[string]string {
	plugins := map[string]string{}

	for _, r := range k.chosen(p) {
		if !r.Bundled {
			binary := "tflint-ruleset-" + r.Name
			plugins[binary] = path.Join(r.Source, r.Version, binary)
		}
	}

	return plugins
}

// Versions returns the lines tflint --version prints for the releases the
// kit pins.
func (k *Kit) Versions(p *Project) []string {
	lines := []string{"TFLint version " + k.TFLint}

	for _, r := range k.chosen(p) {
		version := r.Version
		if r.Bundled {
			version += "-bundled"
		}

		lines = append(lines, fmt.Sprintf("+ ruleset.%s (%s)", r.Name, version))
	}

	return lines
}

// ParseTFLint reads TFLint's JSON output of a run with --chdir dir from the
// folder of agentic-kit.yaml. Its paths are relative to that folder already.
func ParseTFLint(out []byte, dir string) ([]Finding, error) {
	var result struct {
		Issues []struct {
			Rule struct {
				Name string `json:"name"`
			} `json:"rule"`
			Message string    `json:"message"`
			Range   jsonRange `json:"range"`
		} `json:"issues"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}

	if err := json.Unmarshal(out, &result); err != nil {
		return nil, fmt.Errorf("read TFLint's output: %w\n%s", err, out)
	}

	if len(result.Errors) > 0 {
		messages := make([]string, len(result.Errors))
		for i, e := range result.Errors {
			messages[i] = e.Message
		}

		return nil, fmt.Errorf("TFLint failed in %s:\n%s", dir, strings.Join(messages, "\n"))
	}

	findings := make([]Finding, len(result.Issues))
	for i, issue := range result.Issues {
		findings[i] = Finding{issue.Rule.Name, path.Clean(issue.Range.Filename), issue.Range.Start.Line, issue.Message}
	}

	return findings, nil
}

type jsonRange struct {
	Filename string `json:"filename"`
	Start    struct {
		Line int `json:"line"`
	} `json:"start"`
}

// ParseValidate reads the engine's validate -json output for dir and returns
// each of its diagnostics, errors and warnings, as a finding of validate.
func ParseValidate(out []byte, dir string) ([]Finding, error) {
	var result struct {
		Diagnostics []struct {
			Severity string     `json:"severity"`
			Summary  string     `json:"summary"`
			Detail   string     `json:"detail"`
			Range    *jsonRange `json:"range"`
		} `json:"diagnostics"`
	}

	if err := json.Unmarshal(out, &result); err != nil {
		return nil, fmt.Errorf("read the output of validate: %w\n%s", err, out)
	}

	findings := make([]Finding, len(result.Diagnostics))

	for i, d := range result.Diagnostics {
		f := Finding{Name: "validate", File: dir, Line: 1, Message: d.Severity + ": " + d.Summary}
		if d.Detail != "" {
			f.Message += ": " + strings.Join(strings.Fields(d.Detail), " ")
		}

		if d.Range != nil {
			f.File, f.Line = path.Join(dir, d.Range.Filename), d.Range.Start.Line
		}

		findings[i] = f
	}

	return findings, nil
}

// Lift drops the findings the project's exceptions lift, and the findings of
// the rules that run in modules alone found in a root module. It fails with
// the findings that are left, and with the exceptions among those that name
// one of names that lifted nothing: a stale exception hides the next finding.
func (k *Kit) Lift(p *Project, findings []Finding, roots []string, names []string) error {
	used := make([]bool, len(p.Exceptions))

	var left []string

	slices.SortFunc(findings, func(a, b Finding) int { return strings.Compare(a.String(), b.String()) })

	for _, f := range slices.Compact(findings) {
		if k.ModuleOnly(f.Name) && slices.Contains(roots, path.Dir(f.File)) {
			continue
		}

		lifted := false

		for i := range p.Exceptions {
			if p.Exceptions[i].Lifts(f.Name, f.File, f.Message) {
				used[i], lifted = true, true
			}
		}

		if !lifted {
			left = append(left, f.String())
		}
	}

	for i, e := range p.Exceptions {
		if !used[i] && slices.Contains(names, e.Name()) {
			left = append(left, fmt.Sprintf("agentic-kit.yaml: the exception for %s (path %q, text %q) lifts nothing: remove it", e.Name(), e.Path, e.Text))
		}
	}

	if len(left) > 0 {
		return errors.New(strings.Join(left, "\n"))
	}

	return nil
}
