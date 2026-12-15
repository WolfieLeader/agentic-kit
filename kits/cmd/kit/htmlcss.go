package main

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

	hc "github.com/WolfieLeader/agentic-kit/kits/html-css"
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
	kit     *hc.Kit
	project *hc.Project
	layers  []string
	// typescript says the project has a typescript section too: the
	// TypeScript kit then formats every file and checks pnpm and Node.js.
	typescript bool
	// node runs the project's tools, and checks pnpm and Node.js, as the
	// TypeScript kit does.
	node *tsProject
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

// htmlCSSProject reads the project's html-css section. A project with HTML or
// CSS files and no section fails; one with neither is skipped.
func (c *checker) htmlCSSProject() (*htmlProject, error) {
	root, err := os.OpenRoot(c.Module)
	if err != nil {
		return nil, fmt.Errorf("open the project folder: %w", err)
	}

	data, keys, err := projectFile(root)
	if err = errors.Join(err, root.Close()); err != nil {
		return nil, err
	}

	h := &htmlProject{typescript: slices.Contains(keys, "typescript"), node: &tsProject{dir: c.Module}}

	within, err := filepath.Rel(c.Dir, c.Module)
	if err != nil {
		return nil, fmt.Errorf("find the project in the repository: %w", err)
	}

	if within = filepath.ToSlash(within); within != "." {
		h.node.within = within + "/"
	}

	if !slices.Contains(keys, hc.Section) {
		found := h.node.files(c, webFile)
		if len(found) == 0 {
			return nil, step.Inapplicable(hc.ProjectFile + " has no " + hc.Section + " section, and the project has no HTML or CSS")
		}

		return nil, fmt.Errorf("%s has HTML or CSS and %s has no %s section: add one, for example\n\n%s:\n  baseline: widely",
			strings.Join(found[:min(len(found), 3)], ", "), hc.ProjectFile, hc.Section, hc.Section)
	}

	if h.project, err = hc.ParseProject(data); err != nil {
		return nil, err
	}

	if h.kit, err = hc.Built(); err != nil {
		return nil, fmt.Errorf("load the HTML and CSS kit: %w", err)
	}

	if h.layers, err = h.kit.LayersOf(h.project); err != nil {
		return nil, err
	}

	if h.node.kit, err = ts.Built(); err != nil {
		return nil, fmt.Errorf("load the TypeScript kit: %w", err)
	}

	return h, nil
}

// htmlOnly runs a step of the HTML and CSS kit.
func htmlOnly(run func(*checker, context.Context, *htmlProject) error) func(*checker, context.Context) error {
	return func(c *checker, ctx context.Context) error {
		h, err := c.htmlCSSProject()
		if err != nil {
			return err
		}

		return run(c, ctx, h)
	}
}

// files returns the project's files of a kind that a tool reads: not the
// generated ones, and with templates false, not the templates either.
func (h *htmlProject) files(c *checker, match func(string) bool, templates bool) []string {
	return h.node.files(c, func(file string) bool {
		return match(file) && !hc.Matches(h.project.Generated, file) && (templates || !hc.Matches(h.project.Templates, file))
	})
}

// args turns paths from the top of the repository into ones from the
// project folder, with ./ before each: a file called --fix is a file.
func (h *htmlProject) args(files []string) []string {
	out := make([]string, len(files))
	for i, f := range files {
		out[i] = "./" + strings.TrimPrefix(f, h.node.within)
	}

	return out
}

// htmlToolchain checks what the project holds against the kit: no refused
// tool, the pinned versions, no comment that turns a rule off, and the
// Tailwind stylesheet it names. Without a typescript section it also checks
// pnpm and Node.js as the TypeScript kit does.
func (c *checker) htmlToolchain(ctx context.Context, h *htmlProject) error {
	problems := []error{
		h.refusedFiles(c),
		h.manifest(c),
		c.JudgeLines(h.files(c, cssFile, true), stylelintDisable),
		c.JudgeLines(h.files(c, htmlFile, true), htmlValidateDisable),
	}

	if s := h.project.Tailwind; s != "" && !slices.Contains(c.Files, h.node.within+path.Clean(s)) {
		problems = append(problems, fmt.Errorf("%s names %s as the Tailwind stylesheet, and the project has no such file", hc.ProjectFile, s))
	}

	if !h.typescript {
		problems = append(problems, h.node.workspace(), h.node.node(ctx))
	}

	return errors.Join(problems...)
}

