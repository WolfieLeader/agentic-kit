package main

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/WolfieLeader/agentic-kit/harness"
	ts "github.com/WolfieLeader/agentic-kit/kits/typescript"
	"go.yaml.in/yaml/v4"
)

// The TypeScript kit's steps run in a folder whose agentic-kit.yaml has a
// typescript section: the folder of the project's root package.json. They
// run the tools the project installs, from its node_modules, at the versions
// the kit pins: pnpm install puts them there, and the toolchain step fails
// when a pin differs.

// tsProject is what the TypeScript steps read: the kit, the project's
// section, its layers, and where it is.
type tsProject struct {
	kit     *ts.Kit
	project *ts.Project
	layers  []string
	// dir is the project folder. within is its path from the top of the
	// repository, "" at the top, with a slash after it otherwise.
	dir, within string
}

// typescriptProject reads the project's typescript section, or returns
// inapplicable when it has none.
func (c *checker) typescriptProject() (*tsProject, error) {
	root, err := os.OpenRoot(c.module)
	if err != nil {
		return nil, fmt.Errorf("open the project folder: %w", err)
	}

	data, keys, err := projectFile(root)
	if err = errors.Join(err, root.Close()); err != nil {
		return nil, err
	}

	if !slices.Contains(keys, "typescript") {
		return nil, inapplicable(ts.ProjectFile + " has no typescript section")
	}

	t := &tsProject{dir: c.module}

	if t.project, err = ts.ParseProject(data); err != nil {
		return nil, err
	}

	if t.kit, err = ts.Built(); err != nil {
		return nil, fmt.Errorf("load the TypeScript kit: %w", err)
	}

	if t.layers, err = t.kit.LayersOf(t.project); err != nil {
		return nil, err
	}

	within, err := filepath.Rel(c.repo, c.module)
	if err != nil {
		return nil, fmt.Errorf("find the project in the repository: %w", err)
	}

	if within = filepath.ToSlash(within); within != "." {
		t.within = within + "/"
	}

	return t, nil
}

// tsOnly runs a step of the TypeScript kit in a project with a typescript
// section, and skips it in any other.
func tsOnly(run func(*checker, context.Context, *tsProject) error) func(*checker, context.Context) error {
	return func(c *checker, ctx context.Context) error {
		t, err := c.typescriptProject()
		if err != nil {
			return err
		}

		return run(c, ctx, t)
	}
}

// files returns the project's files that match, as paths from the top of the
// repository. Test data and installed packages are not the project's code.
func (t *tsProject) files(c *checker, match func(string) bool) []string {
	return c.matched(func(file string) bool {
		rest, ok := strings.CutPrefix(file, t.within)
		parts := strings.Split(rest, "/")

		return ok && match(rest) && !slices.Contains(parts, "testdata") && !slices.Contains(parts, "node_modules")
	})
}

// bin returns the path of a tool the project installs.
func (t *tsProject) bin(name string) (string, error) {
	file := filepath.Join(t.dir, "node_modules", ".bin", name)
	if _, err := os.Stat(file); err != nil {
		return "", fmt.Errorf("%s is not in node_modules/.bin: run pnpm install", name)
	}

	return file, nil
}

// run runs a tool the project installs, in the project folder.
func (t *tsProject) run(ctx context.Context, env []string, name string, args ...string) error {
	file, err := t.bin(name)
	if err != nil {
		return err
	}

	stdout, stderr, err := execute(ctx, t.dir, "", env, file, args...)
	if err != nil {
		return failure(stdout, stderr, err)
	}

	return nil
}

// lintEnv points oxlint at the type-aware backend the kit pins. oxlint 1.98.0
// runs the program OXLINT_TSGOLINT_PATH names, and without it looks for
// tsrs-lint or tsgolint (the strings of @oxlint/binding-darwin-arm64@1.98.0):
// oxlint-tsgolint, which pnpm installs as oxlint's peer, would do.
func (t *tsProject) lintEnv() []string {
	return []string{"OXLINT_TSGOLINT_PATH=" + filepath.Join(t.dir, "node_modules", ".bin", "tsrs-lint")}
}

func (c *checker) oxfmt(ctx context.Context, t *tsProject) error {
	return t.run(ctx, nil, "oxfmt", "--check", "-c", ts.OxfmtConfig, "--disable-nested-config")
}

