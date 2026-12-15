package sql

import (
	"bytes"
	"encoding/json/v2"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// migrator matches the import paths of Drizzle's migrators: drizzle-orm's
// own and one for each driver, as drizzle-orm/src/**/migrator.ts at
// v1.0.0-rc.6 has them.
var migrator = regexp.MustCompile(`^drizzle-orm(/[^/]+)*/migrator$`)

// The commands of the refused runners in scripts, CI and build files.
var (
	drizzleKitApply = regexp.MustCompile(`\bdrizzle-kit\s+(migrate|push)\b`)
	otherRunner     = regexp.MustCompile(`(^|[\s;&|("'=])(dbmate|graphile-migrate|atlas\s+(migrate|schema))(\s|$|["';&|)])`)
)

// runnerPackages are the npm packages and Go modules of the refused runners.
var runnerPackages = []string{"dbmate", "graphile-migrate", "github.com/amacneil/dbmate", "ariga.io/atlas"}

// runnerConfigs are the settings files of the refused runners: Atlas's
// project file and graphile-migrate's.
var runnerConfigs = []string{"atlas.hcl", ".gmrc", ".gmrc.js", ".gmrc.cjs"}

// gooseRunners are goose's package-level functions that apply or roll back
// migrations: they take no lock (goose v3.30.2, up.go, down.go, redo.go,
// reset.go, goose.go).
var gooseRunners = []string{
	"Up", "UpContext", "UpTo", "UpToContext", "UpByOne", "UpByOneContext",
	"Down", "DownContext", "DownTo", "DownToContext", "Redo", "RedoContext", "Reset", "ResetContext",
	"Run", "RunContext", "RunWithOptions", "RunWithOptionsContext",
}

const goosePath = "github.com/pressly/goose/v3"

// CommandFile reports whether a file runs commands: a shell script, a
// Makefile, justfile or Procfile, a Dockerfile, a GitHub Actions file, or a
// GitLab CI, Compose or Taskfile file. Other YAML is data the kit does not
// read as commands.
func CommandFile(file string) bool {
	base := path.Base(file)
	lower := strings.ToLower(base)
	yaml := path.Ext(lower) == ".yml" || path.Ext(lower) == ".yaml"

	switch {
	case slices.Contains([]string{".sh", ".bash", ".zsh", ".mk"}, path.Ext(lower)):
		return true
	case yaml && (strings.HasPrefix(file, ".github/") || strings.HasPrefix(lower, ".gitlab-ci") ||
		strings.HasPrefix(lower, "compose") || strings.HasPrefix(lower, "docker-compose") || strings.HasPrefix(lower, "taskfile")):
		return true
	}

	return slices.Contains([]string{"makefile", "gnumakefile", "justfile", "procfile"}, lower) ||
		strings.HasPrefix(lower, "dockerfile") || strings.HasSuffix(lower, ".dockerfile")
}

// RunnerFile reports whether the kit reads a file for migration runners: a
// command file, a package.json or go.mod, a refused runner's settings, a Go
// file or a script.
func RunnerFile(file string) bool {
	base := path.Base(file)

	return CommandFile(file) || base == "package.json" || base == "go.mod" || slices.Contains(runnerConfigs, base) ||
		path.Ext(file) == ".go" || Script(file)
}

// CheckRunners reports what applies migrations with anything but goose, or
// with goose without a lock, in one file.
func (k *Kit) CheckRunners(file string, src []byte) []Finding {
	base := path.Base(file)

	var found []Finding

	if slices.Contains(runnerConfigs, base) {
		found = append(found, k.Report(file, 0, "migration-runner", "a settings file of "+map[bool]string{true: "Atlas", false: "graphile-migrate"}[base == "atlas.hcl"]))
	}

	switch {
	case base == "package.json":
		found = append(found, k.packageJSON(file, src)...)
	case base == "go.mod":
		found = append(found, k.goMod(file, src)...)
	case path.Ext(file) == ".go":
		found = append(found, k.goGoose(file, src)...)
	case CommandFile(file):
		found = append(found, k.commands(file, string(src), 1)...)
	}

	if Script(file) {
		tokens := jsTokens(string(src))

		for i, t := range tokens {
			if t.string && migrator.MatchString(t.text) && i > 0 && importer(tokens, i) {
				found = append(found, k.Report(file, t.line, "drizzle-migrator", t.text))
			}
		}
	}

	return found
}

// importer reports whether the string at i is what an import, an export, a
// require or a dynamic import names.
func importer(tokens []jsToken, i int) bool {
	prev := tokens[i-1].text
	if prev == "from" || prev == "import" {
		return true
	}

	return prev == "(" && i > 1 && (tokens[i-2].text == "require" || tokens[i-2].text == "import")
}

// commands reports the refused commands in the lines of a file, numbered from
// first. A line that is a comment runs nothing.
func (k *Kit) commands(file, src string, first int) []Finding {
	var found []Finding

	for i, line := range strings.Split(src, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
			continue
		}

		if m := drizzleKitApply.FindString(line); m != "" {
			found = append(found, k.Report(file, first+i, "drizzle-kit-apply", m))
		}

		if m := otherRunner.FindStringSubmatch(line); m != nil {
			found = append(found, k.Report(file, first+i, "migration-runner", m[2]))
		}
	}

	return found
}

