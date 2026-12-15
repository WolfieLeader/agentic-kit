package htmlcss

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
	ts "github.com/WolfieLeader/agentic-kit/kits/typescript"
	"go.yaml.in/yaml/v4"
)

// The HTML and CSS kit's steps run in a folder whose project has HTML or CSS
// files, and fail closed: such files without an html-css section in
// agentic-kit.yaml fail every step. Like the TypeScript kit's, they run the
// tools the project installs with pnpm, from its node_modules.

// htmlProject is what the HTML and CSS steps read.
type htmlProject struct {
	kit     *Kit
	project *Project
	layers  []string
	// typescript says the project has a typescript section too: the
	// TypeScript kit then formats every file and checks pnpm and Node.js.
	typescript bool
	// node runs the project's tools, and checks pnpm and Node.js, as the
	// TypeScript kit does.
	node *ts.Folder
}

// cssExtensions and htmlExtensions name the files the kit checks;
// styleExtensions add the preprocessors it refuses, which still make the
// project one with CSS.
var (
	cssExtensions   = []string{".css"}
	htmlExtensions  = []string{".html", ".htm"}
	styleExtensions = []string{".scss", ".sass", ".less", ".styl"}
)

func cssFile(file string) bool  { return slices.Contains(cssExtensions, path.Ext(file)) }
func htmlFile(file string) bool { return slices.Contains(htmlExtensions, path.Ext(file)) }

func webFile(file string) bool {
	return cssFile(file) || htmlFile(file) || slices.Contains(styleExtensions, path.Ext(file))
}

// load reads the project's html-css section. A project with HTML or CSS
// files and no section fails; one with neither is skipped.
func load(r *step.Repo) (*htmlProject, error) {
	data, keys, err := r.Sections()
	if err != nil {
		return nil, err
	}

	h := &htmlProject{typescript: slices.Contains(keys, "typescript")}

	if h.node, err = ts.NewFolder(r); err != nil {
		return nil, err
	}

	if !slices.Contains(keys, Section) {
		found := h.node.Files(r, webFile)
		if len(found) == 0 {
			return nil, step.Inapplicable(ProjectFile + " has no " + Section + " section, and the project has no HTML or CSS")
		}

		return nil, fmt.Errorf("%s has HTML or CSS and %s has no %s section: add one, for example\n\n%s:\n  baseline: widely",
			strings.Join(found[:min(len(found), 3)], ", "), ProjectFile, Section, Section)
	}

	if h.project, err = ParseProject(data); err != nil {
		return nil, err
	}

	if h.kit, err = Built(); err != nil {
		return nil, fmt.Errorf("load the HTML and CSS kit: %w", err)
	}

	if h.layers, err = h.kit.LayersOf(h.project); err != nil {
		return nil, err
	}

	return h, nil
}

// only runs a step of the HTML and CSS kit.
func only(ctx context.Context, r *step.Repo, run func(context.Context, *step.Repo, *htmlProject) error) error {
	h, err := load(r)
	if err != nil {
		return err
	}

	return run(ctx, r, h)
}

// CheckToolchain is the html-css toolchain step.
func CheckToolchain(ctx context.Context, r *step.Repo) error { return only(ctx, r, toolchain) }

// Format is the html-css format step.
func Format(ctx context.Context, r *step.Repo) error { return only(ctx, r, format) }

// FormatFix is the html-css format step of kit fix.
func FormatFix(ctx context.Context, r *step.Repo) error { return only(ctx, r, formatFix) }

// Stylelint is the stylelint step.
func Stylelint(ctx context.Context, r *step.Repo) error { return only(ctx, r, stylelint) }

// HTMLValidate is the html-validate step.
func HTMLValidate(ctx context.Context, r *step.Repo) error { return only(ctx, r, htmlValidate) }

// files returns the project's files of a kind that a tool reads: not the
// generated ones, and with templates false, not the templates either.
func (h *htmlProject) files(r *step.Repo, match func(string) bool, templates bool) []string {
	return h.node.Files(r, func(file string) bool {
		return match(file) && !Matches(h.project.Generated, file) && (templates || !Matches(h.project.Templates, file))
	})
}

// args turns paths from the top of the repository into ones from the
// project folder, with ./ before each: a file called --fix is a file.
func (h *htmlProject) args(files []string) []string {
	out := make([]string, len(files))
	for i, f := range files {
		out[i] = "./" + strings.TrimPrefix(f, h.node.Within)
	}

	return out
}

