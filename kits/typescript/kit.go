// Package typescript loads the TypeScript kit's decisions: the tools it pins,
// every oxlint rule on or off with its reason, the layers a project combines
// and the picks it enforces. It renders the configuration files the tools
// read for a project's layers.
package typescript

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

const (
	// LayerBase is the layer every project gets.
	LayerBase = "base"

	// ToolOxlint, ToolEffect and ToolKit name the tools whose rules a rules
	// file decides. ToolKit is the kit's own oxlint plugin, oxlint-plugin.mjs.
	ToolOxlint = "oxlint"
	ToolEffect = "@effect/tsgo"
	ToolKit    = "kit"
)

// embedded holds the kit's own source files, so a command built from this
// package carries the kit it was built with.
//
//go:embed toolchain.yaml picks.yaml local-time.d.ts oxlint-plugin.mjs rules/*.yaml layers/*.yaml
var embedded embed.FS

// Axes are the choices a project makes, in the order their layers apply. A
// later layer may tighten an earlier one.
func Axes() []string { return []string{"runtime", "ui", "framework", "style", "role"} }

// Kit is the whole TypeScript kit.
type Kit struct {
	Toolchain Toolchain
	Picks     []Pick
	// Rules maps a rules file's plugin name to its decisions.
	Rules  map[string]*RuleSet
	Layers map[string]*Layer
}

// Toolchain is every npm tool the kit runs and every tool it refuses.
type Toolchain struct {
	Node string `yaml:"node"`
	PNPM string `yaml:"pnpm"`
	// Packages are pinned exactly in the root package.json of a project
	// whose layers name them.
	Packages []Package `yaml:"packages"`
	// Optional are pinned in any manifest of the project that names them,
	// though no layer requires them.
	Optional []Package `yaml:"optional"`
	// Refused are the tools a project may not hold.
	Refused []Refusal `yaml:"refused"`
	// Pending are oxlint plugins whose rules file belongs to a layer not
	// built yet. No layer may turn on a rule of a pending plugin.
	Pending []Pending `yaml:"pending"`
	// Settings are the pnpm settings a project's pnpm-workspace.yaml holds.
	Settings []Setting `yaml:"pnpm-settings"`
}

// Package is one npm package pinned to an exact version.
type Package struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	Why     string `yaml:"why"`
	Source  string `yaml:"source"`
	// Layers that need it. Empty means every project.
	Layers []string `yaml:"layers"`
}

// Refusal is a tool the kit refuses: its files, its packages and the pick
// that replaces it.
type Refusal struct {
	Tool string `yaml:"tool"`
	// Files are globs over a file's path from the project root. A glob
	// without a slash matches the file's name in any folder.
	Files []string `yaml:"files"`
	// Packages are package names. A name ending in /* refuses every
	// package of that scope.
	Packages []string `yaml:"packages"`
	Use      string   `yaml:"use"`
	Why      string   `yaml:"why"`
}

// Message is what a project sees when it holds the refused tool.
func (r *Refusal) Message() string { return r.Tool + " is refused: use " + r.Use + ". " + r.Why }

// Pending is an oxlint plugin decided by a layer that is not built yet.
type Pending struct {
	Plugin string `yaml:"plugin"`
	Why    string `yaml:"why"`
}

// Setting is one value the kit sets, with the reason it is set.
type Setting struct {
	Name   string `yaml:"name"`
	Value  any    `yaml:"value"`
	Why    string `yaml:"why"`
	Source string `yaml:"source"`
}

// RuleSet is one rules file: every rule of one plugin of one tool.
type RuleSet struct {
	Plugin string           `yaml:"plugin"`
	Tool   string           `yaml:"tool"`
	Rules  map[string]*Rule `yaml:"rules"`
}

// Rule is the kit's ruling on one rule.
type Rule struct {
	// On names the layers that turn the rule on.
	On []string `yaml:"on"`
	// Off is the reason the rule stays off.
	Off    string `yaml:"off"`
	Why    string `yaml:"why"`
	Source string `yaml:"source"`
	// ProdOnly keeps the rule off in test files (TestFiles): a size limit,
	// or a rule whose risk ends with the test.
	ProdOnly bool `yaml:"prod-only"`
	// Deprecated marks a rule the tool deprecated and keeps off by default:
	// the kit decides it and leaves it out of the rendered configuration,
	// where naming it draws a deprecation warning.
	Deprecated bool `yaml:"deprecated"`
	// Args are positional options, before the object options.
	Args []Option `yaml:"args"`
	// Options form the rule's object option.
	Options Options `yaml:"options"`
}

// Options are a rule's object option, by name.
type Options map[string]Option

