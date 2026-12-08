// Package kit loads the Go kit's decisions and picks, and renders its
// golangci-lint profiles, its reference pages and its generated fixtures.
package kit

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

const (
	layerBase = "base"
	stateOn   = "on"
	stateOff  = "off"

	dir       = "kits/go"
	atlasPath = "atlases/go-lint/linters.md"
)

// Roles returns the profiles the kit renders, one golangci-lint
// configuration each.
func Roles() []string { return []string{"service", "library", "cli"} }

// Decision is the kit's ruling on one golangci-lint linter.
type Decision struct {
	Name   string   `yaml:"name"`
	State  string   `yaml:"state"`
	Why    string   `yaml:"why"`
	Layers []string `yaml:"layers"`
}

// Pick is one choice of the kit's stack: what to use for a job, and the
// imports or the calls it replaces. A pick bans imports or one call pattern,
// never both.
type Pick struct {
	ID  string `yaml:"id"`
	Job string `yaml:"job"`
	Use string `yaml:"use"`
	Why string `yaml:"why"`

	// Imports are the banned import paths. A path bans the package and
	// everything under it; a path that ends with $ bans that package only.
	Imports []string `yaml:"imports"`
	// Covers are import paths under a banned path that a fixture proves banned.
	Covers []string `yaml:"covers"`
	// Keep are import paths that a fixture proves still allowed: the pick
	// itself, and paths that only look like a banned one.
	Keep []string `yaml:"keep"`

	// Call is a pattern over the full name of what is called or read, for
	// example ^fmt\.Println$.
	Call string `yaml:"call"`
	// AllowIn is a path pattern where the call ban does not apply.
	AllowIn string `yaml:"allow-in"`
	// OnlyIn is a path pattern outside which the call ban does not apply.
	OnlyIn string `yaml:"only-in"`
	// Layers limit a call ban to some profiles. An import ban is in every profile.
	Layers []string `yaml:"layers"`

	// Seen names surveyed projects that ban the same thing.
	Seen []string `yaml:"seen"`
}

// Message is the text the linter prints when the pick is broken.
func (p *Pick) Message() string { return "use " + p.Use + ". " + p.Why }

// Kit is everything the kit decides.
type Kit struct {
	Settings map[string]any
	// Version is the pinned golangci-lint, for example v2.15.0.
	Version string
	// Go is the Go release a go.mod must name, for example 1.27.
	Go         string
	Decisions  []Decision
	Picks      []Pick
	Formatters []string
	Exclusions []map[string]any
}

type decisionsFile struct {
	Version string     `yaml:"golangci-lint"`
	Go      string     `yaml:"go"`
	Linters []Decision `yaml:"linters"`
}

type picksFile struct {
	Picks []Pick `yaml:"picks"`
}

type settingsFile struct {
	Settings   map[string]any   `yaml:"settings"`
	Formatters []string         `yaml:"formatters"`
	Exclusions []map[string]any `yaml:"exclusions"`
}

// Load reads the kit from a file system rooted at the repository and checks
// that every decision and pick is complete.
func Load(repo fs.FS) (*Kit, error) {
	var (
		decisions decisionsFile
		picks     picksFile
		settings  settingsFile
	)

	for name, into := range map[string]any{
		"decisions.yaml": &decisions,
		"picks.yaml":     &picks,
		"settings.yaml":  &settings,
	} {
		if err := decode(repo, dir+"/"+name, into); err != nil {
			return nil, err
		}
	}

	k := &Kit{
		Version:    decisions.Version,
		Go:         decisions.Go,
		Decisions:  decisions.Linters,
		Picks:      picks.Picks,
		Formatters: settings.Formatters,
		Settings:   settings.Settings,
		Exclusions: settings.Exclusions,
	}

	if err := k.check(); err != nil {
		return nil, err
	}

	return k, nil
}

func decode(repo fs.FS, name string, into any) error {
	data, err := fs.ReadFile(repo, name)
	if err != nil {
		return fmt.Errorf("read %s: %w", name, err)
	}

	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	if err := dec.Decode(into); err != nil {
		return fmt.Errorf("parse %s: %w", name, err)
	}

	return nil
}