func (c *checker) oxfmtFix(ctx context.Context, t *tsProject) error {
	return t.run(ctx, nil, "oxfmt", "--write", "-c", ts.OxfmtConfig, "--disable-nested-config")
}

func (c *checker) oxlint(ctx context.Context, t *tsProject) error {
	return t.run(ctx, t.lintEnv(), "oxlint", "-c", ts.OxlintConfig, "--disable-nested-config")
}

func (c *checker) oxlintFix(ctx context.Context, t *tsProject) error {
	return t.run(ctx, t.lintEnv(), "oxlint", "-c", ts.OxlintConfig, "--disable-nested-config", "--fix")
}

// typeCheck checks the types of every TypeScript project of the repository's
// project: each tsconfig.json. The Effect style checks with @effect/tsgo,
// which adds the Effect diagnostics to the checker's own.
func (c *checker) typeCheck(ctx context.Context, t *tsProject) error {
	configs := t.files(c, func(file string) bool { return path.Base(file) == "tsconfig.json" })
	if len(configs) == 0 {
		return errors.New("the project has no tsconfig.json: write one that extends ./" + ts.TsconfigBase)
	}

	name, args := "tsrs", []string{"--noEmit", "-p"}
	if slices.Contains(t.layers, "effect") {
		name, args = "effect-tsgo", []string{"tsrs", "--noEmit", "-p"}
	}

	var problems []error

	for _, config := range configs {
		if err := t.run(ctx, nil, name, append(args, "./"+strings.TrimPrefix(config, t.within))...); err != nil {
			problems = append(problems, fmt.Errorf("%s:\n%w", config, err))
		}
	}

	return errors.Join(problems...)
}

// vitestReport is the part of Vitest's JSON report the kit reads
// (packages/vitest/src/node/reporters/json.ts at v5.1.2).
type vitestReport struct {
	Total         int `json:"numTotalTests"`
	Pending       int `json:"numPendingTests"`
	Todo          int `json:"numTodoTests"`
	PendingSuites int `json:"numPendingTestSuites"`
	Files         []struct {
		Name string `json:"name"`
	} `json:"testResults"`
}

// testFile reports whether Vitest's default include names the file: a
// .test or .spec file of JavaScript or TypeScript.
var testFile = regexp.MustCompile(`\.(?:test|spec)\.(?:ts|tsx|mts|cts|js|jsx|mjs|cjs)$`)

// vitest runs the tests in testZone, with CI set: Vitest then fails a test
// marked only, and --update=none writes no snapshot. A run passes only when
// tests ran, none and no suite was skipped or left to do, and every test file
// of the project ran: a skipped test, or a file no run includes, is a test
// that cannot fail.
func (c *checker) vitest(ctx context.Context, t *tsProject) error {
	dir, err := os.MkdirTemp("", "kit-vitest-")
	if err != nil {
		return fmt.Errorf("make a folder for the report: %w", err)
	}

	err = t.run(ctx, []string{"TZ=" + testZone, "CI=true"}, "vitest", "run",
		"--reporter=dot", "--reporter=json", "--outputFile.json="+filepath.Join(dir, vitestFile), "--update=none")

	var r *vitestReport
	if err == nil {
		r, err = readVitest(dir)
	}

	if err == nil {
		err = c.judgeVitest(t, r)
	}

	return errors.Join(err, os.RemoveAll(dir))
}

// vitestFile is where Vitest writes its report, in a folder of the run's own.
const vitestFile = "report.json"

func readVitest(dir string) (*vitestReport, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("read Vitest's report: %w", err)
	}

	data, err := root.ReadFile(vitestFile)
	if err = errors.Join(err, root.Close()); err != nil {
		return nil, fmt.Errorf("read Vitest's report: %w", err)
	}

	var r vitestReport
	if err = json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("read Vitest's report: %w", err)
	}

	return &r, nil
}