// toolchain checks what the project holds against the kit: no refused
// tool, the pinned versions, no comment that turns a rule off, and the
// Tailwind stylesheet it names. Without a typescript section it also checks
// pnpm and Node.js as the TypeScript kit does.
func toolchain(ctx context.Context, r *step.Repo, h *htmlProject) error {
	problems := []error{
		h.refusedFiles(r),
		h.manifest(r),
		r.JudgeLines(h.files(r, cssFile, true), stylelintDisable),
		r.JudgeLines(h.files(r, htmlFile, true), htmlValidateDisable),
	}

	if s := h.project.Tailwind; s != "" && !slices.Contains(r.Files, h.node.Within+path.Clean(s)) {
		problems = append(problems, fmt.Errorf("%s names %s as the Tailwind stylesheet, and the project has no such file", ProjectFile, s))
	}

	if !h.typescript {
		problems = append(problems, h.node.Workspace(), h.node.Node(ctx))
	}

	return errors.Join(problems...)
}

// refusedFiles finds the files of refused tools.
func (h *htmlProject) refusedFiles(r *step.Repo) error {
	var problems []error

	for _, ref := range h.kit.Toolchain.Refused {
		if !slices.ContainsFunc(ref.Layers, func(l string) bool { return slices.Contains(h.layers, l) }) && len(ref.Layers) > 0 {
			continue
		}

		for _, file := range h.node.Files(r, func(file string) bool { return ts.RefusedFile(ref.Files, file) }) {
			problems = append(problems, fmt.Errorf("%s: %s", file, ref.Message()))
		}
	}

	return errors.Join(problems...)
}

// manifest checks the root package.json: no refused package, and the kit's
// packages pinned for the project's layers.
func (h *htmlProject) manifest(r *step.Repo) error {
	file := h.node.Within + "package.json"
	if !slices.Contains(r.Files, file) {
		return fmt.Errorf("%s is missing: the HTML and CSS kit runs its tools from the project's root package.json", file)
	}

	data, err := os.ReadFile(filepath.Join(r.Dir, filepath.FromSlash(file)))
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}

	var m ts.Manifest
	if err = json.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}

	var problems []error

	for _, deps := range []map[string]string{m.Dependencies, m.Dev, m.Optional, m.Peer} {
		for _, name := range slices.Sorted(maps.Keys(deps)) {
			if why := h.kit.RefusedPackage(h.layers, name); why != "" {
				problems = append(problems, fmt.Errorf("%s: %s: %s", file, name, why))
			}
		}
	}

	problems = append(problems, h.pins(file, &m)...)

	if !h.typescript {
		if want := "pnpm@" + h.node.Kit.Toolchain.PNPM; m.PackageManager != want && !strings.HasPrefix(m.PackageManager, want+"+") {
			problems = append(problems, fmt.Errorf("%s: packageManager is %q: set it to %q", file, m.PackageManager, want))
		}
	}

	return errors.Join(problems...)
}

// pins checks that the manifest pins the kit's packages for the project's
// layers, each at the kit's version.
func (h *htmlProject) pins(file string, m *ts.Manifest) []error {
	var problems []error

	for _, p := range h.kit.Toolchain.Packages {
		if len(p.Layers) > 0 && !slices.ContainsFunc(p.Layers, func(l string) bool { return slices.Contains(h.layers, l) }) {
			continue
		}

		have, dev := m.Dev[p.Name]
		if !dev {
			have = m.Dependencies[p.Name]
		}

		switch {
		case have == "":
			problems = append(problems, fmt.Errorf("%s: add %s@%s to devDependencies: %s", file, p.Name, p.Version, p.Why))
		case have != p.Version:
			problems = append(problems, fmt.Errorf("%s: %s is %q: pin it at %s", file, p.Name, have, p.Version))
		}
	}

	return problems
}

// stylelint 18.2.0 reads stylelint-disable and stylelint-enable comments, and
// html-validate 11.29.0 its html-validate- directives with or without
// brackets (docs/usage/inline-config.md). An exception in agentic-kit.yaml
// lifts a rule for named files, with a reason.
var (
	stylelintDisable = step.EachLine(step.Refused(regexp.MustCompile(`/\*\s*stylelint-(?:disable|enable)`),
		"stylelint disable", "exceptions in the html-css section of "+ProjectFile))
	htmlValidateDisable = step.EachLine(step.Refused(regexp.MustCompile(`<!--\s*\[?\s*html-validate-`),
		"html-validate directive", "exceptions in the html-css section of "+ProjectFile))
)

// format checks that oxfmt leaves the HTML and CSS as they are. A project
// with a typescript section has them checked by the TypeScript kit's oxfmt
// step, with the same configuration.
func format(ctx context.Context, r *step.Repo, h *htmlProject) error {
	return runFormat(ctx, r, h, "--check")
}

func formatFix(ctx context.Context, r *step.Repo, h *htmlProject) error {
	return runFormat(ctx, r, h, "--write")
}

