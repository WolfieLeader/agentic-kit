package htmlcss

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"
)

// ProjectFile is where a project says how it uses the kits, and Section is
// this kit's key in it.
const (
	ProjectFile = "agentic-kit.yaml"
	Section     = "html-css"
)

// Project is the html-css section of a project's agentic-kit.yaml.
type Project struct {
	// Baseline is the browser target: widely, newly, or a year such as 2024.
	Baseline Baseline `yaml:"baseline"`
	// Logical turns on the logical layer: the project ships right-to-left
	// or vertical text.
	Logical bool `yaml:"logical"`
	// Tailwind is the stylesheet that imports Tailwind CSS 4, from the
	// project root. Naming it turns on the tailwind layer.
	Tailwind string `yaml:"tailwind"`
	// Templates are globs of HTML files a template engine renders before a
	// browser sees them: html-validate skips them.
	Templates []string `yaml:"templates"`
	// Generated are globs of files a tool writes: every tool skips them.
	Generated []string `yaml:"generated"`
	// Exceptions lift a rule in named files, each with a reason.
	Exceptions []Exception `yaml:"exceptions"`
}

// Baseline is a Baseline target as stylelint-plugin-use-baseline takes it.
type Baseline struct{ value any }

// UnmarshalYAML accepts widely, newly, or a year.
func (b *Baseline) UnmarshalYAML(node *yaml.Node) error {
	if node.Value == "widely" || node.Value == "newly" {
		b.value = node.Value

		return nil
	}

	year, err := strconv.Atoi(node.Value)
	if err != nil || year < 2015 || year > 2100 {
		return fmt.Errorf("line %d: baseline is %q: give widely, newly, or a year such as 2024", node.Line, node.Value)
	}

	b.value = year

	return nil
}

// Value is the target as the plugin's `available` option takes it.
func (b Baseline) Value() any { return b.value }

// Exception lifts one rule in the files it names.
type Exception struct {
	// Rule is a stylelint or html-validate rule name, such as require-sri.
	Rule  string   `yaml:"rule"`
	Files []string `yaml:"files"`
	Why   string   `yaml:"why"`
}

// ParseProject reads the html-css section of a project file. Sections for
// other kits are ignored; every field inside this one is checked.
func ParseProject(data []byte) (*Project, error) {
	var file struct {
		Section *Project       `yaml:"html-css"`
		Other   map[string]any `yaml:",inline"`
	}

	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	if err := dec.Decode(&file); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w", ProjectFile, err)
	}

	if file.Section == nil {
		return nil, fmt.Errorf("%s: no %s section. Write one, for example:\n\n%s:\n  baseline: widely", ProjectFile, Section, Section)
	}

	if file.Section.Baseline.value == nil {
		return nil, fmt.Errorf("%s: %s.baseline is missing: give widely, newly, or a year such as 2024", ProjectFile, Section)
	}

	return file.Section, nil
}

// LayersOf returns the project's layers, base first, and checks its
// exceptions against them.
func (k *Kit) LayersOf(p *Project) ([]string, error) {
	layers := []string{LayerBase}

	if p.Tailwind != "" {
		layers = append(layers, LayerTailwind)
	}

	if p.Logical {
		layers = append(layers, LayerLogical)
	}

	var problems []error

	if p.Tailwind != "" && (path.IsAbs(p.Tailwind) || strings.HasPrefix(path.Clean(p.Tailwind), "..") || path.Ext(p.Tailwind) != ".css") {
		problems = append(problems, fmt.Errorf("%s: %s.tailwind is %q: name the project's .css file that imports tailwindcss, from the project root", ProjectFile, Section, p.Tailwind))
	}

	for _, g := range slices.Concat(p.Templates, p.Generated) {
		if _, err := globPattern(g); err != nil {
			problems = append(problems, fmt.Errorf("%s: %s: %w", ProjectFile, Section, err))
		}
	}

	for i := range p.Exceptions {
		problems = append(problems, k.checkException(&p.Exceptions[i], fmt.Sprintf("%s: %s exception %d", ProjectFile, Section, i+1), layers)...)
	}

	return layers, errors.Join(problems...)
}

// checkException checks that an exception lifts a rule that is on, in files
// it names, for a reason.
func (k *Kit) checkException(e *Exception, where string, layers []string) []error {
	var problems []error

	for _, g := range e.Files {
		if _, err := globPattern(g); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", where, err))
		}
	}

	if len(e.Files) == 0 || slices.ContainsFunc(e.Files, func(f string) bool { return f == "**" || f == "**/*" || f == "*" }) {
		problems = append(problems, fmt.Errorf("%s: name the files it holds in; a project does not lift a rule everywhere", where))
	}

	if !sentence(e.Why) {
		problems = append(problems, fmt.Errorf("%s: give the reason as a sentence", where))
	}

	if tool := k.ToolOf(e.Rule); tool == "" || k.Enabled(tool, layers)[e.Rule] == nil {
		problems = append(problems, fmt.Errorf("%s: %q is not a rule that is on for this project", where, e.Rule))
	}

	return problems
}