func (c *checker) judgeVitest(t *tsProject, r *vitestReport) error {
	switch {
	case r.Total == 0:
		return errors.New("vitest ran no test: a project's test run holds tests")
	case r.Pending > 0 || r.Todo > 0 || r.PendingSuites > 0:
		return fmt.Errorf("vitest skipped %d tests and %d suites, and left %d to do: run every test, or remove it", r.Pending, r.PendingSuites, r.Todo)
	}

	ran := map[string]bool{}

	for _, f := range r.Files {
		if rel, err := filepath.Rel(c.repo, f.Name); err == nil {
			ran[filepath.ToSlash(rel)] = true
		}
	}

	var unrun []string

	for _, file := range t.files(c, testFile.MatchString) {
		if !ran[file] {
			unrun = append(unrun, file)
		}
	}

	if len(unrun) > 0 {
		return fmt.Errorf("vitest ran no test of these files: include them in the test run, or remove them:\n%s", strings.Join(unrun, "\n"))
	}

	return nil
}

// tsToolchain checks what the project holds against the kit: no refused
// tool, the pinned versions, pnpm's settings, tsconfig files that build on
// the kit's, the Node.js the kit pins, and no comment that turns a lint rule
// off.
func (c *checker) tsToolchain(ctx context.Context, t *tsProject) error {
	return errors.Join(
		t.refusedFiles(c),
		t.manifests(c),
		t.workspace(),
		t.tsconfigs(c),
		t.node(ctx),
		c.judgeLines(t.files(c, jsSource), lintDisable),
	)
}

// refusedFiles finds the files of refused tools.
func (t *tsProject) refusedFiles(c *checker) error {
	var problems []error

	for _, r := range t.kit.Toolchain.Refused {
		for _, file := range t.files(c, func(file string) bool { return refusedFile(r.Files, file) }) {
			problems = append(problems, fmt.Errorf("%s: %s", file, r.Message()))
		}
	}

	return errors.Join(problems...)
}

// refusedFile reports whether a glob matches the file: its path, or its
// name when the glob has no slash.
func refusedFile(globs []string, file string) bool {
	return slices.ContainsFunc(globs, func(glob string) bool {
		name := file
		if !strings.Contains(glob, "/") {
			name = path.Base(file)
		}

		matched, err := path.Match(glob, name)

		return err == nil && matched
	})
}

// manifest is the part of a package.json the kit reads.
type manifest struct {
	PackageManager string            `json:"packageManager"`
	Dependencies   map[string]string `json:"dependencies"`
	Dev            map[string]string `json:"devDependencies"`
	Optional       map[string]string `json:"optionalDependencies"`
	Peer           map[string]string `json:"peerDependencies"`
}

// manifests checks every package.json of the project: no package of a
// refused tool or that a pick refuses, and the kit's packages at their
// pinned versions. The root one names pnpm
// and every package the project's layers need.
func (t *tsProject) manifests(c *checker) error {
	var problems []error

	root := t.within + "package.json"

	files := t.files(c, func(file string) bool { return path.Base(file) == "package.json" })
	if !slices.Contains(files, root) {
		return fmt.Errorf("%s is missing: the TypeScript kit runs next to the project's root package.json", root)
	}

	for _, file := range files {
		data, err := os.ReadFile(filepath.Join(c.repo, filepath.FromSlash(file)))
		if err != nil {
			return fmt.Errorf("read %s: %w", file, err)
		}

		var m manifest
		if err = json.Unmarshal(data, &m); err != nil {
			problems = append(problems, fmt.Errorf("read %s: %w", file, err))

			continue
		}

		problems = append(problems, t.checkManifest(file, &m, file == root)...)
	}

	return errors.Join(problems...)
}

func (t *tsProject) checkManifest(file string, m *manifest, top bool) []error {
	var problems []error

	tc := t.kit.Toolchain
	pinned := slices.Concat(tc.Packages, tc.Optional)

	for _, deps := range []map[string]string{m.Dependencies, m.Dev, m.Optional, m.Peer} {
		for _, name := range slices.Sorted(maps.Keys(deps)) {
			if why := t.kit.RefusedPackage(t.layers, t.project.Style, name); why != "" {
				problems = append(problems, fmt.Errorf("%s: %s: %s", file, name, why))
			}
		}
	}

	problems = append(problems, pinErrors(file, m, pinned)...)

	if !top {
		return problems
	}

	for _, p := range tc.Packages {
		_, dep := m.Dependencies[p.Name]
		_, dev := m.Dev[p.Name]

		if !dep && !dev && (len(p.Layers) == 0 || slices.ContainsFunc(p.Layers, func(l string) bool { return slices.Contains(t.layers, l) })) {
			problems = append(problems, fmt.Errorf("%s: add %s@%s to devDependencies: %s", file, p.Name, p.Version, p.Why))
		}
	}

	if want := "pnpm@" + tc.PNPM; m.PackageManager != want && !strings.HasPrefix(m.PackageManager, want+"+") {
		problems = append(problems, fmt.Errorf("%s: packageManager is %q: set it to %q", file, m.PackageManager, want))
	}

	return problems
}

