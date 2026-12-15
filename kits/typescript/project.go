package typescript

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// ProjectFile is where a project says how it uses the kits.
const ProjectFile = "agentic-kit.yaml"

// Project is the typescript section of a project's agentic-kit.yaml: one
// layer per axis, and the exceptions it takes.
type Project struct {
	Runtime   string `yaml:"runtime"`
	UI        string `yaml:"ui"`
	Framework string `yaml:"framework"`
	Style     string `yaml:"style"`
	Role      string `yaml:"role"`
	// Exceptions lift a rule or a ban in named files, each with a reason.
	Exceptions []Exception `yaml:"exceptions"`
	// Generated are globs of generated files: oxlint and oxfmt skip them.
	Generated []string `yaml:"generated"`
}

// Exception lifts one rule, or one import ban, in the files it names.
type Exception struct {
	// Rule is plugin/rule, as oxlint names it: typescript/no-explicit-any.
	Rule string `yaml:"rule"`
	// Import is a banned module specifier the files may import.
	Import string `yaml:"import"`
	// Files are globs from the project root. An exception names files: a
	// project does not turn a rule off everywhere.
	Files []string `yaml:"files"`
	Why   string   `yaml:"why"`
}

// ParseProject reads the typescript section of a project file. Sections for
// other kits are ignored; every field inside this one is checked.
func ParseProject(data []byte) (*Project, error) {
	var file struct {
		TypeScript *Project       `yaml:"typescript"`
		Other      map[string]any `yaml:",inline"`
	}

	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	if err := dec.Decode(&file); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w", ProjectFile, err)
	}

	if file.TypeScript == nil {
		return nil, fmt.Errorf("%s: no typescript section. Write one, for example:\n\ntypescript:\n  runtime: node\n  style: effect\n  role: service", ProjectFile)
	}

	return file.TypeScript, nil
}

// choice returns the layer the project picked on an axis.
func (p *Project) choice(axis string) string {
	switch axis {
	case "runtime":
		return p.Runtime
	case "ui":
		return p.UI
	case "framework":
		return p.Framework
	case "style":
		return p.Style
	case "role":
		return p.Role
	}

	return ""
}

// LayersOf returns the project's layers in the order they apply: base, then
// one per axis it chose.
func (k *Kit) LayersOf(p *Project) ([]string, error) {
	var problems []error

	layers := []string{LayerBase}

	for _, axis := range Axes() {
		name := p.choice(axis)
		if name == "" {
			if axis == "style" || axis == "role" {
				problems = append(problems, fmt.Errorf("%s: choose a %s: %s", ProjectFile, axis, strings.Join(k.onAxis(axis), ", ")))
			}

			continue
		}

		layer, ok := k.Layers[name]
		if !ok || layer.Axis != axis {
			problems = append(problems, fmt.Errorf("%s: %s is %q, want one of %s", ProjectFile, axis, name, strings.Join(k.onAxis(axis), ", ")))

			continue
		}

		layers = append(layers, name)
	}

	for _, name := range layers {
		for _, need := range k.Layers[name].Needs {
			if !slices.Contains(layers, need) && !k.satisfies(layers, need) {
				problems = append(problems, fmt.Errorf("%s: layer %s needs %s", ProjectFile, name, need))
			}
		}
	}

	problems = append(problems, k.checkExceptions(p, layers)...)

	return layers, errors.Join(problems...)
}

// satisfies reports whether the layers hold one on the axis a need names:
// a need of "runtime" is met by any runtime layer.
func (k *Kit) satisfies(layers []string, need string) bool {
	return slices.ContainsFunc(layers, func(l string) bool { return k.Layers[l].Axis == need })
}

func (k *Kit) onAxis(axis string) []string {
	var names []string

	for name, l := range k.Layers {
		if l.Axis == axis {
			names = append(names, name)
		}
	}

	slices.Sort(names)

	return names
}

func (k *Kit) checkExceptions(p *Project, layers []string) []error {
	var problems []error

	for i, e := range p.Exceptions {
		where := fmt.Sprintf("%s: exception %d", ProjectFile, i+1)

		if (e.Rule == "") == (e.Import == "") {
			problems = append(problems, fmt.Errorf("%s: name one rule or one import", where))
		}

		if len(e.Files) == 0 || slices.ContainsFunc(e.Files, func(f string) bool { return f == "**" || f == "**/*" || f == "*" }) {
			problems = append(problems, fmt.Errorf("%s: name the files it holds in; a project does not lift a rule everywhere", where))
		}

		if !sentence(e.Why) {
			problems = append(problems, fmt.Errorf("%s: give the reason as a sentence", where))
		}

		if e.Rule != "" {
			if _, on := k.enabled(layers)[e.Rule]; !on {
				problems = append(problems, fmt.Errorf("%s: %s is not on for this project", where, e.Rule))
			}

			if slices.Contains(k.locked(), e.Rule) {
				problems = append(problems, fmt.Errorf("%s: %s enforces the kit's bans and picks; lift one import instead", where, e.Rule))
			}
		}

		if e.Import != "" && !k.banned(layers, e.Import) {
			problems = append(problems, fmt.Errorf("%s: %s is not banned for this project", where, e.Import))
		}
	}

	return problems
}

// locked are the rules that carry the bans and picks: an exception lifts
// one import, never the rule.
func (k *Kit) locked() []string {
	return []string{"eslint/no-restricted-imports", "eslint/no-restricted-globals", "eslint/no-restricted-properties"}
}
