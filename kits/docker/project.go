package docker

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
)

// Finding is one thing a check reports in a file of the repository.
type Finding struct {
	// File is the file's path, relative to the top of the repository, with
	// forward slashes.
	File    string
	Line    int
	Rule    string
	Message string
}

func (f Finding) String() string {
	return fmt.Sprintf("%s:%d: %s: %s", f.File, f.Line, f.Rule, f.Message)
}

// Sort orders findings by file, line and rule, so that every run prints them
// in the same order.
func Sort(findings []Finding) {
	slices.SortFunc(findings, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Rule, b.Rule), cmp.Compare(a.Message, b.Message))
	})
}

// Project is the docker section of a project's agentic-kit.yaml.
type Project struct {
	// Exceptions are the findings the project accepts, each with its reason.
	Exceptions []Exception `yaml:"exceptions"`
	// Targets are the stages besides the last that a build deploys with
	// --target, where no Compose file names them as build.target.
	Targets []Target `yaml:"targets"`
}

// Target is a stage of a Dockerfile that a build deploys.
type Target struct {
	// Dockerfile is the file's path, relative to the top of the repository.
	Dockerfile string `yaml:"dockerfile"`
	// Stage is the stage's name.
	Stage string `yaml:"stage"`
}

// Exception lifts one rule in the files a pattern matches. It never lifts a
// rule everywhere: a project that needs that has a reason the kit should
// hear, and the rule's decision is where it goes.
type Exception struct {
	// Rule is a hadolint rule (DL3008), a ShellCheck code (SC2086), a
	// BuildKit check (UndefinedVar), one of the kit's own (final-user), or
	// the id of a vulnerability kit audit reports in an image (CVE-2026-1234).
	Rule string `yaml:"rule"`
	// Path is a pattern over the file's path, relative to the top of the
	// repository.
	Path string `yaml:"path"`
	// Why is the reason, as one sentence.
	Why string `yaml:"why"`

	path *regexp.Regexp
}

// ParseProject reads the docker section of agentic-kit.yaml, which may be
// missing or empty, and checks every exception in it against the kit.
func (k *Kit) ParseProject(data []byte, file string) (*Project, error) {
	var top struct {
		Docker *Project       `yaml:"docker"`
		Other  map[string]any `yaml:",inline"`
	}

	if err := decodeOne(data, file, &top); err != nil {
		return nil, err
	}

	p := cmp.Or(top.Docker, &Project{})

	var problems []error

	for i := range p.Exceptions {
		e := &p.Exceptions[i]

		var err error

		e.path, err = regexp.Compile(e.Path)

		switch {
		case !k.On(e.Rule) && !e.vulnerability():
			err = fmt.Errorf("%q is no rule the Docker kit has on, so there is nothing to lift", e.Rule)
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
			problems = append(problems, fmt.Errorf("docker exception %d: %w", i+1, err))
		}
	}

	for i, t := range p.Targets {
		if t.Dockerfile == "" || t.Stage == "" {
			problems = append(problems, fmt.Errorf("docker target %d: name the dockerfile and the stage", i+1))
		}

		if slices.Contains(p.Targets[:i], t) {
			problems = append(problems, fmt.Errorf("docker target %d: a target before it names the same", i+1))
		}
	}

	if err := errors.Join(problems...); err != nil {
		return nil, fmt.Errorf("%s:\n%w", file, err)
	}

	return p, nil
}

// vulnerability reports whether the exception lifts a vulnerability of an
// image, which kit audit reports, rather than a rule kit check runs.
func (e *Exception) vulnerability() bool { return vulnerabilityID.MatchString(e.Rule) }

// Lift drops the findings the project's exceptions lift, and returns the
// rest with an error for each exception that lifted nothing: one left behind
// after its finding was fixed would lift the next one unseen. kit check
// lifts with the exceptions for rules, kit audit with those for
// vulnerabilities, so each judges only its own.
func (p *Project) Lift(findings []Finding, vulnerabilities bool) ([]Finding, []error) {
	used := make([]bool, len(p.Exceptions))

	findings = slices.DeleteFunc(findings, func(f Finding) bool {
		lifted := false

		for i, e := range p.Exceptions {
			if e.vulnerability() == vulnerabilities && e.Rule == f.Rule && e.path.MatchString(f.File) {
				used[i], lifted = true, true
			}
		}

		return lifted
	})

	var unused []error

	for i, e := range p.Exceptions {
		if !used[i] && e.vulnerability() == vulnerabilities {
			unused = append(unused, fmt.Errorf("docker exception %d lifts nothing: no %s finding in a file that matches %q. Remove it", i+1, e.Rule, e.Path))
		}
	}

	return findings, unused
}
