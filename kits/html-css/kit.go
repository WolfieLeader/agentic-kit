// Package htmlcss loads the HTML and CSS kit's decisions: the tools it pins,
// every stylelint and html-validate rule on or off with its reason, the layers
// a project combines, and the tools it refuses. It renders the configuration
// the tools read for a project.
package htmlcss

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// The kit's layers and the tools its rules files decide.
const (
	LayerBase     = "base"
	LayerTailwind = "tailwind"
	LayerLogical  = "logical"

	ToolStylelint    = "stylelint"
	ToolHTMLValidate = "html-validate"
)

//go:embed toolchain.yaml rules/*.yaml layers/*.yaml
var embedded embed.FS

// Kit is the whole HTML and CSS kit.
type Kit struct {
	Toolchain Toolchain
	// Rules maps a rules file's name to its decisions.
	Rules  map[string]*RuleSet
	Layers map[string]*Layer
}

// Toolchain is every npm tool the kit runs and every tool it refuses.
type Toolchain struct {
	Packages []Package `yaml:"packages"`
	Refused  []Refusal `yaml:"refused"`
}

// Package is one npm package pinned to an exact version.
type Package struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	Why     string `yaml:"why"`
	Source  string `yaml:"source"`
	// Layers that need it. Empty means every project; a package of a layer
	// the project does not use is refused.
	Layers []string `yaml:"layers"`
}

// Refusal is a tool the kit refuses: its files, its packages and the pick
// that replaces it.
type Refusal struct {
	Tool string `yaml:"tool"`
	// Files are globs; one without a slash matches a file's name in any folder.
	Files []string `yaml:"files"`
	// Packages are names; one ending in /* refuses its whole scope.
	Packages []string `yaml:"packages"`
	Use      string   `yaml:"use"`
	Why      string   `yaml:"why"`
	// Layers that refuse it. Empty means every project.
	Layers []string `yaml:"layers"`
}

// Message is what a project sees when it holds the refused tool.
func (r *Refusal) Message() string { return r.Tool + " is refused: use " + r.Use + ". " + r.Why }

// RuleSet is one rules file: every rule of one tool or plugin.
type RuleSet struct {
	Of    string           `yaml:"rules-of"`
	Tool  string           `yaml:"tool"`
	Rules map[string]*Rule `yaml:"rules"`
}

// Rule is the kit's ruling on one rule.
type Rule struct {
	// On names the layers that turn the rule on.
	On []string `yaml:"on"`
	// Off is the reason the rule stays off.
	Off    string `yaml:"off"`
	Why    string `yaml:"why"`
	Source string `yaml:"source"`
	// Primary is stylelint's primary option when it is not true.
	Primary *Option `yaml:"primary"`
	// Options form the rule's object option.
	Options map[string]Option `yaml:"options"`
}

// Option is one option value, with its reason.
type Option struct {
	Value any    `yaml:"value"`
	Why   string `yaml:"why"`
}

// Layer is one set of decisions a project combines with others.
type Layer struct {
	Name string `yaml:"layer"`
	Why  string `yaml:"why"`
	// Options add to the options of rules that are on: a list gains the
	// layer's values, a map its keys.
	Options map[string]map[string]Option `yaml:"options"`
	// Overrides change rule options for files that match.
	Overrides []Override `yaml:"overrides"`
}

// Override changes rule options in the files it names.
type Override struct {
	Files   []string                  `yaml:"files"`
	Why     string                    `yaml:"why"`
	Source  string                    `yaml:"source"`
	Options map[string]map[string]any `yaml:"options"`
}

// Built loads the kit the package was built with.
func Built() (*Kit, error) { return loadFrom(embedded) }

// Load reads the kit from a checkout of the repository.
func Load(repo fs.FS) (*Kit, error) {
	sub, err := fs.Sub(repo, "kits/html-css")
	if err != nil {
		return nil, err
	}

	return loadFrom(sub)
}