// refusedFiles finds the files of refused tools.
func (h *htmlProject) refusedFiles(c *checker) error {
	var problems []error

	for _, r := range h.kit.Toolchain.Refused {
		if !slices.ContainsFunc(r.Layers, func(l string) bool { return slices.Contains(h.layers, l) }) && len(r.Layers) > 0 {
			continue
		}

		for _, file := range h.node.files(c, func(file string) bool { return refusedFile(r.Files, file) }) {
			problems = append(problems, fmt.Errorf("%s: %s", file, r.Message()))
		}
	}

	return errors.Join(problems...)
}

// manifest checks the root package.json: no refused package, and the kit's
// packages pinned for the project's layers.
func (h *htmlProject) manifest(c *checker) error {
	file := h.node.within + "package.json"
	if !slices.Contains(c.Files, file) {
		return fmt.Errorf("%s is missing: the HTML and CSS kit runs its tools from the project's root package.json", file)
	}

	data, err := os.ReadFile(filepath.Join(c.Dir, filepath.FromSlash(file)))
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}

	var m manifest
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
		if want := "pnpm@" + h.node.kit.Toolchain.PNPM; m.PackageManager != want && !strings.HasPrefix(m.PackageManager, want+"+") {
			problems = append(problems, fmt.Errorf("%s: packageManager is %q: set it to %q", file, m.PackageManager, want))
		}
	}

	return errors.Join(problems...)
}

// pins checks that the manifest pins the kit's packages for the project's
// layers, each at the kit's version.
func (h *htmlProject) pins(file string, m *manifest) []error {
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
		"stylelint disable", "exceptions in the html-css section of "+hc.ProjectFile))
	htmlValidateDisable = step.EachLine(step.Refused(regexp.MustCompile(`<!--\s*\[?\s*html-validate-`),
		"html-validate directive", "exceptions in the html-css section of "+hc.ProjectFile))
)

// htmlFormat checks that oxfmt leaves the HTML and CSS as they are. A project
// with a typescript section has them checked by the TypeScript kit's oxfmt
// step, with the same configuration.
func (c *checker) htmlFormat(ctx context.Context, h *htmlProject) error {
	return c.runFormat(ctx, h, "--check")
}

func (c *checker) htmlFormatFix(ctx context.Context, h *htmlProject) error {
	return c.runFormat(ctx, h, "--write")
}

func (c *checker) runFormat(ctx context.Context, h *htmlProject, mode string) error {
	if h.typescript {
		return step.Inapplicable("the TypeScript kit's oxfmt step formats them")
	}

	files := h.files(c, func(f string) bool { return cssFile(f) || htmlFile(f) }, true)
	if len(files) == 0 {
		return step.Inapplicable("the project has no HTML or CSS")
	}

	return h.node.run(ctx, nil, "oxfmt", append([]string{mode, "-c", ts.OxfmtConfig, "--disable-nested-config"}, h.args(files)...)...)
}

// htmlCSSSection reads the html-css section, when the project file has one,
// for the TypeScript kit's oxfmt configuration.
func htmlCSSSection(data []byte) (*hc.Project, error) {
	var top map[string]yaml.Node
	if err := yaml.Unmarshal(data, &top); err != nil {
		return nil, fmt.Errorf("parse %s: %w", hc.ProjectFile, err)
	}

	if _, ok := top[hc.Section]; !ok {
		return &hc.Project{}, nil
	}

	return hc.ParseProject(data)
}

// syncHTMLCSS renders the HTML and CSS kit's files and writes them, or with
// check compares them: stylelint's configuration, and oxfmt's when the
// project has no typescript section to render it.
func syncHTMLCSS(root *os.Root, typescript, check bool, out io.Writer) error {
	data, err := root.ReadFile(hc.ProjectFile)
	if err != nil {
		return fmt.Errorf("read %s: %w", hc.ProjectFile, err)
	}

	p, err := hc.ParseProject(data)
	if err != nil {
		return err
	}

	k, err := hc.Built()
	if err != nil {
		return fmt.Errorf("load the HTML and CSS kit: %w", err)
	}

	stylelint, err := k.Stylelint(p)
	if err != nil {
		return err
	}

	err = step.SyncMarked(root, hc.StylelintConfig, hc.ConfigMarker, stylelint, check, out)

	if !typescript {
		t, loadErr := ts.Built()
		if loadErr != nil {
			return errors.Join(err, fmt.Errorf("load the TypeScript kit: %w", loadErr))
		}

		format, renderErr := t.FormatConfig(p.FormatOptions(), p.Generated)
		if renderErr != nil {
			return errors.Join(err, renderErr)
		}

		err = errors.Join(err, syncFile(root, ts.OxfmtConfig, format, check, out))
	}

	return err
}