// UnmarshalYAML refuses a key YAML reads as something other than a string,
// such as `null`, which the decoder would otherwise drop without a word.
func (o *Options) UnmarshalYAML(node *yaml.Node) error {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if key := node.Content[i]; key.Tag != "!!str" {
			return fmt.Errorf("line %d: option %q is read as %s: quote it", key.Line, key.Value, key.Tag)
		}
	}

	var plain map[string]Option
	if err := node.Decode(&plain); err != nil {
		return err
	}

	*o = plain

	return nil
}

// Option is one option value of a rule, with its reason.
type Option struct {
	Value any    `yaml:"value"`
	Why   string `yaml:"why"`
}

// Pick is one choice of the kit's stack: what to use for a job, and what
// it refuses.
type Pick struct {
	ID  string `yaml:"id"`
	Job string `yaml:"job"`
	// Use is the pick. Effect and Plain hold the pick of a style when the
	// styles differ.
	Use    string `yaml:"use"`
	Effect string `yaml:"effect"`
	Plain  string `yaml:"plain"`
	Why    string `yaml:"why"`
	// Open marks a job the owner has not settled: the kit enforces only the
	// refusals both candidates share.
	Open bool `yaml:"open"`
	// Layers that enforce the pick. Empty means every project.
	Layers []string `yaml:"layers"`
	// Packages are refused package names; Imports are refused module
	// specifiers, a trailing /* refusing every module under a prefix.
	Packages []string `yaml:"packages"`
	Imports  []string `yaml:"imports"`
}

// UseFor returns the pick for a style.
func (p *Pick) UseFor(style string) string {
	switch {
	case style == "effect" && p.Effect != "":
		return p.Effect
	case style == "plain" && p.Plain != "":
		return p.Plain
	case p.Use != "":
		return p.Use
	}

	return p.Effect + " (Effect style) or " + p.Plain + " (plain style)"
}

// Message is the reason a refused import or package of the pick gives.
func (p *Pick) Message(style string) string { return "Use " + p.UseFor(style) + ". " + p.Why }

// RefusedPackage returns why a project with these layers and style may not
// depend on a package, or "" when it may: the package of a refused tool, or
// one a pick refuses. A name ending in /* refuses its whole scope.
func (k *Kit) RefusedPackage(layers []string, style, name string) string {
	matches := func(names []string) bool {
		return slices.ContainsFunc(names, func(n string) bool {
			return n == name || strings.HasSuffix(n, "/*") && strings.HasPrefix(name, strings.TrimSuffix(n, "*"))
		})
	}

	for i := range k.Toolchain.Refused {
		if r := &k.Toolchain.Refused[i]; matches(r.Packages) {
			return r.Message()
		}
	}

	for i := range k.Picks {
		if p := &k.Picks[i]; applies(p.Layers, layers) && matches(p.Packages) {
			return p.Message(style)
		}
	}

	return ""
}

// Ban is a module, global or property a layer refuses.
type Ban struct {
	// Import is a module specifier; a trailing /* bans every module under
	// the prefix.
	Import string `yaml:"import"`
	// Names limits an import ban to these named imports.
	Names []string `yaml:"names"`
	// Global is a global variable name.
	Global string `yaml:"global"`
	// Property is object.property.
	Property string `yaml:"property"`
	Use      string `yaml:"use"`
	Why      string `yaml:"why"`
}

// Message is what the linter reports for the ban.
func (b *Ban) Message() string { return "Use " + b.Use + ". " + b.Why }

// Layer is one set of decisions a project combines with others.
type Layer struct {
	Name string `yaml:"layer"`
	Axis string `yaml:"axis"`
	Why  string `yaml:"why"`
	// Needs are layers this one requires: a role that needs a runtime.
	Needs []string `yaml:"needs"`
	// Experimental marks a layer for a framework still in preview.
	Experimental bool `yaml:"experimental"`
	// Tsconfig are compiler options. A later layer's value wins, and its
	// reason says why it differs.
	Tsconfig []Setting `yaml:"tsconfig"`
	// Format are oxfmt options. Only the base layer sets them.
	Format []Setting `yaml:"format"`
	// Lint are oxlint options, env and globals.
	Lint []Setting `yaml:"lint"`
	Bans []Ban     `yaml:"bans"`
	// Generated are globs of files the layer's tools write, such as
	// `wrangler types` output: oxlint and oxfmt skip them, as they skip the
	// project's own generated files.
	Generated []string `yaml:"generated"`
}

// Built loads the kit the package was built with.
func Built() (*Kit, error) { return loadFrom(embedded) }

