package terraform

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Project is a project's use of the kit, from the terraform section of
// agentic-kit.yaml.
type Project struct {
	// Engine is opentofu or terraform. There is no default: the two read
	// the lock file's providers from different registries.
	Engine string `yaml:"engine"`
	// Rulesets are the cloud rulesets the project turns on, on top of the
	// bundled one: aws, azurerm, google.
	Rulesets []string `yaml:"rulesets"`
	// Platforms replace the kit's list of the platforms whose checksums a
	// lock file holds.
	Platforms []string `yaml:"platforms"`
	// Exceptions are the findings the project accepts, each with its reason.
	Exceptions []Exception `yaml:"exceptions"`
}

// Exception lifts the findings of one TFLint rule or one of the kit's checks
// in the files its path matches, or with the messages its text matches.
type Exception struct {
	Rule  string `yaml:"rule"`
	Check string `yaml:"check"`
	// Path is a pattern over the file's path, relative to agentic-kit.yaml.
	Path string `yaml:"path"`
	// Text is a pattern over the finding's message.
	Text string `yaml:"text"`
	Why  string `yaml:"why"`

	path, text *regexp.Regexp
}

// Name is the rule or the check the exception names.
func (e *Exception) Name() string { return e.Rule + e.Check }

// Lifts reports whether the exception lifts a finding of the rule or check
// named in the file with the message.
func (e *Exception) Lifts(name, file, message string) bool {
	return e.Name() == name &&
		(e.path == nil || e.path.MatchString(file)) &&
		(e.text == nil || e.text.MatchString(message))
}

// ParseProject reads the terraform section of a project file. It returns nil
// when the file has none.
func ParseProject(data []byte) (*Project, error) {
	var file struct {
		Terraform *Project       `yaml:"terraform"`
		Other     map[string]any `yaml:",inline"`
	}

	if err := decodeOne(data, "agentic-kit.yaml", &file); err != nil {
		return nil, err
	}

	return file.Terraform, nil
}

// Check checks the project's section against the kit and compiles its
// exceptions' patterns.
func (k *Kit) Check(p *Project) error {
	var problems []error

	if !slices.Contains(Engines(), p.Engine) {
		problems = append(problems, fmt.Errorf("terraform: engine is %q, want one of %s. "+
			"The kit recommends opentofu for a new project: its lock files hold every platform's checksums",
			p.Engine, strings.Join(Engines(), ", ")))
	}

	clouds := slices.DeleteFunc(slices.Sorted(maps.Keys(k.Rulesets)), func(n string) bool { return n == bundled })
	for _, r := range p.Rulesets {
		if !slices.Contains(clouds, r) {
			problems = append(problems, fmt.Errorf("terraform: rulesets: %q is not one of %s", r, strings.Join(clouds, ", ")))
		}
	}

	if len(slices.Compact(slices.Sorted(slices.Values(p.Rulesets)))) != len(p.Rulesets) {
		problems = append(problems, errors.New("terraform: rulesets: a ruleset is named twice"))
	}

	for _, platform := range p.Platforms {
		if !platformPattern.MatchString(platform) {
			problems = append(problems, fmt.Errorf("terraform: platforms: %q is not an os_arch pair such as linux_amd64", platform))
		}
	}

	for i := range p.Exceptions {
		problems = append(problems, k.checkException(p, &p.Exceptions[i])...)
	}

	return errors.Join(problems...)
}

var platformPattern = regexp.MustCompile(`^[a-z0-9]+_[a-z0-9]+$`)

func (k *Kit) checkException(p *Project, e *Exception) []error {
	var problems []error

	where := fmt.Sprintf("terraform: exception for %q", e.Name())

	switch {
	case (e.Rule == "") == (e.Check == ""):
		problems = append(problems, fmt.Errorf("terraform: an exception names one rule or one check, not %q and %q", e.Rule, e.Check))
	case e.Rule != "" && !slices.Contains(k.onRules(p), e.Rule):
		problems = append(problems, fmt.Errorf("%s: no ruleset the project runs turns this rule on", where))
	case e.Check != "" && !slices.Contains(k.CheckIDs(), e.Check):
		problems = append(problems, fmt.Errorf("%s: the checks are %s", where, strings.Join(k.CheckIDs(), ", ")))
	}

	if strings.TrimSpace(e.Why) == "" {
		problems = append(problems, fmt.Errorf("%s: why is missing: say in one sentence why the finding is right to lift", where))
	}

	if e.Path == "" && e.Text == "" {
		problems = append(problems, fmt.Errorf("%s: name a path or a text: a project does not turn a rule off everywhere", where))
	}

	var err error
	if e.Path != "" {
		if e.path, err = regexp.Compile(e.Path); err != nil {
			problems = append(problems, fmt.Errorf("%s: path: %w", where, err))
		}
	}

	if e.Text != "" {
		if e.text, err = regexp.Compile(e.Text); err != nil {
			problems = append(problems, fmt.Errorf("%s: text: %w", where, err))
		}
	}

	return problems
}

// onRules returns the rules TFLint runs for the project.
func (k *Kit) onRules(p *Project) []string {
	var rules []string
	for _, r := range k.chosen(p) {
		rules = append(rules, r.On()...)
	}

	return rules
}

// chosen returns the bundled ruleset and the project's, in order of name.
func (k *Kit) chosen(p *Project) []*Ruleset {
	names := append([]string{bundled}, p.Rulesets...)
	slices.Sort(names)

	var rulesets []*Ruleset

	for _, name := range slices.Compact(names) {
		if r := k.Rulesets[name]; r != nil {
			rulesets = append(rulesets, r)
		}
	}

	return rulesets
}

// PlatformsOf returns the platforms whose checksums the project's lock files
// hold.
func (k *Kit) PlatformsOf(p *Project) []string {
	if len(p.Platforms) > 0 {
		return p.Platforms
	}

	return k.Platforms
}

// Config renders the project's TFLint configuration. Every rule is off unless
// it is on here, a rule's own comments cannot turn it off, and the project's
// exceptions are not in it: kit check lifts those from TFLint's findings.
func (k *Kit) Config(p *Project) []byte {
	var b strings.Builder

	b.WriteString(ConfigMarker + " Do not edit: change the terraform section\n")
	b.WriteString("# of agentic-kit.yaml and run `kit sync`. Each rule's reason is in kits/terraform/rules\n")
	b.WriteString("# of the kit's repository.\n\n")
	b.WriteString("config {\n  disabled_by_default = true\n  call_module_type    = \"local\"\n}\n")

	for _, r := range k.chosen(p) {
		fmt.Fprintf(&b, "\nplugin %q {\n  enabled = true\n", r.Name)

		if !r.Bundled {
			fmt.Fprintf(&b, "  version = %q\n  source  = %q\n", r.Version, r.Source)
		}

		b.WriteString("}\n")

		for _, rule := range r.On() {
			fmt.Fprintf(&b, "\nrule %q {\n  enabled   = true\n  ignorable = false\n", rule)

			for _, key := range slices.Sorted(maps.Keys(r.Settings[rule])) {
				fmt.Fprintf(&b, "  %s = %s\n", key, hclValue(r.Settings[rule][key]))
			}

			b.WriteString("}\n")
		}
	}

	return []byte(b.String())
}

func hclValue(v any) string {
	switch v := v.(type) {
	case string:
		return strconv.Quote(v)
	default:
		return fmt.Sprint(v)
	}
}