// pinErrors returns each of the kit's packages a manifest names at another
// version. A peer range is the library's promise to its users, not a pin.
func pinErrors(file string, m *manifest, pinned []ts.Package) []error {
	var problems []error

	for _, deps := range []map[string]string{m.Dependencies, m.Dev, m.Optional} {
		for _, p := range pinned {
			if have, ok := deps[p.Name]; ok && have != p.Version {
				problems = append(problems, fmt.Errorf("%s: %s is %q: pin it at %s", file, p.Name, have, p.Version))
			}
		}
	}

	return problems
}

// workspaceFile holds pnpm's settings for the project.
const workspaceFile = "pnpm-workspace.yaml"

// workspace checks that pnpm-workspace.yaml holds every pnpm setting of the
// kit at its value.
func (t *tsProject) workspace() error {
	data, err := os.ReadFile(filepath.Join(t.dir, workspaceFile))
	if errors.Is(err, fs.ErrNotExist) {
		data, err = nil, nil
	}

	if err != nil {
		return fmt.Errorf("read %s: %w", workspaceFile, err)
	}

	var settings map[string]any
	if err = yaml.Unmarshal(data, &settings); err != nil {
		return fmt.Errorf("read %s: %w", workspaceFile, err)
	}

	var wrong []string

	for _, s := range t.kit.Toolchain.Settings {
		if have, ok := settings[s.Name]; !ok || !reflect.DeepEqual(have, s.Value) {
			value := fmt.Sprint(s.Value)
			if text, isText := s.Value.(string); isText {
				value = strconv.Quote(text)
			}

			wrong = append(wrong, "  "+s.Name+": "+value+"  # "+s.Why)
		}
	}

	if len(wrong) > 0 {
		return fmt.Errorf("%s%s needs these settings:\n%s", t.within, workspaceFile, strings.Join(wrong, "\n"))
	}

	return nil
}

// tsconfigs checks every tsconfig file of the project: it extends the kit's,
// through others of the project, and sets none of the kit's compiler options
// to another value. A list the kit sets may gain values.
func (t *tsProject) tsconfigs(c *checker) error {
	rendered, err := t.kit.Tsconfig(t.project)
	if err != nil {
		return err
	}

	var kitConfig tsconfig
	if err = json.Unmarshal(withoutComments(rendered), &kitConfig); err != nil {
		return fmt.Errorf("read the kit's tsconfig: %w", err)
	}

	configs := map[string]*tsconfig{}

	var problems []error

	for _, file := range t.files(c, tsconfigFile) {
		data, readErr := os.ReadFile(filepath.Join(c.repo, filepath.FromSlash(file)))
		if readErr != nil {
			return fmt.Errorf("read %s: %w", file, readErr)
		}

		var config tsconfig
		if err = json.Unmarshal(withoutComments(data), &config); err != nil {
			problems = append(problems, fmt.Errorf("read %s: %w", file, err))

			continue
		}

		configs[file] = &config
		problems = append(problems, loosened(file, config.Options, kitConfig.Options)...)

		// A tsconfig's files replace those of the one it extends.
		if len(config.Files) > 0 && !slices.ContainsFunc(config.Files, func(f string) bool { return path.Join(path.Dir(file), f) == t.within+ts.LocalTimeTypes }) {
			problems = append(problems, fmt.Errorf("%s: files leaves out the kit's ./%s: list it, or use include", file, ts.LocalTimeTypes))
		}
	}

	for _, file := range slices.Sorted(maps.Keys(configs)) {
		if !t.extendsKit(file, configs, 0) {
			problems = append(problems, fmt.Errorf("%s does not extend ./%s: extend it, or a tsconfig of the project that does", file, ts.TsconfigBase))
		}
	}

	return errors.Join(problems...)
}