// Load reads the kit from a checkout of the repository.
func Load(repo fs.FS) (*Kit, error) {
	sub, err := fs.Sub(repo, "kits/typescript")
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

	var picks struct {
		Picks []Pick `yaml:"picks"`
	}

	if err := decode(folder, "picks.yaml", &picks); err != nil {
		return nil, err
	}

	k.Picks = picks.Picks

	ruleFiles, err := fs.Glob(folder, "rules/*.yaml")
	if err != nil {
		return nil, err
	}

	for _, name := range ruleFiles {
		set := &RuleSet{}
		if err = decode(folder, name, set); err != nil {
			return nil, err
		}

		if want := strings.TrimSuffix(path.Base(name), ".yaml"); set.Plugin != want {
			return nil, fmt.Errorf("%s: plugin is %q, want %q", name, set.Plugin, want)
		}

		k.Rules[set.Plugin] = set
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

// sentence reports whether s reads as one or more sentences: a capital or a
// code span first, a full stop last.
func sentence(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) < 10 || !strings.HasSuffix(s, ".") && !strings.HasSuffix(s, ".)") {
		return false
	}

	first := s[0]

	return first >= 'A' && first <= 'Z' || first == '`' || first >= '0' && first <= '9' || first == '@'
}

var (
	exactVersion = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.]+)?$`)
	sourceForm   = regexp.MustCompile(`^(https://\S+|[\w./@-]+:\d+(-\d+)?)$`)
)

func (k *Kit) check() error {
	var problems []error

	problems = append(problems, k.checkToolchain()...)
	problems = append(problems, k.checkLayers()...)

	pending := map[string]bool{}
	for _, p := range k.Toolchain.Pending {
		pending[p.Plugin] = true
		if !sentence(p.Why) {
			problems = append(problems, fmt.Errorf("pending plugin %s: give the reason as a sentence", p.Plugin))
		}
	}

	for _, plugin := range slices.Sorted(maps.Keys(k.Rules)) {
		set := k.Rules[plugin]
		if pending[plugin] {
			problems = append(problems, fmt.Errorf("plugin %s has a rules file and is listed as pending", plugin))
		}

		if set.Tool != ToolOxlint && set.Tool != ToolEffect && set.Tool != ToolKit {
			problems = append(problems, fmt.Errorf("rules/%s.yaml: tool is %q, want %s, %s or %s", plugin, set.Tool, ToolOxlint, ToolEffect, ToolKit))
		}

		for _, name := range slices.Sorted(maps.Keys(set.Rules)) {
			for _, err := range k.checkRule(set.Rules[name]) {
				problems = append(problems, fmt.Errorf("%s/%s: %w", plugin, name, err))
			}
		}
	}

	for i := range k.Picks {
		for _, err := range k.checkPick(&k.Picks[i]) {
			problems = append(problems, fmt.Errorf("pick %s: %w", k.Picks[i].ID, err))
		}
	}

	return errors.Join(problems...)
}

func (k *Kit) checkToolchain() []error {
	var problems []error

	t := &k.Toolchain
	for _, v := range []string{t.Node, t.PNPM} {
		if !exactVersion.MatchString(v) {
			problems = append(problems, fmt.Errorf("toolchain: %q is not an exact version", v))
		}
	}

	pinned, packageProblems := k.checkPackages()
	problems = append(problems, packageProblems...)

	for _, r := range t.Refused {
		problems = append(problems, checkRefusal(r, pinned)...)
	}

	for _, s := range t.Settings {
		problems = append(problems, checkSetting("pnpm setting", s)...)
	}

	return problems
}

// checkPackages checks every pinned package and returns their names.
func (k *Kit) checkPackages() (map[string]bool, []error) {
	var problems []error

	seen := map[string]bool{}

	for _, p := range slices.Concat(k.Toolchain.Packages, k.Toolchain.Optional) {
		if seen[p.Name] {
			problems = append(problems, fmt.Errorf("toolchain: %s is pinned twice", p.Name))
		}

		seen[p.Name] = true

		if !exactVersion.MatchString(p.Version) {
			problems = append(problems, fmt.Errorf("toolchain: %s %q is not an exact version", p.Name, p.Version))
		}

		if !sentence(p.Why) {
			problems = append(problems, fmt.Errorf("toolchain: %s: give the reason as a sentence", p.Name))
		}

		problems = append(problems, k.knownLayers("toolchain: "+p.Name, p.Layers)...)
	}

	return seen, problems
}

func checkRefusal(r Refusal, pinned map[string]bool) []error {
	var problems []error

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

	return problems
}

func checkSetting(where string, s Setting) []error {
	var problems []error
	if s.Name == "" || s.Value == nil {
		problems = append(problems, fmt.Errorf("%s %q: name it and give its value", where, s.Name))
	}

	if !sentence(s.Why) {
		problems = append(problems, fmt.Errorf("%s %s: give the reason as a sentence", where, s.Name))
	}

	if s.Source != "" && !sourceForm.MatchString(s.Source) {
		problems = append(problems, fmt.Errorf("%s %s: source %q is not a URL or file:line", where, s.Name, s.Source))
	}

	return problems
}

