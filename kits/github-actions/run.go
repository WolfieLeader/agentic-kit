package githubactions

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Finding is one thing a check reports in a file of the repository.
type Finding struct {
	// File is the file's path, relative to the top of the repository, with
	// forward slashes.
	File         string
	Line, Column int
	Rule         string
	Message      string
}

func (f Finding) String() string {
	return fmt.Sprintf("%s:%d:%d: %s: %s", f.File, f.Line, f.Column, f.Rule, f.Message)
}

// sortFindings orders findings by file, line, column and rule, so that every
// run prints them in the same order, and drops repeats.
func sortFindings(findings []Finding) []Finding {
	slices.SortFunc(findings, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column),
			cmp.Compare(a.Rule, b.Rule), cmp.Compare(a.Message, b.Message))
	})

	return slices.Compact(findings)
}

// Runner runs a tool in the repository with the environment added, input on
// its standard input, and returns what it printed. err wraps an
// *exec.ExitError when the tool ran and exited with another code than 0.
type Runner func(ctx context.Context, env []string, input, name string, args ...string) (stdout, stderr string, err error)

// stdinFile is what a tool is given as its settings file: the kit writes the
// settings on its standard input, and none of the repository's or the user's
// files is read.
const stdinFile = "/dev/stdin"

// Workflow reports whether a file is a workflow, which actionlint reads.
func Workflow(file string) bool {
	ext := path.Ext(file)

	return path.Dir(file) == ".github/workflows" && (ext == ".yml" || ext == ".yaml")
}

// Action reports whether a file is the definition of an action of the
// repository.
func Action(file string) bool {
	base := path.Base(file)

	return strings.HasPrefix(file, ".github/actions/") && (base == "action.yml" || base == "action.yaml")
}

// dependabot reports whether a file is Dependabot's configuration.
func dependabot(file string) bool {
	return file == ".github/dependabot.yml" || file == ".github/dependabot.yaml"
}

// ZizmorInput reports whether zizmor audits a file: a workflow, an action, or
// Dependabot's configuration.
func ZizmorInput(file string) bool {
	return Workflow(file) || Action(file) || dependabot(file)
}

// toolSettings reports whether a file is a settings file of actionlint or
// zizmor, which the kit refuses: it hands both tools its own.
func toolSettings(file string) bool {
	switch path.Base(file) {
	case "zizmor.yml", "zizmor.yaml":
		return true
	case "actionlint.yml", "actionlint.yaml":
		return path.Base(path.Dir(file)) == ".github"
	}

	return false
}

// checkVersion fails when the installed tool is not the release the kit
// decided: another release has other checks.
func checkVersion(ctx context.Context, run Runner, want, name string, args ...string) error {
	stdout, stderr, err := run(ctx, nil, "", name, args...)
	if err != nil {
		return fmt.Errorf("%s: %w\n%s", name, err, strings.TrimSpace(stderr))
	}

	first, _, _ := strings.Cut(strings.TrimSpace(stdout), "\n")
	if got := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(first), name+" "), "v"); got != strings.TrimPrefix(want, "v") {
		return fmt.Errorf("%s is %s, and the GitHub Actions kit pins %s: tools/README.md says how to install it", name, got, want)
	}

	return nil
}