func runFormat(ctx context.Context, r *step.Repo, h *htmlProject, mode string) error {
	if h.typescript {
		return step.Inapplicable("the TypeScript kit's oxfmt step formats them")
	}

	files := h.files(r, func(f string) bool { return cssFile(f) || htmlFile(f) }, true)
	if len(files) == 0 {
		return step.Inapplicable("the project has no HTML or CSS")
	}

	return h.node.Run(ctx, nil, "oxfmt", append([]string{mode, "-c", ts.OxfmtConfig, "--disable-nested-config"}, h.args(files)...)...)
}

// ParseSection reads the html-css section, when the project file has one,
// for the TypeScript kit's oxfmt configuration.
func ParseSection(data []byte) (*Project, error) {
	var top map[string]yaml.Node
	if err := yaml.Unmarshal(data, &top); err != nil {
		return nil, fmt.Errorf("parse %s: %w", ProjectFile, err)
	}

	if _, ok := top[Section]; !ok {
		return &Project{}, nil
	}

	return ParseProject(data)
}

// Sync renders the HTML and CSS kit's files and writes them, or with
// check compares them: stylelint's configuration, and oxfmt's when the
// project has no typescript section to render it.
func Sync(root *os.Root, typescript, check bool, out io.Writer) error {
	data, err := root.ReadFile(ProjectFile)
	if err != nil {
		return fmt.Errorf("read %s: %w", ProjectFile, err)
	}

	p, err := ParseProject(data)
	if err != nil {
		return err
	}

	k, err := Built()
	if err != nil {
		return fmt.Errorf("load the HTML and CSS kit: %w", err)
	}

	config, err := k.Stylelint(p)
	if err != nil {
		return err
	}

	err = step.SyncMarked(root, StylelintConfig, ConfigMarker, config, check, out)

	if !typescript {
		t, loadErr := ts.Built()
		if loadErr != nil {
			return errors.Join(err, fmt.Errorf("load the TypeScript kit: %w", loadErr))
		}

		format, renderErr := t.FormatConfig(p.FormatOptions(), p.Generated)
		if renderErr != nil {
			return errors.Join(err, renderErr)
		}

		err = errors.Join(err, step.SyncMarked(root, ts.OxfmtConfig, ts.ConfigMarker, format, check, out))
	}

	return err
}

// htmlValidate runs the rules the kit decides over the project's static HTML:
// every .html file that is not a template or generated. Its configuration is
// rendered for each run, so no file on disk can drift from agentic-kit.yaml;
// files whose exceptions lift the same rules share a run.
func htmlValidate(ctx context.Context, r *step.Repo, h *htmlProject) error {
	files := h.files(r, htmlFile, false)
	if len(files) == 0 {
		return step.Inapplicable("the project has no static HTML")
	}

	groups := map[string][]string{}
	lifted := map[string][]string{}

	for _, file := range files {
		rules := h.kit.Lifted(h.project, strings.TrimPrefix(file, h.node.Within))
		key := strings.Join(rules, ",")
		groups[key] = append(groups[key], file)
		lifted[key] = rules
	}

	dir, err := os.MkdirTemp("", "kit-html-validate-")
	if err != nil {
		return fmt.Errorf("make a folder for html-validate's configuration: %w", err)
	}

	var problems []error

	for i, key := range slices.Sorted(maps.Keys(groups)) {
		config, renderErr := h.kit.HTMLValidate(h.project, lifted[key])
		if renderErr != nil {
			problems = append(problems, renderErr)

			break
		}

		file := filepath.Join(dir, fmt.Sprintf("config-%d.json", i))
		if err = os.WriteFile(file, config, 0o600); err != nil {
			problems = append(problems, fmt.Errorf("write html-validate's configuration: %w", err))

			break
		}

		args := append([]string{"--config", file, "--max-warnings", "0"}, h.args(groups[key])...)
		problems = append(problems, h.node.Run(ctx, []string{"NO_COLOR=1"}, "html-validate", args...))
	}

	return errors.Join(append(problems, os.RemoveAll(dir))...)
}

// stylelint runs the rules the kit decides over the project's CSS, with the
// configuration kit sync renders. --ignore-disables makes a disable comment
// that slipped past the toolchain step turn nothing off, and every rule that
// is on reports at error.
func stylelint(ctx context.Context, r *step.Repo, h *htmlProject) error {
	files := h.files(r, cssFile, true)
	if len(files) == 0 {
		return step.Inapplicable("the project has no CSS")
	}

	args := append([]string{"--config", StylelintConfig, "--ignore-disables", "--max-warnings", "0", "--no-color"}, h.args(files)...)

	return h.node.Run(ctx, nil, "stylelint", args...)
}
