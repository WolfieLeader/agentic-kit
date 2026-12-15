package kubernetes

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Project is the kubernetes section of a project's agentic-kit.yaml: how its
// charts render, which files that look like manifests are not, and the
// findings it accepts.
type Project struct {
	// Charts names how a chart renders. A chart not listed renders once, with
	// its own values.yaml.
	Charts []Chart `yaml:"charts"`
	// Skip lists files that hold apiVersion and kind but are no Kubernetes
	// object, such as a kind cluster's configuration.
	Skip []Skip `yaml:"skip"`
	// Exceptions are the findings the project accepts, each with its reason.
	Exceptions []Exception `yaml:"exceptions"`
}

// Chart says how one chart renders.
type Chart struct {
	// Path is the chart's folder, relative to the top of the repository.
	Path string `yaml:"path"`
	// Values are files, relative to the top of the repository, each of which
	// is one way the chart is installed. The chart renders once per file, on
	// top of its own values.yaml; without any it renders once with that alone.
	Values []string `yaml:"values"`
	// Release is the release name the chart renders with; the chart's name
	// when empty.
	Release string `yaml:"release"`
	// Namespace is the namespace the chart renders into; Helm's default when
	// empty.
	Namespace string `yaml:"namespace"`
}

// Skip names files that are not Kubernetes objects.
type Skip struct {
	// Path is a pattern over the path, relative to the top of the repository.
	Path string `yaml:"path"`
	Why  string `yaml:"why"`
}

// Exception lifts the findings of one check on one object or in one path.
type Exception struct {
	// Check is the name a finding carries: a kube-linter check, a Pod
	// Security check as pod-security/<id>, or one of the kit's own.
	Check string `yaml:"check"`
	// Object is Kind/name, or Kind/namespace/name, as findings print it.
	Object string `yaml:"object"`
	// Path is a pattern over the path a finding names.
	Path string `yaml:"path"`
	Why  string `yaml:"why"`
}

// refused are the checks no exception lifts: a suppression is refused
// outright, since its exception would be the suppression itself.
var refused = []string{"suppression"}

// objectID is the form findings print an object in.
var objectID = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*/([a-z0-9]([-a-z0-9.]*[a-z0-9])?/)?[a-z0-9:]([-a-z0-9.:]*[a-z0-9])?$`)

// ParseProject reads a project file. Sections of other kits are left to them;
// every field of the kubernetes section is checked. A file without the
// section is a project with nothing to say.
func ParseProject(data []byte) (*Project, error) {
	var file struct {
		Kubernetes *Project       `yaml:"kubernetes"`
		Other      map[string]any `yaml:",inline"`
	}

	if err := decodeOne(data, "agentic-kit.yaml", &file); err != nil {
		return nil, err
	}

	if file.Kubernetes == nil {
		return &Project{}, nil
	}

	return file.Kubernetes, nil
}

// Validate refuses a section that names nothing the kit reports, has no
// reason, or lifts a whole check.
func (p *Project) Validate(k *Kit) error {
	var problems []error

	for i, c := range p.Charts {
		if c.Path == "" {
			problems = append(problems, fmt.Errorf("charts %d: path is required", i+1))
		}

		if first := slices.IndexFunc(p.Charts, func(o Chart) bool { return o.Path == c.Path }); first < i {
			problems = append(problems, fmt.Errorf("charts %d: %s is listed in charts %d already", i+1, c.Path, first+1))
		}
	}

	for i, s := range p.Skip {
		if _, err := regexp.Compile(s.Path); err != nil || s.Path == "" {
			problems = append(problems, fmt.Errorf("skip %d: path %q is not a pattern", i+1, s.Path))
		}

		if strings.TrimSpace(s.Why) == "" {
			problems = append(problems, fmt.Errorf("skip %d: why is required", i+1))
		}
	}

	checks := k.Checks()

	for i := range p.Exceptions {
		problems = append(problems, p.validateException(i, checks)...)
	}

	if err := errors.Join(problems...); err != nil {
		return fmt.Errorf("agentic-kit.yaml, kubernetes:\n%w", err)
	}

	return nil
}

func (p *Project) validateException(i int, checks []string) []error {
	e := p.Exceptions[i]
	at := fmt.Sprintf("exception %d", i+1)

	var problems []error

	switch {
	case slices.Contains(refused, e.Check):
		problems = append(problems, fmt.Errorf("%s: %s cannot be excepted: remove the suppression and write the exception here", at, e.Check))
	case !slices.Contains(checks, e.Check):
		problems = append(problems, fmt.Errorf("%s: check %q is not on in the kit; the checks are: %s", at, e.Check, strings.Join(checks, ", ")))
	}

	if e.Object == "" && e.Path == "" {
		problems = append(problems, fmt.Errorf("%s: name an object, a path or both: an exception does not lift a whole check", at))
	}

	if e.Object != "" && !objectID.MatchString(e.Object) {
		problems = append(problems, fmt.Errorf("%s: object %q is not Kind/name or Kind/namespace/name", at, e.Object))
	}

	if e.Path != "" {
		if re, err := regexp.Compile(e.Path); err != nil {
			problems = append(problems, fmt.Errorf("%s: path %q is not a pattern: %w", at, e.Path, err))
		} else if re.MatchString("") {
			problems = append(problems, fmt.Errorf("%s: path %q matches every path", at, e.Path))
		}
	}

	if strings.TrimSpace(e.Why) == "" {
		problems = append(problems, fmt.Errorf("%s: why is required", at))
	}

	if first := slices.IndexFunc(p.Exceptions, func(o Exception) bool {
		return o.Check == e.Check && o.Object == e.Object && o.Path == e.Path
	}); first < i {
		problems = append(problems, fmt.Errorf("%s lifts what exception %d lifts", at, first+1))
	}

	return problems
}

// skipped reports whether the project names the file as no Kubernetes object.
func (p *Project) skipped(path string) bool {
	return slices.ContainsFunc(p.Skip, func(s Skip) bool {
		re, err := regexp.Compile(s.Path)

		return err == nil && re.MatchString(path)
	})
}

// lifts reports whether the exception covers the finding.
func (e *Exception) lifts(f *Finding) bool {
	if e.Check != f.Check {
		return false
	}

	if e.Object != "" && e.Object != f.Object {
		return false
	}

	if e.Path != "" {
		re, err := regexp.Compile(e.Path)
		if err != nil || !re.MatchString(f.Path) {
			return false
		}
	}

	return true
}