func (k *Kit) check() error {
	var problems []error

	if k.Version == "" {
		problems = append(problems, errors.New("decisions.yaml: golangci-lint version is missing"))
	}

	if !goRelease.MatchString(k.Go) {
		problems = append(problems, fmt.Errorf("decisions.yaml: go is %q, want a release such as 1.27", k.Go))
	}

	names := make([]string, 0, len(k.Decisions))
	for i := range k.Decisions {
		d := &k.Decisions[i]
		names = append(names, d.Name)
		problems = append(problems, checkDecision(d)...)
	}

	if !slices.IsSorted(names) {
		problems = append(problems, errors.New("decisions.yaml: linters are not in alphabetical order"))
	}

	if len(slices.Compact(slices.Clone(names))) != len(names) {
		problems = append(problems, errors.New("decisions.yaml: a linter is decided twice"))
	}

	var (
		ids     = map[string]bool{}
		banned  = map[string]string{}
		allowed []string
	)

	for i := range k.Picks {
		p := &k.Picks[i]
		if ids[p.ID] {
			problems = append(problems, fmt.Errorf("picks.yaml: id %q is used twice", p.ID))
		}

		ids[p.ID] = true
		problems = append(problems, checkPick(p)...)

		for _, path := range p.Imports {
			if other, twice := banned[path]; twice {
				problems = append(problems, fmt.Errorf("picks.yaml: %s is banned by %s and by %s", path, other, p.ID))
			}

			banned[path] = p.ID
		}

		allowed = append(allowed, p.Keep...)
	}

	// A path one pick keeps must not be a path another pick bans.
	for _, path := range allowed {
		if id := k.bannedBy(path); id != "" {
			problems = append(problems, fmt.Errorf("picks.yaml: %s is kept by one pick and banned by %s", path, id))
		}
	}

	problems = append(problems, k.checkNesting(), k.checkMessages(), k.checkSettings())

	return errors.Join(problems...)
}

// checkNesting checks that no banned path is under another banned path.
// depguard tests an import against one rule only, the nearest one before it
// in sorted order, so a rule for a/b/c would hide a/b from an import of a/b/d.
func (k *Kit) checkNesting() error {
	var problems []error

	for i := range k.Picks {
		for _, path := range k.Picks[i].Imports {
			inner := strings.TrimSuffix(path, "$")

			for j := range k.Picks {
				for _, outer := range k.Picks[j].Imports {
					if !strings.HasSuffix(outer, "$") && strings.HasPrefix(inner, outer+"/") {
						problems = append(problems, fmt.Errorf("picks.yaml: %s is under %s, which %s already bans", path, outer, k.Picks[j].ID))
					}
				}
			}
		}
	}

	return errors.Join(problems...)
}

// checkMessages checks that no pick's message is part of another's. An
// exclusion finds its pick's findings by the message, so a message inside
// another one would hide the other pick's findings too.
func (k *Kit) checkMessages() error {
	var problems []error

	for i := range k.Picks {
		for j := range k.Picks {
			if i != j && strings.Contains(k.Picks[j].Message(), k.Picks[i].Message()) {
				problems = append(problems, fmt.Errorf("picks.yaml: the message of %s is part of the message of %s", k.Picks[i].ID, k.Picks[j].ID))
			}
		}
	}

	return errors.Join(problems...)
}

// generatedSettings are the linters whose settings the kit renders itself.
func generatedSettings() []string { return []string{"depguard", "forbidigo", "gomoddirectives"} }

// checkSettings checks that settings.yaml configures and excludes only
// linters that are on, and none whose settings are generated.
func (k *Kit) checkSettings() error {
	var problems []error

	on := func(name string) bool {
		return slices.ContainsFunc(k.Decisions, func(d Decision) bool { return d.Name == name && d.State == stateOn })
	}

	for name := range k.Settings {
		switch {
		case slices.Contains(generatedSettings(), name):
			problems = append(problems, fmt.Errorf("settings.yaml: the settings of %s are generated", name))
		case !on(name):
			problems = append(problems, fmt.Errorf("settings.yaml: %s has settings and is not on", name))
		}
	}

	for _, rule := range k.Exclusions {
		linters, _ := rule["linters"].([]any)
		if len(linters) == 0 {
			problems = append(problems, errors.New("settings.yaml: an exclusion names no linters"))
		}

		for _, linter := range linters {
			if name, _ := linter.(string); !on(name) {
				problems = append(problems, fmt.Errorf("settings.yaml: an exclusion names %v, which is not on", linter))
			}
		}
	}

	return errors.Join(problems...)
}

func checkDecision(d *Decision) []error {
	var problems []error

	fail := func(format string, args ...any) {
		problems = append(problems, fmt.Errorf("decisions.yaml: "+d.Name+": "+format, args...))
	}

	switch d.State {
	case stateOn:
	case stateOff:
		if len(d.Layers) > 0 {
			fail("a linter that is off has no layers")
		}
	default:
		fail("state is %q, want on or off", d.State)
	}

	if !sentence(d.Why) {
		fail("why must be a sentence that ends with a period")
	}

	if err := checkLayers(d.Layers); err != nil {
		fail("%w", err)
	}

	return problems
}