// actionlintError is the part of an error in actionlint's JSON output the kit
// reports.
type actionlintError struct {
	Message  string `json:"message"`
	Filepath string `json:"filepath"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Kind     string `json:"kind"`
}

// Lint runs actionlint over the workflows with the kit's settings and the
// project's runner labels and configuration variables, and returns the
// findings of the checks that are on, less those the project lifts.
// pyflakes is turned off, so the answer does not depend on what is installed.
func (k *Kit) Lint(ctx context.Context, run Runner, p *Project, workflows []string) ([]Finding, error) {
	if err := checkVersion(ctx, run, k.Actionlint, "actionlint", "-version"); err != nil {
		return nil, err
	}

	args := []string{"-no-color", "-pyflakes=", "-config-file", stdinFile, "-format", "{{json .}}"}
	for _, file := range workflows {
		// A file called -version is a file.
		args = append(args, "./"+file)
	}

	config, err := ActionlintConfig(p)
	if err != nil {
		return nil, err
	}

	stdout, stderr, err := run(ctx, nil, config, "actionlint", args...)

	// 1: it found something (docs/usage.md, Exit status).
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		return nil, fmt.Errorf("actionlint: %w\n%s", err, strings.TrimSpace(stdout+"\n"+stderr))
	}

	var found []actionlintError
	if strings.TrimSpace(stdout) != "" {
		if err = json.Unmarshal([]byte(stdout), &found); err != nil {
			return nil, fmt.Errorf("read actionlint's findings: %w", err)
		}
	}

	var findings []Finding

	for _, e := range found {
		if k.checkOn(e.Kind) && !k.gap(e.Kind, e.Message) {
			findings = append(findings, Finding{strings.TrimPrefix(e.Filepath, "./"), e.Line, e.Column, e.Kind, e.Message})
		}
	}

	findings, unused := p.lift(findings, func(rule string) bool {
		return slices.ContainsFunc(k.Checks, func(c Rule) bool { return c.Name == rule })
	})

	return sortFindings(findings), errors.Join(unused...)
}

// zizmorFinding is the part of a finding in zizmor's JSON output the kit
// reports.
type zizmorFinding struct {
	Ident          string `json:"ident"`
	Desc           string `json:"desc"`
	Determinations struct {
		Persona string `json:"persona"`
	} `json:"determinations"`
	Locations []struct {
		Symbolic struct {
			Key struct {
				Local struct {
					Path string `json:"verbatim_path"`
				} `json:"Local"`
			} `json:"key"`
			Annotation string `json:"annotation"`
			Kind       string `json:"kind"`
		} `json:"symbolic"`
		Concrete struct {
			Location struct {
				Start struct {
					Row    int `json:"row"`
					Column int `json:"column"`
				} `json:"start_point"`
			} `json:"location"`
		} `json:"concrete"`
	} `json:"locations"`
}

// Audit runs zizmor over the files with the kit's settings and every finding
// shown, and returns the findings the decisions keep, less those the project
// lifts. Offline, it runs the audits that need no network; online, with a
// GitHub token in env, it returns the findings of those that do.
func (k *Kit) Audit(ctx context.Context, run Runner, p *Project, files []string, online bool, env []string) ([]Finding, error) {
	if err := checkVersion(ctx, run, k.Zizmor, "zizmor", "--version"); err != nil {
		return nil, err
	}

	// --no-ignores: no ignore comment and no ignore of a settings file counts;
	// a finding is lifted in agentic-kit.yaml alone (crates/zizmor/src/registry.rs:175).
	args := []string{
		"--no-ignores", "--strict-collection", "--no-progress", "--color", "never",
		"--persona", "auditor", "--format", "json", "--no-exit-codes", "--config", stdinFile,
	}
	if !online {
		args = append(args, "--offline")
	}

	for _, file := range files {
		args = append(args, "./"+file)
	}

	config, err := k.ZizmorConfig()
	if err != nil {
		return nil, err
	}

	stdout, stderr, err := run(ctx, env, config, "zizmor", args...)
	if err != nil {
		return nil, fmt.Errorf("zizmor: %w\n%s", err, strings.TrimSpace(stderr))
	}

	var found []zizmorFinding
	if err = json.Unmarshal([]byte(stdout), &found); err != nil {
		return nil, fmt.Errorf("read zizmor's findings: %w", err)
	}

	findings := k.zizmorFindings(found, online)

	findings, unused := p.lift(findings, func(rule string) bool {
		i := slices.IndexFunc(k.Audits, func(a Rule) bool { return a.Name == rule })

		return i >= 0 && k.Audits[i].Online == online
	})

	return sortFindings(findings), errors.Join(unused...)
}

// zizmorFindings turns each finding the kit keeps into a finding at its
// primary location.
func (k *Kit) zizmorFindings(found []zizmorFinding, online bool) []Finding {
	var findings []Finding

	for _, f := range found {
		if len(f.Locations) == 0 || !k.keeps(f.Ident, f.Determinations.Persona, online) {
			continue
		}

		at := f.Locations[0]

		for _, location := range f.Locations {
			if location.Symbolic.Kind == "Primary" {
				at = location

				break
			}
		}

		findings = append(findings, Finding{
			strings.TrimPrefix(at.Symbolic.Key.Local.Path, "./"),
			at.Concrete.Location.Start.Row + 1, at.Concrete.Location.Start.Column + 1,
			f.Ident, at.Symbolic.Annotation + " (" + f.Desc + ")",
		})
	}

	return findings
}

// ErrNothing is what Check returns when the repository has nothing for the
// kit to check.
var ErrNothing = errors.New("the repository has no workflow, GitHub action, Dependabot configuration or actionlint or zizmor settings")

// Check runs the kit's own checks over the files of the repository, which
// fsys holds.
func (k *Kit) Check(fsys fs.FS, p *Project, files []string) ([]Finding, error) {
	if !slices.ContainsFunc(files, func(f string) bool { return ZizmorInput(f) || toolSettings(f) }) {
		return nil, ErrNothing
	}

	var (
		findings []Finding
		problems []error
	)

	for _, file := range files {
		switch {
		case dependabot(file):
			findings = append(findings, Finding{
				file, 1, 1, "update-bot",
				"Dependabot version updates: the kit's pick for update pull requests is Renovate, self-hosted and run by the project's CI. " +
					"Move the settings to renovate.json and remove this file; Dependabot alerts and security updates need no file",
			})
		case toolSettings(file):
			findings = append(findings, Finding{
				file, 1, 1, "tool-settings",
				"the kit hands actionlint and zizmor the settings it renders, and this file is never read: put runner labels and " +
					"configuration variables in the github-actions section of agentic-kit.yaml, and each exception under its exceptions, with the reason",
			})
		case Workflow(file):
			data, err := fs.ReadFile(fsys, file)
			if err != nil {
				problems = append(problems, fmt.Errorf("read %s: %w", file, err))

				continue
			}

			findings = append(findings, timeouts(file, data)...)
		}
	}

	findings = slices.DeleteFunc(findings, func(f Finding) bool {
		r, _ := k.rule(f.Rule)

		return !r.On()
	})

	findings, unused := p.lift(findings, func(rule string) bool {
		return slices.ContainsFunc(k.Own, func(c Rule) bool { return c.Name == rule })
	})

	return sortFindings(findings), errors.Join(append(problems, unused...)...)
}

// timeouts reports each job of a workflow that runs steps and sets no
// timeout-minutes. A job that calls a reusable workflow takes none: GitHub
// refuses the key there. A workflow that does not parse is actionlint's to
// report.
func timeouts(file string, data []byte) []Finding {
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil || len(doc.Content) == 0 {
		return nil
	}

	jobs := value(doc.Content[0], "jobs")
	if jobs == nil || jobs.Kind != yaml.MappingNode {
		return nil
	}

	var findings []Finding

	for i := 0; i+1 < len(jobs.Content); i += 2 {
		name, job := jobs.Content[i], jobs.Content[i+1]
		if job.Kind != yaml.MappingNode || value(job, "uses") != nil || value(job, "timeout-minutes") != nil {
			continue
		}

		findings = append(findings, Finding{file, name.Line, name.Column, "timeout-minutes", fmt.Sprintf(
			"job %q sets no timeout-minutes, so a hung step holds the runner for 360 minutes: set it a little above the job's longest run", name.Value)})
	}

	return findings
}

// value returns the value of a key of a mapping, or nil.
func value(mapping *yaml.Node, key string) *yaml.Node {
	if mapping.Kind != yaml.MappingNode {
		return nil
	}

	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}

	// A key a YAML merge (<<: *defaults) brings in, which GitHub reads too.
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if merged := mapping.Content[i+1]; mapping.Content[i].Value == "<<" && merged.Kind == yaml.AliasNode {
			if found := value(merged.Alias, key); found != nil {
				return found
			}
		}
	}

	return nil
}