func (k *Kit) checkLayers() []error {
	base, ok := k.Layers[LayerBase]
	if !ok {
		return []error{errors.New("layers: no base layer")}
	}

	var problems []error

	if base.Axis != LayerBase {
		problems = append(problems, fmt.Errorf("layer base: axis is %q, want base", base.Axis))
	}

	for _, name := range slices.Sorted(maps.Keys(k.Layers)) {
		problems = append(problems, k.checkLayer(name, k.Layers[name])...)
	}

	return problems
}

func (k *Kit) checkLayer(name string, l *Layer) []error {
	var problems []error

	where := "layer " + name

	if name != LayerBase && !slices.Contains(Axes(), l.Axis) {
		problems = append(problems, fmt.Errorf("%s: axis is %q, want one of %s", where, l.Axis, strings.Join(Axes(), ", ")))
	}

	if !sentence(l.Why) {
		problems = append(problems, fmt.Errorf("%s: give the reason as a sentence", where))
	}

	if name != LayerBase && len(l.Format) > 0 {
		problems = append(problems, fmt.Errorf("%s: only the base layer sets format options", where))
	}

	for _, need := range l.Needs {
		if _, ok := k.Layers[need]; !ok && !slices.Contains(Axes(), need) {
			problems = append(problems, fmt.Errorf("%s needs %q: name a layer or an axis (%s)", where, need, strings.Join(Axes(), ", ")))
		}
	}

	for _, group := range [][]Setting{l.Tsconfig, l.Format, l.Lint} {
		names := map[string]bool{}
		for _, s := range group {
			if names[s.Name] {
				problems = append(problems, fmt.Errorf("%s: %s is set twice", where, s.Name))
			}

			names[s.Name] = true
			problems = append(problems, checkSetting(where, s)...)
		}
	}

	for _, b := range l.Bans {
		problems = append(problems, checkBan(where, b)...)
	}

	return problems
}

func checkBan(where string, b Ban) []error {
	var problems []error

	kinds := 0

	for _, v := range []string{b.Import, b.Global, b.Property} {
		if v != "" {
			kinds++
		}
	}

	if kinds != 1 {
		problems = append(problems, fmt.Errorf("%s: a ban names one import, global or property: %+v", where, b))
	}

	if b.Property != "" && strings.Count(b.Property, ".") != 1 {
		problems = append(problems, fmt.Errorf("%s: property ban %q is not object.property", where, b.Property))
	}

	if len(b.Names) > 0 && b.Import == "" {
		problems = append(problems, fmt.Errorf("%s: names belong to an import ban", where))
	}

	if b.Use == "" || !sentence(b.Why) {
		problems = append(problems, fmt.Errorf("%s: ban %s%s%s: say what to use and why, as a sentence", where, b.Import, b.Global, b.Property))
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

func (k *Kit) checkRule(r *Rule) []error {
	var problems []error

	switch {
	case len(r.On) > 0 && r.Off != "":
		problems = append(problems, errors.New("a rule is on or off, not both"))
	case len(r.On) == 0 && r.Off == "":
		problems = append(problems, errors.New("undecided: give on or off"))
	case r.Deprecated && r.Off == "":
		problems = append(problems, errors.New("a deprecated rule is off"))
	case r.Off != "":
		if !sentence(r.Off) {
			problems = append(problems, errors.New("give the reason it is off as a sentence"))
		}

		if r.Why != "" || len(r.Options) > 0 || len(r.Args) > 0 || r.ProdOnly {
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

	for _, name := range slices.Sorted(maps.Keys(r.Options)) {
		if !sentence(r.Options[name].Why) {
			problems = append(problems, fmt.Errorf("option %s: give its reason as a sentence", name))
		}
	}

	for i, a := range r.Args {
		if !sentence(a.Why) {
			problems = append(problems, fmt.Errorf("argument %d: give its reason as a sentence", i+1))
		}
	}

	return problems
}

func (k *Kit) checkPick(p *Pick) []error {
	var problems []error

	if p.ID == "" || p.Job == "" || !sentence(p.Why) {
		problems = append(problems, errors.New("give an id, a job and the reason as a sentence"))
	}

	if p.Use == "" && (p.Effect == "" || p.Plain == "") {
		problems = append(problems, errors.New("name the pick, or one per style"))
	}

	problems = append(problems, k.knownLayers("layers", p.Layers)...)

	return problems
}

// PendingPlugin reports whether the plugin's rules file belongs to a layer
// not built yet.
func (k *Kit) PendingPlugin(plugin string) bool {
	return slices.ContainsFunc(k.Toolchain.Pending, func(p Pending) bool { return p.Plugin == plugin })
}
