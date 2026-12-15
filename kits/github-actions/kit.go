// Package githubactions is the GitHub Actions kit: every zizmor audit and
// every actionlint check decided, the settings the two tools get, the kit's
// own checks of workflows, and a project's exceptions.
package githubactions

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

//go:embed decisions.yaml
var decisionsFile []byte

// The personas of zizmor, from the most cautious to the least. A finding
// carries the persona that shows it; the kit keeps a finding of an audit when
// that persona is no further down this list than the audit's decision.
var personas = []string{"regular", "pedantic", "auditor"}

// Rule is one decided audit or check.
type Rule struct {
	Name  string `yaml:"name"`
	State string `yaml:"state"`
	// Persona and Online are zizmor's alone.
	Persona string `yaml:"persona"`
	Online  bool   `yaml:"online"`
	Why     string `yaml:"why"`
}

// On reports whether the rule runs.
func (r Rule) On() bool { return r.State == "on" }

// Kit is decisions.yaml.
type Kit struct {
	Actionlint string `yaml:"actionlint"`
	Zizmor     string `yaml:"zizmor"`
	// ZizmorSettings are the settings of the audits that take some, by audit.
	ZizmorSettings map[string]map[string]any `yaml:"zizmor-settings"`
	Audits         []Rule                    `yaml:"zizmor-audits"`
	Checks         []Rule                    `yaml:"actionlint-checks"`
	Own            []Rule                    `yaml:"kit-checks"`
	Gaps           []Gap                     `yaml:"actionlint-gaps"`
}

// Gap is a finding actionlint reports about GitHub syntax newer than its
// release: the kit drops it.
type Gap struct {
	Check string `yaml:"check"`
	Match string `yaml:"match"`
	Why   string `yaml:"why"`
	match *regexp.Regexp
}

// Load reads the kit's decisions and checks that each is whole.
func Load() (*Kit, error) {
	var k Kit

	decoder := yaml.NewDecoder(bytes.NewReader(decisionsFile))
	decoder.KnownFields(true)

	if err := decoder.Decode(&k); err != nil {
		return nil, fmt.Errorf("read decisions.yaml: %w", err)
	}

	return &k, k.validate()
}

func (k *Kit) validate() error {
	var problems []error

	seen := map[string]bool{}

	for _, group := range []struct {
		what   string
		rules  []Rule
		zizmor bool
	}{{"zizmor audit", k.Audits, true}, {"actionlint check", k.Checks, false}, {"kit check", k.Own, false}} {
		for _, r := range group.rules {
			// One namespace: an exception names a rule by its name alone.
			if seen[r.Name] {
				problems = append(problems, fmt.Errorf("%s %q is decided twice, or shares its name with another tool's", group.what, r.Name))
			}

			seen[r.Name] = true

			problems = append(problems, r.problems(group.what, group.zizmor)...)
		}
	}

	for audit := range k.ZizmorSettings {
		if i := slices.IndexFunc(k.Audits, func(a Rule) bool { return a.Name == audit }); i < 0 || !k.Audits[i].On() {
			problems = append(problems, fmt.Errorf("zizmor-settings: %q is no zizmor audit that is on", audit))
		}
	}

	for i := range k.Gaps {
		g := &k.Gaps[i]

		var err error
		if g.match, err = regexp.Compile("^(?:" + g.Match + ")$"); err != nil {
			problems = append(problems, fmt.Errorf("actionlint gap %d: %w", i+1, err))
		}

		if c := slices.IndexFunc(k.Checks, func(c Rule) bool { return c.Name == g.Check }); c < 0 || !k.Checks[c].On() {
			problems = append(problems, fmt.Errorf("actionlint gap %d: %q is no actionlint check that is on", i+1, g.Check))
		}

		if strings.TrimSpace(g.Why) == "" {
			problems = append(problems, fmt.Errorf("actionlint gap %d has no reason", i+1))
		}
	}

	return errors.Join(problems...)
}