// tsconfig is the part of a tsconfig file the kit reads.
type tsconfig struct {
	Extends jsontext.Value            `json:"extends"`
	Options map[string]jsontext.Value `json:"compilerOptions"`
	Files   []string                  `json:"files"`
}

func tsconfigFile(file string) bool {
	name := path.Base(file)

	return name != ts.TsconfigBase && strings.HasPrefix(name, "tsconfig") && strings.HasSuffix(name, ".json")
}

// loosened returns each compiler option a tsconfig sets to another value
// than the kit's.
func loosened(file string, options, kitOptions map[string]jsontext.Value) []error {
	var problems []error

	for _, name := range slices.Sorted(maps.Keys(options)) {
		want, set := kitOptions[name]
		if !set || sameOption(options[name], want) {
			continue
		}

		problems = append(problems, fmt.Errorf("%s: compilerOptions.%s is %s, and the kit sets %s: change %s, not the option",
			file, name, compact(options[name]), compact(want), ts.ProjectFile))
	}

	return problems
}

// sameOption reports whether a value keeps the kit's: the same value, or a
// list that holds every value of the kit's list.
func sameOption(have, want jsontext.Value) bool {
	var h, w any
	if json.Unmarshal(have, &h) != nil || json.Unmarshal(want, &w) != nil {
		return false
	}

	hl, hIsList := h.([]any)
	wl, wIsList := w.([]any)

	if hIsList && wIsList {
		return !slices.ContainsFunc(wl, func(v any) bool {
			return !slices.ContainsFunc(hl, func(x any) bool { return reflect.DeepEqual(v, x) })
		})
	}

	return reflect.DeepEqual(h, w)
}

func compact(v jsontext.Value) string {
	c := v.Clone()
	if c.Compact() != nil {
		return string(v)
	}

	return string(c)
}

// maxExtends is how deep a chain of tsconfig files is followed.
const maxExtends = 10

// extendsKit reports whether a tsconfig extends the kit's, directly or
// through tsconfig files of the project.
func (t *tsProject) extendsKit(file string, configs map[string]*tsconfig, depth int) bool {
	config, ok := configs[file]
	if !ok || depth > maxExtends {
		return false
	}

	var targets []string

	var one string
	if json.Unmarshal(config.Extends, &one) == nil {
		targets = []string{one}
	} else if json.Unmarshal(config.Extends, &targets) != nil {
		return false
	}

	for _, target := range targets {
		if !strings.HasPrefix(target, "./") && !strings.HasPrefix(target, "../") {
			continue
		}

		next := path.Join(path.Dir(file), target)
		if !strings.HasSuffix(next, ".json") {
			next += ".json"
		}

		if next == t.within+ts.TsconfigBase || t.extendsKit(next, configs, depth+1) {
			return true
		}
	}

	return false
}

// withoutComments returns a JSON with comments, as tsconfig files and the
// kit's rendered files are, without its comments and trailing commas.
func withoutComments(data []byte) []byte {
	return withoutTrailingCommas(stripComments(data))
}

// scanString returns the index of the quote that closes the string opened at i.
func scanString(data []byte, i int) int {
	for j := i + 1; j < len(data); j++ {
		switch data[j] {
		case '\\':
			j++
		case '"':
			return j
		}
	}

	return len(data) - 1
}

func stripComments(data []byte) []byte {
	out := make([]byte, 0, len(data))

	for i := 0; i < len(data); i++ {
		switch {
		case data[i] == '"':
			end := scanString(data, i)
			out = append(out, data[i:end+1]...)
			i = end
		case bytes.HasPrefix(data[i:], []byte("//")):
			end := bytes.IndexByte(data[i:], '\n')
			if end < 0 {
				return out
			}

			i += end - 1
		case bytes.HasPrefix(data[i:], []byte("/*")):
			end := bytes.Index(data[i+2:], []byte("*/"))
			if end < 0 {
				return out
			}

			i += end + 3
		default:
			out = append(out, data[i])
		}
	}

	return out
}