// packageJSON reports refused runners among a package's dependencies and
// refused commands in its scripts.
func (k *Kit) packageJSON(file string, src []byte) []Finding {
	var pkg struct {
		Scripts              map[string]string `json:"scripts"`
		Dependencies         map[string]string `json:"dependencies"`
		DevDependencies      map[string]string `json:"devDependencies"`
		OptionalDependencies map[string]string `json:"optionalDependencies"`
		PeerDependencies     map[string]string `json:"peerDependencies"`
	}

	if err := json.Unmarshal(src, &pkg); err != nil {
		return []Finding{{File: file, Rule: "migration-runner", Message: "package.json does not parse, so the kit cannot read its scripts: " + err.Error()}}
	}

	var found []Finding

	lineOf := func(needle string) int {
		before, _, ok := bytes.Cut(src, []byte(needle))
		if !ok {
			return 0
		}

		return bytes.Count(before, []byte("\n")) + 1
	}

	for _, deps := range []map[string]string{pkg.Dependencies, pkg.DevDependencies, pkg.OptionalDependencies, pkg.PeerDependencies} {
		for name := range deps {
			if slices.Contains(runnerPackages, name) {
				found = append(found, k.Report(file, lineOf(strconv.Quote(name)), "migration-runner", name))
			}
		}
	}

	for name, script := range pkg.Scripts {
		found = append(found, k.commands(file, script, lineOf(strconv.Quote(name)))...)
	}

	return found
}

// goMod reports a refused runner a go.mod requires or names as a tool.
func (k *Kit) goMod(file string, src []byte) []Finding {
	var found []Finding

	for i, line := range strings.Split(string(src), "\n") {
		for field := range strings.FieldsSeq(strings.TrimPrefix(strings.TrimSpace(line), "require")) {
			for _, module := range runnerPackages[2:] {
				if field == module || strings.HasPrefix(field, module+"/") {
					found = append(found, k.Report(file, i+1, "migration-runner", module))
				}
			}
		}
	}

	return found
}

// goGoose reports, outside tests, calls of goose's package-level runners and
// a NewProvider that is not handed WithSessionLocker in its arguments.
func (k *Kit) goGoose(file string, src []byte) []Finding {
	if strings.HasSuffix(file, "_test.go") {
		return nil
	}

	fset := token.NewFileSet()

	f, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution)
	if err != nil {
		return nil
	}

	name := ""

	for _, spec := range f.Imports {
		if p, _ := strconv.Unquote(spec.Path.Value); p == goosePath {
			name = "goose"
			if spec.Name != nil {
				name = spec.Name.Name
			}
		}
	}

	if name == "" || name == "_" {
		return nil
	}

	gooseCall := func(e ast.Expr, fn string) bool {
		sel, ok := e.(*ast.SelectorExpr)
		if !ok {
			return false
		}

		id, ok := sel.X.(*ast.Ident)

		return ok && id.Name == name && (fn == "" || sel.Sel.Name == fn)
	}

	var found []Finding

	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !gooseCall(sel, "") {
			return true
		}

		line := fset.Position(call.Pos()).Line

		switch {
		case slices.Contains(gooseRunners, sel.Sel.Name):
			found = append(found, k.Report(file, line, "goose-provider", "goose."+sel.Sel.Name+" takes no lock"))
		case sel.Sel.Name == "NewProvider" && !slices.ContainsFunc(call.Args, func(a ast.Expr) bool {
			c, ok := a.(*ast.CallExpr)

			return ok && gooseCall(c.Fun, "WithSessionLocker")
		}):
			found = append(found, k.Report(file, line, "goose-provider", "NewProvider without WithSessionLocker in its arguments takes no lock"))
		}

		return true
	})

	return found
}