func loadFrom(folder fs.FS) (*Kit, error) {
	k := &Kit{Rules: map[string]*RuleSet{}, Layers: map[string]*Layer{}}

	if err := decode(folder, "toolchain.yaml", &k.Toolchain); err != nil {
		return nil, err
	}

	ruleFiles, err := fs.Glob(folder, "rules/*.yaml")
	if err != nil {
		return nil, err
	}

	for _, name := range ruleFiles {
		set := &RuleSet{}
		if err = decode(folder, name, set); err != nil {
			return nil, err
		}

		if want := strings.TrimSuffix(path.Base(name), ".yaml"); set.Of != want {
			return nil, fmt.Errorf("%s: rules-of is %q, want %q", name, set.Of, want)
		}

		k.Rules[set.Of] = set
	}

	layerFiles, err := fs.Glob(folder, "layers/*.yaml")
	if err != nil {
		return nil, err
	}

	for _, name := range layerFiles {
		layer := &Layer{}
		if err = decode(folder, name, layer); err != nil {
			return nil, err
		}

		if want := strings.TrimSuffix(path.Base(name), ".yaml"); layer.Name != want {
			return nil, fmt.Errorf("%s: layer is %q, want %q", name, layer.Name, want)
		}

		k.Layers[layer.Name] = layer
	}

	if err := k.check(); err != nil {
		return nil, err
	}

	return k, nil
}

func decode(folder fs.FS, name string, into any) error {
	data, err := fs.ReadFile(folder, name)
	if err != nil {
		return err
	}

	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	if err := dec.Decode(into); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s: %w", name, err)
	}

	return nil
}

// sentence reports whether s reads as one or more sentences: a capital, a
// digit or a code span first, a full stop last.
func sentence(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) < 10 || !strings.HasSuffix(s, ".") {
		return false
	}

	first := s[0]

	return first >= 'A' && first <= 'Z' || first == '`' || first >= '0' && first <= '9'
}

var (
	exactVersion = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.]+)?$`)
	sourceForm   = regexp.MustCompile(`^(https://\S+|[\w./@-]+:\d+(-\d+)?)$`)
)

func (k *Kit) check() error {
	var problems []error

	if _, ok := k.Layers[LayerBase]; !ok {
		problems = append(problems, errors.New("layers: no base layer"))
	}

	problems = append(problems, k.checkToolchain()...)

	tools := map[string]string{}

	for _, of := range slices.Sorted(maps.Keys(k.Rules)) {
		set := k.Rules[of]
		if set.Tool != ToolStylelint && set.Tool != ToolHTMLValidate {
			problems = append(problems, fmt.Errorf("rules/%s.yaml: tool is %q, want %s or %s", of, set.Tool, ToolStylelint, ToolHTMLValidate))
		}

		for _, name := range slices.Sorted(maps.Keys(set.Rules)) {
			// An exception names a rule without its tool, so no two tools
			// may share a rule name.
			if other, seen := tools[name]; seen && other != set.Tool {
				problems = append(problems, fmt.Errorf("%s: both %s and %s name this rule", name, other, set.Tool))
			}

			tools[name] = set.Tool

			for _, err := range k.checkRule(set.Rules[name]) {
				problems = append(problems, fmt.Errorf("%s/%s: %w", of, name, err))
			}
		}
	}

	for _, name := range slices.Sorted(maps.Keys(k.Layers)) {
		problems = append(problems, k.checkLayer(k.Layers[name])...)
	}

	return errors.Join(problems...)
}

func (k *Kit) checkToolchain() []error {
	var problems []error

	pinned := map[string]bool{}

	for _, p := range k.Toolchain.Packages {
		if pinned[p.Name] {
			problems = append(problems, fmt.Errorf("toolchain: %s is pinned twice", p.Name))
		}

		pinned[p.Name] = true

		if !exactVersion.MatchString(p.Version) {
			problems = append(problems, fmt.Errorf("toolchain: %s %q is not an exact version", p.Name, p.Version))
		}

		if !sentence(p.Why) || !sourceForm.MatchString(p.Source) {
			problems = append(problems, fmt.Errorf("toolchain: %s: give the reason as a sentence and a source", p.Name))
		}

		problems = append(problems, k.knownLayers("toolchain: "+p.Name, p.Layers)...)
	}

	for _, r := range k.Toolchain.Refused {
		if r.Tool == "" || r.Use == "" || !sentence(r.Why) {
			problems = append(problems, fmt.Errorf("refused %q: name the tool, what to use and why, as a sentence", r.Tool))
		}

		if len(r.Files) == 0 && len(r.Packages) == 0 {
			problems = append(problems, fmt.Errorf("refused %s: name its files or its packages", r.Tool))
		}

		for _, name := range r.Packages {
			if pinned[strings.TrimSuffix(name, "/*")] {
				problems = append(problems, fmt.Errorf("refused %s: %s is also pinned", r.Tool, name))
			}
		}

		problems = append(problems, k.knownLayers("refused "+r.Tool, r.Layers)...)
	}

	return problems
}

