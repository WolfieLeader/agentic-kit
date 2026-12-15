package githubactions

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v4"
)

// Section is the key of agentic-kit.yaml this kit reads.
const Section = "github-actions"

// Project is the github-actions section of a project's agentic-kit.yaml.
type Project struct {
	// RunnerLabels are the labels of the project's self-hosted runners, which
	// actionlint does not know by itself.
	RunnerLabels []string `yaml:"runner-labels"`
	// ConfigVariables are the names of the project's configuration
	// variables. When set, actionlint reports a vars.* name not in it.
	ConfigVariables []string `yaml:"config-variables"`
	// Exceptions are the findings the project accepts, each with its reason.
	Exceptions []Exception `yaml:"exceptions"`
}

// Exception lifts one rule in the files a pattern matches. It never lifts a
// rule everywhere: a project that needs that has a reason the kit should
// hear, and the rule's decision is where it goes.
type Exception struct {
	// Rule is a zizmor audit (artipacked), an actionlint check
	// (runner-label) or one of the kit's own (timeout-minutes).
	Rule string `yaml:"rule"`
	// Path is a pattern over the file's path, relative to the top of the
	// repository.
	Path string `yaml:"path"`
	// Why is the reason, as one sentence.
	Why string `yaml:"why"`

	path *regexp.Regexp
}

// ParseProject reads the github-actions section of agentic-kit.yaml, which
// may be missing or empty, and checks every exception in it against the kit.
func (k *Kit) ParseProject(data []byte) (*Project, error) {
	var top struct {
		Section *Project       `yaml:"github-actions"`
		Other   map[string]any `yaml:",inline"`
	}

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	if err := decoder.Decode(&top); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("agentic-kit.yaml: read the %s section: %w", Section, err)
	}

	p := cmp.Or(top.Section, &Project{})

	var problems []error

	for i := range p.Exceptions {
		e := &p.Exceptions[i]

		r, known := k.rule(e.Rule)

		var err error

		e.path, err = regexp.Compile(e.Path)

		switch {
		case !known || !r.On():
			err = fmt.Errorf("%q is no rule the GitHub Actions kit has on, so there is nothing to lift", e.Rule)
		case e.Path == "":
			err = errors.New("path is missing: an exception lifts a rule in the files a pattern names, never everywhere")
		case err != nil:
			err = fmt.Errorf("path: %w", err)
		case e.path.MatchString(""):
			err = fmt.Errorf("path %q matches every file: name the files the exception is for", e.Path)
		case !sentence(e.Why):
			err = errors.New("why must say, in a sentence, why the rule does not hold there")
		case slices.ContainsFunc(p.Exceptions[:i], func(o Exception) bool { return o.Rule == e.Rule && o.Path == e.Path }):
			err = errors.New("an exception before it lifts the same")
		}

		if err != nil {
			problems = append(problems, fmt.Errorf("%s exception %d: %w", Section, i+1, err))
		}
	}

	if err := errors.Join(problems...); err != nil {
		return nil, fmt.Errorf("agentic-kit.yaml:\n%w", err)
	}

	return p, nil
}

// sentence reports whether a reason is at least a few words that end like a
// sentence.
func sentence(why string) bool {
	why = strings.TrimSpace(why)

	return len(strings.Fields(why)) >= 3 && strings.IndexFunc(why, unicode.IsLetter) == 0 && strings.ContainsAny(why[len(why)-1:], ".!?")
}

// lift drops the findings of the rules the project's exceptions lift, and
// returns the rest with an error for each exception of those rules that
// lifted nothing: one left behind after its finding was fixed would lift the
// next one unseen. rules says which rules the findings come from, so an
// exception for another step's rule is left to that step.
func (p *Project) lift(findings []Finding, rules func(string) bool) ([]Finding, []error) {
	used := make([]bool, len(p.Exceptions))

	findings = slices.DeleteFunc(findings, func(f Finding) bool {
		lifted := false

		for i, e := range p.Exceptions {
			if e.Rule == f.Rule && e.path.MatchString(f.File) {
				used[i], lifted = true, true
			}
		}

		return lifted
	})

	var unused []error

	for i, e := range p.Exceptions {
		if !used[i] && rules(e.Rule) {
			unused = append(unused, fmt.Errorf("%s exception %d lifts nothing: no %s finding in a file that matches %q. Remove it", Section, i+1, e.Rule, e.Path))
		}
	}

	return findings, unused
}