func checkPick(p *Pick) []error {
	var problems []error

	fail := func(format string, args ...any) {
		problems = append(problems, fmt.Errorf("picks.yaml: "+p.ID+": "+format, args...))
	}

	if (len(p.Imports) == 0) == (p.Call == "") {
		fail("set exactly one of imports and call")
	}

	if p.ID == "" || p.Job == "" || p.Use == "" {
		fail("id, job and use are required")
	}

	if strings.HasSuffix(p.Use, ".") {
		fail("use is a phrase with no period: the message adds one")
	}

	if !sentence(p.Why) {
		fail("why must be a sentence that ends with a period")
	}

	// forbidigo prints the message quoted, so a quote or a backslash in it
	// would be escaped and the pick's exclusion would not find it.
	if strings.ContainsAny(p.Use+p.Why, "\"\\") {
		fail("use and why take no double quote and no backslash")
	}

	if p.Call == "" && (p.AllowIn != "" || p.OnlyIn != "" || len(p.Layers) > 0) {
		fail("allow-in, only-in and layers apply to a call ban only")
	}

	if p.AllowIn != "" && p.OnlyIn != "" {
		fail("set allow-in or only-in, not both")
	}

	if p.Call != "" && (len(p.Covers) > 0 || len(p.Keep) > 0) {
		fail("covers and keep apply to an import ban only")
	}

	for _, pattern := range []string{p.Call, p.AllowIn, p.OnlyIn} {
		if _, err := regexp.Compile(pattern); err != nil {
			fail("%w", err)
		}
	}

	if err := errors.Join(p.checkPaths(), checkLayers(p.Layers)); err != nil {
		fail("%w", err)
	}

	return problems
}

// checkPaths checks that every path of the pick is an import path, and that
// every covered path is under a banned one.
func (p *Pick) checkPaths() error {
	var problems []error

	for _, path := range slices.Concat(p.Imports, p.Covers, p.Keep) {
		if !importPath.MatchString(path) {
			problems = append(problems, fmt.Errorf("%q is not an import path", path))
		}
	}

	for _, path := range slices.Concat(p.Covers, p.Keep) {
		if strings.HasSuffix(path, "$") {
			problems = append(problems, fmt.Errorf("%s: only a banned path ends with $", path))
		}
	}

	for _, path := range p.Covers {
		if !p.bans(path) || slices.Contains(p.Imports, path) {
			problems = append(problems, fmt.Errorf("covers: %s is not under a banned path", path))
		}
	}

	return errors.Join(problems...)
}

// goRelease matches a Go release without its patch number.
var goRelease = regexp.MustCompile(`^1\.[0-9]+$`)

// importPath matches an import path, with an optional $ that marks it exact.
var importPath = regexp.MustCompile(`^[A-Za-z0-9._~-]+(/[A-Za-z0-9._~-]+)*\$?$`)

// bans reports whether the pick bans the import path.
func (p *Pick) bans(path string) bool {
	for _, banned := range p.Imports {
		exact, only := strings.CutSuffix(banned, "$")
		if path == exact || (!only && strings.HasPrefix(path, exact+"/")) {
			return true
		}
	}

	return false
}

// bannedBy returns the id of the pick that bans the import path, or "".
func (k *Kit) bannedBy(path string) string {
	for i := range k.Picks {
		if k.Picks[i].bans(path) {
			return k.Picks[i].ID
		}
	}

	return ""
}

func checkLayers(layers []string) error {
	for _, layer := range layers {
		if layer != layerBase && !slices.Contains(Roles(), layer) {
			return fmt.Errorf("unknown layer %q", layer)
		}
	}

	return nil
}

func sentence(s string) bool {
	return len(s) > 1 && strings.HasSuffix(s, ".") && s == strings.TrimSpace(s)
}

// applies reports whether a decision or pick with these layers is part of a
// role's profile. No layers means base, which is part of every profile.
func applies(layers []string, role string) bool {
	return len(layers) == 0 || slices.Contains(layers, layerBase) || slices.Contains(layers, role)
}

// Enabled returns the linters that run in a role's profile.
func (k *Kit) Enabled(role string) []Decision {
	var on []Decision

	for i := range k.Decisions {
		d := &k.Decisions[i]
		if d.State == stateOn && applies(d.Layers, role) {
			on = append(on, *d)
		}
	}

	return on
}

// PicksFor returns the picks that apply in a role's profile.
func (k *Kit) PicksFor(role string) []Pick {
	var picks []Pick

	for i := range k.Picks {
		if applies(k.Picks[i].Layers, role) {
			picks = append(picks, k.Picks[i])
		}
	}

	return picks
}
