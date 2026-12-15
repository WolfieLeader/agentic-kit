package typescript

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

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
	"go.yaml.in/yaml/v4"
)

// The TypeScript kit's steps run in a folder whose agentic-kit.yaml has a
// typescript section: the folder of the project's root package.json. They
// run the tools the project installs, from its node_modules, at the versions
// the kit pins: pnpm install puts them there, and the toolchain step fails
// when a pin differs.

// Folder is a project folder whose tools the kit runs: the kit, where the
// folder is, and for the TypeScript steps the project's section and layers.
type Folder struct {
	Kit     *Kit
	project *Project
	layers  []string
	// Dir is the project folder. Within is its path from the top of the
	// repository, "" at the top, with a slash after it otherwise.
	Dir, Within string
}

// NewFolder returns the project folder of a run, with the kit loaded. The
// HTML and CSS kit runs its tools through it too.
func NewFolder(r *step.Repo) (*Folder, error) {
	within, err := filepath.Rel(r.Dir, r.Module)
	if err != nil {
		return nil, fmt.Errorf("find the project in the repository: %w", err)
	}

	t := &Folder{Dir: r.Module}
	if within = filepath.ToSlash(within); within != "." {
		t.Within = within + "/"
	}

	if t.Kit, err = Built(); err != nil {
		return nil, fmt.Errorf("load the TypeScript kit: %w", err)
	}

	return t, nil
}

// load reads the project's typescript section, or returns inapplicable when
// it has none.
func load(r *step.Repo) (*Folder, error) {
	data, keys, err := r.Sections()
	if err != nil {
		return nil, err
	}

	if !slices.Contains(keys, "typescript") {
		return nil, step.Inapplicable(ProjectFile + " has no typescript section")
	}

	t, err := NewFolder(r)
	if err != nil {
		return nil, err
	}

	if t.project, err = ParseProject(data); err != nil {
		return nil, err
	}

	if t.layers, err = t.Kit.LayersOf(t.project); err != nil {
		return nil, err
	}

	return t, nil
}

// only runs a step of the TypeScript kit in a project with a typescript
// section, and skips it in any other.
func only(ctx context.Context, r *step.Repo, run func(context.Context, *step.Repo, *Folder) error) error {
	t, err := load(r)
	if err != nil {
		return err
	}

	return run(ctx, r, t)
}

// CheckToolchain is the typescript toolchain step.
func CheckToolchain(ctx context.Context, r *step.Repo) error { return only(ctx, r, toolchain) }

// Oxfmt is the oxfmt step.
func Oxfmt(ctx context.Context, r *step.Repo) error { return only(ctx, r, oxfmt) }

// OxfmtFix is the oxfmt step of kit fix.
func OxfmtFix(ctx context.Context, r *step.Repo) error { return only(ctx, r, oxfmtFix) }

// Oxlint is the oxlint step.
func Oxlint(ctx context.Context, r *step.Repo) error { return only(ctx, r, oxlint) }

// OxlintFix is the oxlint step of kit fix.
func OxlintFix(ctx context.Context, r *step.Repo) error { return only(ctx, r, oxlintFix) }

// TypeCheck is the type check step.
func TypeCheck(ctx context.Context, r *step.Repo) error { return only(ctx, r, typeCheck) }

// Vitest is the vitest step.
func Vitest(ctx context.Context, r *step.Repo) error { return only(ctx, r, vitest) }

// Files returns the project's files that match, as paths from the top of the
// repository. Test data and installed packages are not the project's code.
func (t *Folder) Files(r *step.Repo, match func(string) bool) []string {
	return r.Matched(func(file string) bool {
		rest, ok := strings.CutPrefix(file, t.Within)
		parts := strings.Split(rest, "/")

		return ok && match(rest) && !slices.Contains(parts, "testdata") && !slices.Contains(parts, "node_modules")
	})
}