// problems are what is missing or wrong in one decision.
func (r Rule) problems(what string, zizmor bool) []error {
	var problems []error

	if r.State != "on" && r.State != "off" {
		problems = append(problems, fmt.Errorf("%s %q: state is %q, not on or off", what, r.Name, r.State))
	}

	if strings.TrimSpace(r.Why) == "" {
		problems = append(problems, fmt.Errorf("%s %q has no reason", what, r.Name))
	}

	switch {
	case zizmor && r.On() && !slices.Contains(personas, r.Persona):
		problems = append(problems, fmt.Errorf("zizmor audit %q is on and its persona is %q, not one of %s", r.Name, r.Persona, strings.Join(personas, ", ")))
	case (!zizmor || !r.On()) && (r.Persona != "" || r.Online):
		problems = append(problems, fmt.Errorf("%s %q: only a zizmor audit that is on has a persona or runs online", what, r.Name))
	}

	return problems
}

// rule finds a decided rule by its name.
func (k *Kit) rule(name string) (Rule, bool) {
	for _, rules := range [][]Rule{k.Audits, k.Checks, k.Own} {
		if i := slices.IndexFunc(rules, func(r Rule) bool { return r.Name == name }); i >= 0 {
			return rules[i], true
		}
	}

	return Rule{}, false
}

// ZizmorConfig renders the settings zizmor reads: every audit that is off is
// disabled, and the settings of the audits that take some are written out.
func (k *Kit) ZizmorConfig() (string, error) {
	rules := map[string]any{}

	for _, a := range k.Audits {
		switch {
		case !a.On():
			rules[a.Name] = map[string]any{"disable": true}
		case k.ZizmorSettings[a.Name] != nil:
			rules[a.Name] = map[string]any{"config": k.ZizmorSettings[a.Name]}
		}
	}

	out, err := yaml.Marshal(map[string]any{"rules": rules})
	if err != nil {
		return "", fmt.Errorf("render zizmor's settings: %w", err)
	}

	return "# Rendered by the GitHub Actions kit from its decisions.yaml.\n" + string(out), nil
}

// ActionlintConfig renders the settings actionlint reads: the project's
// self-hosted runner labels, and its configuration variables when it names
// them. actionlint checks vars.* names only when the list is set.
func ActionlintConfig(p *Project) (string, error) {
	config := map[string]any{"self-hosted-runner": map[string]any{"labels": cmpList(p.RunnerLabels)}}
	if p.ConfigVariables != nil {
		config["config-variables"] = p.ConfigVariables
	}

	out, err := yaml.Marshal(config)
	if err != nil {
		return "", fmt.Errorf("render actionlint's settings: %w", err)
	}

	return "# Rendered by the GitHub Actions kit from agentic-kit.yaml.\n" + string(out), nil
}

func cmpList(list []string) []string {
	if list == nil {
		return []string{}
	}

	return list
}

// keeps reports whether the kit keeps a zizmor finding of the audit at the
// persona that showed it.
func (k *Kit) keeps(audit, persona string, online bool) bool {
	i := slices.IndexFunc(k.Audits, func(a Rule) bool { return a.Name == audit })
	if i < 0 {
		// An audit the kit has not decided: a release the kit does not pin.
		return true
	}

	a := k.Audits[i]

	return a.On() && a.Online == online &&
		slices.Index(personas, strings.ToLower(persona)) <= slices.Index(personas, a.Persona)
}

// gap reports whether a finding of an actionlint check is one of the kit's
// gaps.
func (k *Kit) gap(check, message string) bool {
	return slices.ContainsFunc(k.Gaps, func(g Gap) bool { return g.Check == check && g.match.MatchString(message) })
}

// checkOn reports whether an actionlint check is on.
func (k *Kit) checkOn(name string) bool {
	i := slices.IndexFunc(k.Checks, func(c Rule) bool { return c.Name == name })

	// A check the kit has not decided is reported: a release the kit does not pin.
	return i < 0 || k.Checks[i].On()
}
