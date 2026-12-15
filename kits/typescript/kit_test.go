package typescript

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// sources returns the kit's files as a file system a test can change, keyed
// the way Load reads a checkout.
func sources(t *testing.T) fstest.MapFS {
	t.Helper()

	files := fstest.MapFS{}

	err := fs.WalkDir(embedded, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		data, err := fs.ReadFile(embedded, name)
		files[path.Join("kits/typescript", name)] = &fstest.MapFile{Data: data}

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	return files
}

func TestBuiltLoads(t *testing.T) {
	t.Parallel()

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"base", "effect", "plain", "node", "workers", "service", "library", "cli"} {
		if _, ok := k.Layers[name]; !ok {
			t.Errorf("no layer %s", name)
		}
	}
}

// TestLoadRejects breaks one thing at a time and expects Load to name it.
func TestLoadRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, file, old, new, want string
	}{
		{
			name: "a rule both on and off", file: "rules/eslint.yaml",
			old: "  no-debugger:\n    on: [base]", new: "  no-debugger:\n    off: Not a bug at all.\n    on: [base]",
			want: "eslint/no-debugger: a rule is on or off, not both",
		},
		{
			name: "a rule without a decision", file: "rules/eslint.yaml",
			old: "  accessor-pairs:\n    off: A setter without a getter is a deliberate write-only property, not a bug.",
			new: "  accessor-pairs: {}", want: "eslint/accessor-pairs: undecided",
		},
		{
			name: "a reason that is not a sentence", file: "rules/eslint.yaml",
			old: "A setter without a getter is a deliberate write-only property, not a bug.", new: "taste",
			want: "eslint/accessor-pairs: give the reason it is off as a sentence",
		},
		{
			name: "an option key YAML reads as null", file: "rules/eslint.yaml",
			old: `"null": {value: ignore`, new: `null: {value: ignore`,
			want: `option "null" is read as !!null: quote it`,
		},
		{
			name: "a rule on in a layer that does not exist", file: "rules/eslint.yaml",
			old: "  no-debugger:\n    on: [base]", new: "  no-debugger:\n    on: [browser]",
			want: `eslint/no-debugger: on: no layer "browser"`,
		},
		{
			name: "a prod-only rule that is off", file: "rules/eslint.yaml",
			old: "  accessor-pairs:\n    off: A setter", new: "  accessor-pairs:\n    prod-only: true\n    off: A setter",
			want: "eslint/accessor-pairs: a rule that is off has no why or options",
		},
		{
			name: "a need that is neither a layer nor an axis", file: "layers/service.yaml",
			old: "needs: [runtime]", new: "needs: [runtimes]",
			want: `layer service needs "runtimes": name a layer or an axis`,
		},
		{
			name: "a version range", file: "toolchain.yaml",
			old: "version: 1.98.0", new: "version: ^1.98.0",
			want: `oxlint "^1.98.0" is not an exact version`,
		},
		{
			name: "a refused package that is pinned", file: "toolchain.yaml",
			old: "packages: [oxlint-tsgolint]", new: "packages: [oxlint-tsgolint, tsrs]",
			want: "refused oxlint-tsgolint: tsrs is also pinned",
		},
		{
			name: "a format option outside base", file: "layers/node.yaml",
			old: "tsconfig:", new: "format:\n  - name: printWidth\n    value: 80\n    why: Narrow screens are common.\ntsconfig:",
			want: "layer node: only the base layer sets format options",
		},
		{
			name: "a misspelt field", file: "layers/node.yaml",
			old: "tsconfig:", new: "tsconfg:", want: "field tsconfg not found",
		},
		{
			name: "a rules file named after another plugin", file: "rules/oxc.yaml",
			old: "plugin: oxc", new: "plugin: oxlint", want: `plugin is "oxlint", want "oxc"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			files := sources(t)
			name := path.Join("kits/typescript", tt.file)
			text := string(files[name].Data)

			if strings.Count(text, tt.old) != 1 {
				t.Fatalf("%s holds %q %d times, want once", tt.file, tt.old, strings.Count(text, tt.old))
			}

			files[name] = &fstest.MapFile{Data: []byte(strings.Replace(text, tt.old, tt.new, 1))}

			_, err := Load(files)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Load error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

// TestRulesComplete fails until every rule of the pinned oxlint is decided:
// each plugin has a rules file naming every rule, or is pending.
func TestRulesComplete(t *testing.T) {
	t.Parallel()

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile("testdata/oxlint-rules.jsonl")
	if err != nil {
		t.Fatal(err)
	}

	listed := map[string]map[string]bool{}

	for line := range strings.Lines(string(data)) {
		var rule struct {
			Scope string `json:"scope"`
			Value string `json:"value"`
		}

		if err := json.Unmarshal([]byte(line), &rule, json.RejectUnknownMembers(false)); err != nil {
			t.Fatal(err)
		}

		if listed[rule.Scope] == nil {
			listed[rule.Scope] = map[string]bool{}
		}

		listed[rule.Scope][rule.Value] = true
	}

	for plugin, rules := range listed {
		set, ok := k.Rules[plugin]

		switch {
		case !ok && k.PendingPlugin(plugin):
			continue
		case !ok:
			t.Errorf("oxlint plugin %s has no rules/%s.yaml and is not pending", plugin, plugin)

			continue
		}

		for rule := range rules {
			if _, ok := set.Rules[rule]; !ok {
				t.Errorf("%s/%s is undecided: add it to rules/%s.yaml, on or off with its reason", plugin, rule, plugin)
			}
		}

		for rule := range set.Rules {
			if !rules[rule] {
				t.Errorf("rules/%s.yaml decides %s, which oxlint does not have", plugin, rule)
			}
		}
	}

	for plugin, set := range k.Rules {
		if set.Tool == ToolOxlint && listed[plugin] == nil {
			t.Errorf("rules/%s.yaml names a plugin oxlint does not have", plugin)
		}
	}
}

func render(t *testing.T, k *Kit, p *Project) map[string]any {
	t.Helper()

	data, err := k.Oxlintrc(p)
	if err != nil {
		t.Fatal(err)
	}

	_, body, _ := strings.Cut(string(data), "\n")

	var config map[string]any
	if err := json.Unmarshal([]byte(body), &config); err != nil {
		t.Fatal(err)
	}

	return config
}

func TestOxlintrc(t *testing.T) {
	t.Parallel()

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	effect := render(t, k, &Project{Runtime: "node", Style: "effect", Role: "service"})
	plain := render(t, k, &Project{Runtime: "workers", Style: "plain", Role: "library"})

	for _, c := range Categories() {
		if object(t, effect["categories"])[c] != "off" {
			t.Errorf("category %s is not off", c)
		}
	}

	rules := object(t, effect["rules"])
	if rules["eslint/no-debugger"] != "error" {
		t.Errorf("eslint/no-debugger = %v, want error", rules["eslint/no-debugger"])
	}

	if _, on := rules["eslint/curly"]; on {
		t.Error("eslint/curly is off in the kit and must not be rendered")
	}

	if _, on := rules["node/no-process-env"]; !on {
		t.Error("node/no-process-env is on for the service role")
	}

	if _, on := object(t, plain["rules"])["node/no-process-env"]; on {
		t.Error("node/no-process-env is on for the library role")
	}

	imports := text(t, rules["eslint/no-restricted-imports"])
	for _, want := range []string{`"name":"neverthrow"`, `"name":"axios"`, `"regex":"^fp-ts/"`} {
		if !strings.Contains(imports, want) {
			t.Errorf("effect bans lack %s: %s", want, imports)
		}
	}

	plainImports := text(t, object(t, plain["rules"])["eslint/no-restricted-imports"])
	if !strings.Contains(plainImports, `"name":"effect"`) || strings.Contains(plainImports, "neverthrow") {
		t.Errorf("plain bans effect and not the effect layer's bans: %s", plainImports)
	}

	overrides := text(t, effect["overrides"])
	if !strings.Contains(overrides, `"eslint/complexity":"off"`) || !strings.Contains(overrides, "**/*.{test,spec}") {
		t.Errorf("prod-only rules are not turned off in tests: %s", overrides)
	}

	if object(t, effect["options"])["typeAware"] != true {
		t.Error("type-aware rules are off")
	}
}

func TestExceptionsAndGenerated(t *testing.T) {
	t.Parallel()

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	p := &Project{
		Runtime: "workers", Style: "plain", Role: "service",
		Generated: []string{"src/gen/**"},
		Exceptions: []Exception{
			{Rule: "node/no-process-env", Files: []string{"src/config.ts"}, Why: "The one module that reads the environment."},
			{Import: "effect", Files: []string{"scripts/bench.ts"}, Why: "A benchmark compares the two styles."},
		},
	}

	config := render(t, k, p)

	if got := config["ignorePatterns"]; !slices.Equal(toStrings(got), []string{
		OxlintConfig, OxfmtConfig, TsconfigBase, LocalTimeTypes, OxlintPlugin, "worker-configuration.d.ts", "src/gen/**",
	}) {
		t.Errorf("ignorePatterns = %v, want the files kit sync writes, the layer's generated file, then the project's", got)
	}

	overrides := text(t, config["overrides"])
	if !strings.Contains(overrides, `"files":["src/config.ts"],"rules":{"node/no-process-env":"off"}`) {
		t.Errorf("the rule exception is not rendered: %s", overrides)
	}

	data, err := k.Oxfmtrc(p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(data), `"worker-configuration.d.ts"`) || !strings.Contains(string(data), `"**/*.md"`) {
		t.Errorf("oxfmt skips neither the base patterns nor the generated files: %s", data)
	}

	for _, bad := range []Exception{
		{Rule: "eslint/curly", Files: []string{"a.ts"}, Why: "The rule is off for every project."},
		{Rule: "eslint/no-restricted-imports", Files: []string{"a.ts"}, Why: "Lifting the whole ban rule."},
		{Rule: "eslint/no-debugger", Files: []string{"**"}, Why: "Everywhere is not a file."},
		{Import: "express", Files: []string{"a.ts"}, Why: "Express is banned only for the service role."},
	} {
		p := &Project{Runtime: "node", Style: "plain", Role: "cli", Exceptions: []Exception{bad}}
		if _, err := k.LayersOf(p); err == nil {
			t.Errorf("exception %+v was accepted", bad)
		}
	}
}

// object returns v as a JSON object, failing the test when it is not one.
func object(t *testing.T, v any) map[string]any {
	t.Helper()

	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("%v is not a JSON object", v)
	}

	return m
}

// text marshals v with sorted keys, for a substring check.
func text(t *testing.T, v any) string {
	t.Helper()

	data, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

func toStrings(v any) []string {
	var out []string

	list, _ := v.([]any)
	for _, item := range list {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}

	return out
}

// TestCompilerOptionsJoinLists checks that a later layer adds to a list
// option instead of replacing it, and replaces any other value.
func TestCompilerOptionsJoinLists(t *testing.T) {
	t.Parallel()

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	k.Layers["dom"] = &Layer{Name: "dom", Axis: "ui", Tsconfig: []Setting{
		{Name: "lib", Value: []any{"esnext", "dom"}},
		{Name: "types", Value: []any{"vite/client"}},
		{Name: "noEmit", Value: true},
	}}

	options := k.CompilerOptions([]string{"base", "node", "dom", "library"})

	if got := toStrings(options["lib"]); !slices.Equal(got, []string{"esnext", "dom"}) {
		t.Errorf("lib = %v, want [esnext dom]", got)
	}

	if got := toStrings(options["types"]); !slices.Equal(got, []string{"node", "vite/client"}) {
		t.Errorf("types = %v, want [node vite/client]", got)
	}

	if options["module"] != "nodenext" || options["noEmit"] != false {
		t.Errorf("module = %v, noEmit = %v: a later layer's value must win", options["module"], options["noEmit"])
	}
}

func TestLayersOf(t *testing.T) {
	t.Parallel()

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	got, err := k.LayersOf(&Project{Runtime: "node", Style: "effect", Role: "cli"})
	if err != nil || !slices.Equal(got, []string{"base", "node", "effect", "cli"}) {
		t.Errorf("LayersOf = %v, %v", got, err)
	}

	for _, p := range []*Project{
		{Style: "effect", Role: "cli"},
		{Runtime: "node", Role: "cli"},
		{Runtime: "node", Style: "effect"},
		{Runtime: "deno", Style: "effect", Role: "cli"},
		{Runtime: "node", Style: "node", Role: "cli"},
	} {
		if _, err := k.LayersOf(p); err == nil {
			t.Errorf("LayersOf(%+v) accepted", *p)
		}
	}
}

func TestParseProject(t *testing.T) {
	t.Parallel()

	p, err := ParseProject([]byte("go:\n  role: cli\ntypescript:\n  runtime: node\n  style: plain\n  role: cli\n"))
	if err != nil || p.Runtime != "node" || p.Role != "cli" {
		t.Fatalf("ParseProject = %+v, %v", p, err)
	}

	if _, err := ParseProject([]byte("typescript:\n  runtme: node\n")); err == nil {
		t.Error("a misspelt field was accepted")
	}

	if _, err := ParseProject([]byte("go:\n  role: cli\n")); err == nil {
		t.Error("a file without a typescript section was accepted")
	}
}

// TestRulesRendered holds each rules file to the decisions it is rendered
// from: an edit to one and not the other fails.
func TestRulesRendered(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob(Decisions + "/*.txt")
	if err != nil || len(files) == 0 {
		t.Fatalf("no decisions: %v", err)
	}

	for _, file := range files {
		src, readErr := os.ReadFile(file)
		if readErr != nil {
			t.Fatal(readErr)
		}

		set := strings.TrimSuffix(filepath.Base(file), ".txt")

		got, renderErr := RenderDecisions(set, src)
		if renderErr != nil {
			t.Fatal(renderErr)
		}

		if want, _ := embedded.ReadFile("rules/" + set + ".yaml"); !bytes.Equal(got, want) {
			t.Errorf("rules/%s.yaml is not what %s renders: run go run ./cmd/refresh", set, file)
		}
	}

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	for set, rules := range k.Rules {
		if rules.Tool != ToolKit && !slices.Contains(files, filepath.Join(Decisions, set+".txt")) {
			t.Errorf("rules/%s.yaml has no %s/%s.txt to render it from", set, Decisions, set)
		}
	}
}

func TestRenderDecisionsRejects(t *testing.T) {
	t.Parallel()

	for src, said := range map[string]string{
		"a = base: On.\na - Off.\n":        "a is decided twice",
		"a is on\n":                        "not a decision: a is on",
		"a - $TASTE\n":                     "no shared reason for $T",
		"    options: {}\na - Off.\n":      "not a decision:     options",
		"$OFF := Off.\na - $OFF\nb - Off.": "",
	} {
		_, err := RenderDecisions("eslint", []byte(src))
		if got := fmt.Sprint(err); said == "" && err != nil || said != "" && !strings.Contains(got, said) {
			t.Errorf("RenderDecisions(%q) = %v, want %q", src, err, said)
		}
	}
}

// TestEffectDiagnosticsComplete fails until every diagnostic of the pinned
// @effect/tsgo is decided in rules/effect-tsgo.yaml.
func TestEffectDiagnosticsComplete(t *testing.T) {
	t.Parallel()

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile("testdata/effect-tsgo-diagnostics.txt")
	if err != nil {
		t.Fatal(err)
	}

	listed := map[string]bool{}
	for line := range strings.Lines(string(data)) {
		listed[strings.TrimSpace(line)] = true
	}

	set := k.Rules["effect-tsgo"]
	for name := range listed {
		if _, ok := set.Rules[name]; !ok {
			t.Errorf("Effect diagnostic %s is undecided: add it to rules/effect-tsgo.yaml", name)
		}
	}

	for name := range set.Rules {
		if !listed[name] {
			t.Errorf("rules/effect-tsgo.yaml decides %s, which @effect/tsgo does not have", name)
		}
	}
}

func TestRefusedPackage(t *testing.T) {
	t.Parallel()

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	service := []string{LayerBase, "node", "plain", "service"}

	tests := []struct {
		layers     []string
		name, want string
	}{
		{service, "prettier", "Prettier is refused"},
		{service, "@biomejs/biome", "Biome is refused"},
		{service, "axios", "Use the built-in `fetch`"},
		{service, "express", "Use Hono 5"},
		{[]string{LayerBase, "node", "plain", "cli"}, "express", ""},
		{service, "zod", ""},
		{service, "@biomejs", ""},
	}

	for _, tt := range tests {
		got := k.RefusedPackage(tt.layers, "plain", tt.name)
		if tt.want == "" && got != "" || !strings.HasPrefix(got, tt.want) {
			t.Errorf("RefusedPackage(%v, %q) = %q, want it to start with %q", tt.layers, tt.name, got, tt.want)
		}
	}
}