// bin returns the path of a tool the project installs.
func (t *Folder) bin(name string) (string, error) {
	file := filepath.Join(t.Dir, "node_modules", ".bin", name)
	if _, err := os.Stat(file); err != nil {
		return "", fmt.Errorf("%s is not in node_modules/.bin: run pnpm install", name)
	}

	return file, nil
}

// Run runs a tool the project installs, in the project folder.
func (t *Folder) Run(ctx context.Context, env []string, name string, args ...string) error {
	file, err := t.bin(name)
	if err != nil {
		return err
	}

	stdout, stderr, err := step.Execute(ctx, t.Dir, "", env, file, args...)
	if err != nil {
		return step.Failure(stdout, stderr, err)
	}

	return nil
}

// lintEnv points oxlint at the type-aware backend the kit pins. oxlint 1.98.0
// runs the program OXLINT_TSGOLINT_PATH names, and without it looks for
// tsrs-lint or tsgolint (the strings of @oxlint/binding-darwin-arm64@1.98.0):
// oxlint-tsgolint, which pnpm installs as oxlint's peer, would do.
func (t *Folder) lintEnv() []string {
	return []string{"OXLINT_TSGOLINT_PATH=" + filepath.Join(t.Dir, "node_modules", ".bin", "tsrs-lint")}
}

func oxfmt(ctx context.Context, r *step.Repo, t *Folder) error {
	return t.Run(ctx, nil, "oxfmt", "--check", "-c", OxfmtConfig, "--disable-nested-config")
}

func oxfmtFix(ctx context.Context, r *step.Repo, t *Folder) error {
	return t.Run(ctx, nil, "oxfmt", "--write", "-c", OxfmtConfig, "--disable-nested-config")
}

func oxlint(ctx context.Context, r *step.Repo, t *Folder) error {
	return t.Run(ctx, t.lintEnv(), "oxlint", "-c", OxlintConfig, "--disable-nested-config")
}

func oxlintFix(ctx context.Context, r *step.Repo, t *Folder) error {
	return t.Run(ctx, t.lintEnv(), "oxlint", "-c", OxlintConfig, "--disable-nested-config", "--fix")
}