func (k *Kit) checkRule(r *Rule) []error {
	var problems []error

	switch {
	case len(r.On) > 0 && r.Off != "":
		problems = append(problems, errors.New("a rule is on or off, not both"))
	case len(r.On) == 0 && r.Off == "":
		problems = append(problems, errors.New("undecided: give on or off"))
	case r.Off != "":
		if !sentence(r.Off) {
			problems = append(problems, errors.New("give the reason it is off as a sentence"))
		}

		if r.Why != "" || r.Primary != nil || len(r.Options) > 0 {
			problems = append(problems, errors.New("a rule that is off has no why or options"))
		}
	default:
		if !sentence(r.Why) {
			problems = append(problems, errors.New("give the reason it is on as a sentence"))
		}

		problems = append(problems, k.knownLayers("on", r.On)...)
	}

	if r.Source != "" && !sourceForm.MatchString(r.Source) {
		problems = append(problems, fmt.Errorf("source %q is not a URL or file:line", r.Source))
	}

	if r.Primary != nil && !sentence(r.Primary.Why) {
		problems = append(problems, errors.New("primary option: give its reason as a sentence"))
	}

	for _, name := range slices.Sorted(maps.Keys(r.Options)) {
		if !sentence(r.Options[name].Why) {
			problems = append(problems, fmt.Errorf("option %s: give its reason as a sentence", name))
		}
	}

	return problems
}

func (k *Kit) checkLayer(l *Layer) []error {
	var problems []error

	where := "layer " + l.Name

	if !sentence(l.Why) {
		problems = append(problems, fmt.Errorf("%s: give the reason as a sentence", where))
	}

	for _, rule := range slices.Sorted(maps.Keys(l.Options)) {
		if k.rule(rule) == nil {
			problems = append(problems, fmt.Errorf("%s: no rule %s", where, rule))
		}

		for name, o := range l.Options[rule] {
			if !sentence(o.Why) {
				problems = append(problems, fmt.Errorf("%s: %s.%s: give its reason as a sentence", where, rule, name))
			}
		}
	}

	for _, o := range l.Overrides {
		if len(o.Files) == 0 || !sentence(o.Why) {
			problems = append(problems, fmt.Errorf("%s: an override names its files and its reason", where))
		}

		for rule := range o.Options {
			if k.rule(rule) == nil {
				problems = append(problems, fmt.Errorf("%s: override: no rule %s", where, rule))
			}
		}
	}

	return problems
}

func (k *Kit) knownLayers(where string, layers []string) []error {
	var problems []error

	for _, l := range layers {
		if _, ok := k.Layers[l]; !ok {
			problems = append(problems, fmt.Errorf("%s: no layer %q", where, l))
		}
	}

	return problems
}

// rule returns the kit's ruling on a rule of either tool, or nil.
func (k *Kit) rule(name string) *Rule {
	for _, set := range k.Rules {
		if r, ok := set.Rules[name]; ok {
			return r
		}
	}

	return nil
}

// ToolOf returns the tool a rule belongs to, or "".
func (k *Kit) ToolOf(name string) string {
	for _, set := range k.Rules {
		if _, ok := set.Rules[name]; ok {
			return set.Tool
		}
	}

	return ""
}

// applies reports whether something that names these layers holds for a
// project with the given ones. No layers means every project.
func applies(on, layers []string) bool {
	return len(on) == 0 || slices.ContainsFunc(on, func(l string) bool { return slices.Contains(layers, l) })
}

// Enabled returns the rules of a tool that are on for the layers, by name.
func (k *Kit) Enabled(tool string, layers []string) map[string]*Rule {
	on := map[string]*Rule{}

	for _, set := range k.Rules {
		if set.Tool != tool {
			continue
		}

		for name, r := range set.Rules {
			if len(r.On) > 0 && applies(r.On, layers) {
				on[name] = r
			}
		}
	}

	return on
}

// RefusedPackage returns why a project with these layers may not depend on a
// package, or "": a refused tool's package, or the package of a layer the
// project does not use.
func (k *Kit) RefusedPackage(layers []string, name string) string {
	for i := range k.Toolchain.Refused {
		r := &k.Toolchain.Refused[i]
		if applies(r.Layers, layers) && slices.ContainsFunc(r.Packages, func(n string) bool {
			return n == name || strings.HasSuffix(n, "/*") && strings.HasPrefix(name, strings.TrimSuffix(n, "*"))
		}) {
			return r.Message()
		}
	}

	for _, p := range k.Toolchain.Packages {
		if p.Name == name && !applies(p.Layers, layers) {
			return fmt.Sprintf("%s belongs to the %s layer: turn it on in the html-css section of %s", name, strings.Join(p.Layers, " or "), ProjectFile)
		}
	}

	return ""
}