func withoutTrailingCommas(data []byte) []byte {
	out := make([]byte, 0, len(data))

	for i := 0; i < len(data); i++ {
		switch data[i] {
		case '"':
			end := scanString(data, i)
			out = append(out, data[i:end+1]...)
			i = end
		case ',':
			if rest := bytes.TrimLeft(data[i+1:], " \t\r\n"); len(rest) > 0 && (rest[0] == '}' || rest[0] == ']') {
				continue
			}

			out = append(out, ',')
		default:
			out = append(out, data[i])
		}
	}

	return out
}

// node checks that the Node.js on PATH is the one the kit pins: the tools
// and the tests run on it.
func (t *tsProject) node(ctx context.Context) error {
	version, err := output(ctx, t.dir, "node", "--version")
	if err != nil {
		return err
	}

	if want := "v" + t.kit.Toolchain.Node; strings.TrimSpace(version) != want {
		return fmt.Errorf("node is %s, and the kit pins %s: install it (tools/README.md)", strings.TrimSpace(version), want)
	}

	return nil
}

// jsSource reports whether oxlint reads the file as JavaScript or TypeScript.
func jsSource(file string) bool {
	return slices.Contains([]string{".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs"}, path.Ext(file))
}

// oxlint 1.98.0 reads eslint-disable comments as well as its own. An
// exception in agentic-kit.yaml lifts a rule for named files, with a reason.
var lintDisable = eachLine(refused(regexp.MustCompile(`(?://|/\*)\s*(?:eslint|oxlint)-disable`),
	"lint disable", "exceptions in "+ts.ProjectFile))

// syncTypeScript renders the TypeScript kit's files and writes them, or
// with check compares them with the ones in the folder.
func syncTypeScript(root *os.Root, check bool, out io.Writer) error {
	data, err := root.ReadFile(ts.ProjectFile)
	if err != nil {
		return fmt.Errorf("read %s: %w", ts.ProjectFile, err)
	}

	p, err := ts.ParseProject(data)
	if err != nil {
		return err
	}

	k, err := ts.Built()
	if err != nil {
		return fmt.Errorf("load the TypeScript kit: %w", err)
	}

	if _, err = k.LayersOf(p); err != nil {
		return err
	}

	// The HTML and CSS kit adds Tailwind class sorting and its generated
	// files to oxfmt's one configuration.
	html, err := htmlCSSSection(data)
	if err != nil {
		return err
	}

	oxfmtrc := func(p *ts.Project) ([]byte, error) { return k.Oxfmtrc(p, html.FormatOptions(), html.Generated) }

	var problems []error

	for _, f := range []struct {
		name   string
		render func(*ts.Project) ([]byte, error)
	}{{ts.OxlintConfig, k.Oxlintrc}, {ts.OxfmtConfig, oxfmtrc}, {ts.TsconfigBase, k.Tsconfig}, {ts.LocalTimeTypes, k.LocalTime}, {ts.OxlintPlugin, k.Plugin}} {
		want, renderErr := f.render(p)
		if renderErr != nil {
			return renderErr
		}

		problems = append(problems, syncFile(root, f.name, want, check, out))
	}

	return errors.Join(problems...)
}

// syncFile writes one rendered file, or with check compares it.
func syncFile(root *os.Root, name string, want []byte, check bool, out io.Writer) error {
	return syncMarked(root, name, ts.ConfigMarker, want, check, out)
}

// syncMarked writes one rendered file that opens with marker, or with check
// compares it. A file that does not open with the marker is the project's
// own, and is never overwritten.
func syncMarked(root *os.Root, name, marker string, want []byte, check bool, out io.Writer) error {
	have, err := root.ReadFile(name)

	switch {
	case errors.Is(err, fs.ErrNotExist) && check:
		return fmt.Errorf("%s is missing: run `kit sync`", name)
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("read %s: %w", name, err)
	case !bytes.HasPrefix(have, []byte(marker)):
		return fmt.Errorf("%s was not written by kit sync: move what the project still needs into %s as exceptions, then remove it", name, ts.ProjectFile)
	case check && !bytes.Equal(have, want):
		return fmt.Errorf("%s is not what the kit renders from %s: run `kit sync` and review the change.\n%s", name, ts.ProjectFile, harness.Difference(have, want))
	case bytes.Equal(have, want):
		return say(out, "%s is up to date\n", name)
	}

	if err = root.WriteFile(name, want, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}

	return say(out, "wrote %s\n", name)
}