// typeCheck checks the types of every TypeScript project of the repository's
// project: each tsconfig.json. The Effect style checks with @effect/tsgo,
// which adds the Effect diagnostics to the checker's own.
func typeCheck(ctx context.Context, r *step.Repo, t *Folder) error {
	configs := t.Files(r, func(file string) bool { return path.Base(file) == "tsconfig.json" })
	if len(configs) == 0 {
		return errors.New("the project has no tsconfig.json: write one that extends ./" + TsconfigBase)
	}

	name, args := "tsrs", []string{"--noEmit", "-p"}
	if slices.Contains(t.layers, "effect") {
		name, args = "effect-tsgo", []string{"tsrs", "--noEmit", "-p"}
	}

	var problems []error

	for _, config := range configs {
		if err := t.Run(ctx, nil, name, append(args, "./"+strings.TrimPrefix(config, t.Within))...); err != nil {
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

// vitest runs the tests in step.TestZone, with CI set: Vitest then fails a test
// marked only, and --update=none writes no snapshot. A run passes only when
// tests ran, none and no suite was skipped or left to do, and every test file
// of the project ran: a skipped test, or a file no run includes, is a test
// that cannot fail.
func vitest(ctx context.Context, r *step.Repo, t *Folder) error {
	dir, err := os.MkdirTemp("", "kit-vitest-")
	if err != nil {
		return fmt.Errorf("make a folder for the report: %w", err)
	}

	err = t.Run(ctx, []string{"TZ=" + step.TestZone, "CI=true"}, "vitest", "run",
		"--reporter=dot", "--reporter=json", "--outputFile.json="+filepath.Join(dir, vitestFile), "--update=none")

	var report *vitestReport
	if err == nil {
		report, err = readVitest(dir)
	}

	if err == nil {
		err = judgeVitest(r, t, report)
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

func judgeVitest(r *step.Repo, t *Folder, report *vitestReport) error {
	switch {
	case report.Total == 0:
		return errors.New("vitest ran no test: a project's test run holds tests")
	case report.Pending > 0 || report.Todo > 0 || report.PendingSuites > 0:
		return fmt.Errorf("vitest skipped %d tests and %d suites, and left %d to do: run every test, or remove it", report.Pending, report.PendingSuites, report.Todo)
	}

	ran := map[string]bool{}

	for _, f := range report.Files {
		if rel, err := filepath.Rel(r.Dir, f.Name); err == nil {
			ran[filepath.ToSlash(rel)] = true
		}
	}

	var unrun []string

	for _, file := range t.Files(r, testFile.MatchString) {
		if !ran[file] {
			unrun = append(unrun, file)
		}
	}

	if len(unrun) > 0 {
		return fmt.Errorf("vitest ran no test of these files: include them in the test run, or remove them:\n%s", strings.Join(unrun, "\n"))
	}

	return nil
}

// toolchain checks what the project holds against the kit: no refused
// tool, the pinned versions, pnpm's settings, tsconfig files that build on
// the kit's, the Node.js the kit pins, and no comment that turns a lint rule
// off.
func toolchain(ctx context.Context, r *step.Repo, t *Folder) error {
	return errors.Join(
		t.refusedFiles(r),
		t.manifests(r),
		t.Workspace(),
		t.tsconfigs(r),
		t.Node(ctx),
		r.JudgeLines(t.Files(r, jsSource), lintDisable),
	)
}

// refusedFiles finds the files of refused tools.
func (t *Folder) refusedFiles(r *step.Repo) error {
	var problems []error

	for _, ref := range t.Kit.Toolchain.Refused {
		for _, file := range t.Files(r, func(file string) bool { return RefusedFile(ref.Files, file) }) {
			problems = append(problems, fmt.Errorf("%s: %s", file, ref.Message()))
		}
	}

	return errors.Join(problems...)
}

// RefusedFile reports whether a glob matches the file: its path, or its
// name when the glob has no slash.
func RefusedFile(globs []string, file string) bool {
	return slices.ContainsFunc(globs, func(glob string) bool {
		name := file
		if !strings.Contains(glob, "/") {
			name = path.Base(file)
		}

		matched, err := path.Match(glob, name)

		return err == nil && matched
	})
}

// Manifest is the part of a package.json the kit reads.
type Manifest struct {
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
func (t *Folder) manifests(r *step.Repo) error {
	var problems []error

	root := t.Within + "package.json"

	files := t.Files(r, func(file string) bool { return path.Base(file) == "package.json" })
	if !slices.Contains(files, root) {
		return fmt.Errorf("%s is missing: the TypeScript kit runs next to the project's root package.json", root)
	}

	for _, file := range files {
		data, err := os.ReadFile(filepath.Join(r.Dir, filepath.FromSlash(file)))
		if err != nil {
			return fmt.Errorf("read %s: %w", file, err)
		}

		var m Manifest
		if err = json.Unmarshal(data, &m); err != nil {
			problems = append(problems, fmt.Errorf("read %s: %w", file, err))

			continue
		}

		problems = append(problems, t.checkManifest(file, &m, file == root)...)
	}

	return errors.Join(problems...)
}

func (t *Folder) checkManifest(file string, m *Manifest, top bool) []error {
	var problems []error

	tc := t.Kit.Toolchain
	pinned := slices.Concat(tc.Packages, tc.Optional)

	for _, deps := range []map[string]string{m.Dependencies, m.Dev, m.Optional, m.Peer} {
		for _, name := range slices.Sorted(maps.Keys(deps)) {
			if why := t.Kit.RefusedPackage(t.layers, t.project.Style, name); why != "" {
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
func pinErrors(file string, m *Manifest, pinned []Package) []error {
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

// Workspace checks that pnpm-workspace.yaml holds every pnpm setting of the
// kit at its value.
func (t *Folder) Workspace() error {
	data, err := os.ReadFile(filepath.Join(t.Dir, workspaceFile))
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

	for _, s := range t.Kit.Toolchain.Settings {
		if have, ok := settings[s.Name]; !ok || !reflect.DeepEqual(have, s.Value) {
			value := fmt.Sprint(s.Value)
			if text, isText := s.Value.(string); isText {
				value = strconv.Quote(text)
			}

			wrong = append(wrong, "  "+s.Name+": "+value+"  # "+s.Why)
		}
	}

	if len(wrong) > 0 {
		return fmt.Errorf("%s%s needs these settings:\n%s", t.Within, workspaceFile, strings.Join(wrong, "\n"))
	}

	return nil
}

// tsconfigs checks every tsconfig file of the project: it extends the kit's,
// through others of the project, and sets none of the kit's compiler options
// to another value. A list the kit sets may gain values.
func (t *Folder) tsconfigs(r *step.Repo) error {
	rendered, err := t.Kit.Tsconfig(t.project)
	if err != nil {
		return err
	}

	var kitConfig tsconfig
	if err = json.Unmarshal(withoutComments(rendered), &kitConfig); err != nil {
		return fmt.Errorf("read the kit's tsconfig: %w", err)
	}

	configs := map[string]*tsconfig{}

	var problems []error

	for _, file := range t.Files(r, tsconfigFile) {
		data, readErr := os.ReadFile(filepath.Join(r.Dir, filepath.FromSlash(file)))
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
		if len(config.Files) > 0 && !slices.ContainsFunc(config.Files, func(f string) bool { return path.Join(path.Dir(file), f) == t.Within+LocalTimeTypes }) {
			problems = append(problems, fmt.Errorf("%s: files leaves out the kit's ./%s: list it, or use include", file, LocalTimeTypes))
		}
	}

	for _, file := range slices.Sorted(maps.Keys(configs)) {
		if !t.extendsKit(file, configs, 0) {
			problems = append(problems, fmt.Errorf("%s does not extend ./%s: extend it, or a tsconfig of the project that does", file, TsconfigBase))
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

	return name != TsconfigBase && strings.HasPrefix(name, "tsconfig") && strings.HasSuffix(name, ".json")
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
			file, name, compact(options[name]), compact(want), ProjectFile))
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
func (t *Folder) extendsKit(file string, configs map[string]*tsconfig, depth int) bool {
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

		if next == t.Within+TsconfigBase || t.extendsKit(next, configs, depth+1) {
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

// Node checks that the Node.js on PATH is the one the kit pins: the tools
// and the tests run on it.
func (t *Folder) Node(ctx context.Context) error {
	version, err := step.Output(ctx, t.Dir, "node", "--version")
	if err != nil {
		return err
	}

	if want := "v" + t.Kit.Toolchain.Node; strings.TrimSpace(version) != want {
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
var lintDisable = step.EachLine(step.Refused(regexp.MustCompile(`(?://|/\*)\s*(?:eslint|oxlint)-disable`),
	"lint disable", "exceptions in "+ProjectFile))

// Sync renders the TypeScript kit's files and writes them, or with check
// compares them with the ones in the folder. format and generated are what
// the HTML and CSS kit adds to oxfmt's one configuration: Tailwind class
// sorting and its generated files.
func Sync(root *os.Root, check bool, out io.Writer, format map[string]any, generated []string) error {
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
		return fmt.Errorf("load the TypeScript kit: %w", err)
	}

	if _, err = k.LayersOf(p); err != nil {
		return err
	}

	oxfmtrc := func(p *Project) ([]byte, error) { return k.Oxfmtrc(p, format, generated) }

	var problems []error

	for _, f := range []struct {
		name   string
		render func(*Project) ([]byte, error)
	}{{OxlintConfig, k.Oxlintrc}, {OxfmtConfig, oxfmtrc}, {TsconfigBase, k.Tsconfig}, {LocalTimeTypes, k.LocalTime}, {OxlintPlugin, k.Plugin}} {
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
	return step.SyncMarked(root, name, ConfigMarker, want, check, out)
}
