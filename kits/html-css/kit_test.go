package htmlcss

import (
	"encoding/json/v2"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"go.yaml.in/yaml/v4"

	"github.com/WolfieLeader/agentic-kit/kits/typescript"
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
		files[path.Join("kits/html-css", name)] = &fstest.MapFile{Data: data}

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	return files
}

func built(t *testing.T) *Kit {
	t.Helper()

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	return k
}

func TestBuiltLoads(t *testing.T) {
	t.Parallel()

	k := built(t)

	for _, name := range []string{LayerBase, LayerTailwind, LayerLogical} {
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
			name: "a rule both on and off", file: "rules/stylelint.yaml",
			old: "  block-no-empty:\n    on: [base]", new: "  block-no-empty:\n    off: It styles nothing at all.\n    on: [base]",
			want: "stylelint/block-no-empty: a rule is on or off, not both",
		},
		{
			name: "a rule without a decision", file: "rules/stylelint.yaml",
			old: "  comment-no-empty:\n    off: An empty comment changes nothing a browser does, so removing it is churn.",
			new: "  comment-no-empty: {}", want: "stylelint/comment-no-empty: undecided",
		},
		{
			name: "a reason that is not a sentence", file: "rules/stylelint.yaml",
			old: "An empty comment changes nothing a browser does, so removing it is churn.", new: "churn",
			want: "stylelint/comment-no-empty: give the reason it is off as a sentence",
		},
		{
			name: "an off rule with options", file: "rules/stylelint.yaml",
			old: "  comment-no-empty:\n    off: An", new: "  comment-no-empty:\n    why: Nothing to see.\n    off: An",
			want: "stylelint/comment-no-empty: a rule that is off has no why or options",
		},
		{
			name: "a rule on in a layer that does not exist", file: "rules/stylelint.yaml",
			old: "  block-no-empty:\n    on: [base]", new: "  block-no-empty:\n    on: [sass]",
			want: `stylelint/block-no-empty: on: no layer "sass"`,
		},
		{
			name: "a layer option for a rule no tool has", file: "layers/tailwind.yaml",
			old: "  at-rule-no-unknown:\n", new: "  at-rule-no-mystery:\n",
			want: "layer tailwind: no rule at-rule-no-mystery",
		},
		{
			name: "a version range", file: "toolchain.yaml",
			old: "version: 18.2.0", new: "version: ^18.2.0",
			want: `stylelint "^18.2.0" is not an exact version`,
		},
		{
			name: "a refused package that is pinned", file: "toolchain.yaml",
			old: "packages: [autoprefixer, postcss-import]", new: "packages: [autoprefixer, postcss-import, tailwindcss]",
			want: "refused PostCSS plugins Tailwind 4 replaces: tailwindcss is also pinned",
		},
		{
			name: "a misspelt field", file: "layers/logical.yaml",
			old: "why:", new: "wyh:", want: "field wyh not found",
		},
		{
			name: "a rules file named after another tool", file: "rules/use-baseline.yaml",
			old: "rules-of: use-baseline", new: "rules-of: baseline", want: `rules-of is "baseline", want "use-baseline"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			files := sources(t)
			name := path.Join("kits/html-css", tt.file)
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

// TestRulesComplete fails until every rule of each pinned tool is decided.
// testdata/refresh.sh writes the lists from the installed tools.
func TestRulesComplete(t *testing.T) {
	t.Parallel()

	k := built(t)

	for of, set := range k.Rules {
		data, err := os.ReadFile(path.Join("testdata", of+"-rules.txt"))
		if err != nil {
			t.Fatalf("rules/%s.yaml has no rule list: %v", of, err)
		}

		listed := strings.Fields(string(data))
		if len(listed) == 0 {
			t.Fatalf("testdata/%s-rules.txt is empty", of)
		}

		for _, rule := range listed {
			if _, ok := set.Rules[rule]; !ok {
				t.Errorf("%s is undecided: add it to rules/%s.yaml, on or off with its reason", rule, of)
			}
		}

		for rule := range set.Rules {
			if !slices.Contains(listed, rule) {
				t.Errorf("rules/%s.yaml decides %s, which the pinned tool does not have", of, rule)
			}
		}
	}
}

// TestOxfmtPinMatchesTypeScript keeps one oxfmt release across kits: a
// project with both sections installs it once.
func TestOxfmtPinMatchesTypeScript(t *testing.T) {
	t.Parallel()

	ts, err := typescript.Built()
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]string{}
	for _, p := range ts.Toolchain.Packages {
		want[p.Name] = p.Version
	}

	for _, p := range built(t).Toolchain.Packages {
		if p.Name == "oxfmt" && p.Version != want[p.Name] {
			t.Errorf("html-css pins oxfmt %s, the TypeScript kit %q", p.Version, want[p.Name])
		}
	}
}

// stylelintFile is the part of .stylelintrc.yaml the tests read.
type stylelintFile struct {
	Rules       map[string]any `yaml:"rules"`
	IgnoreFiles []string       `yaml:"ignoreFiles"`
	Overrides   []any          `yaml:"overrides"`
}

func stylelintConfig(t *testing.T, k *Kit, p *Project) *stylelintFile {
	t.Helper()

	data, err := k.Stylelint(p)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(string(data), ConfigMarker+"\n") {
		t.Errorf("%s does not open with the marker:\n%s", StylelintConfig, data)
	}

	config := &stylelintFile{}
	if err = yaml.Unmarshal(data, config); err != nil {
		t.Fatal(err)
	}

	return config
}

func TestStylelint(t *testing.T) {
	t.Parallel()

	k := built(t)

	base := stylelintConfig(t, k, &Project{Baseline: Baseline{2023}})
	rules := base.Rules

	if got := rules[baselineRule]; !jsonEqual(t, got, []any{true, map[string]any{"available": 2023}}) {
		t.Errorf("%s = %v, want the project's baseline", baselineRule, got)
	}

	if got := rules["block-no-empty"]; got != true {
		t.Errorf("block-no-empty = %v, want true", got)
	}

	for _, off := range []string{"comment-no-empty", "property-layout-mappings", "no-descending-specificity"} {
		if _, ok := rules[off]; ok {
			t.Errorf("%s is set in the base layer", off)
		}
	}

	if base.IgnoreFiles != nil {
		t.Error("ignoreFiles is set with nothing generated")
	}

	all := stylelintConfig(t, k, &Project{
		Baseline:  Baseline{"widely"},
		Tailwind:  "src/app.css",
		Logical:   true,
		Generated: []string{"dist/**"},
		Exceptions: []Exception{
			{Rule: "selector-type-no-unknown", Files: []string{"legacy/**/*.css"}, Why: "The legacy theme styles custom tags of an old widget."},
			{Rule: "require-sri", Files: []string{"public/*.html"}, Why: "The analytics script changes on every release."},
		},
	})
	rules = all.Rules

	prelude := []any{true, map[string]any{"ignoreAtRules": []any{"media", "apply"}}}
	if got := rules["at-rule-prelude-no-invalid"]; !jsonEqual(t, got, prelude) {
		t.Errorf("at-rule-prelude-no-invalid = %v, want the base and tailwind at-rules joined", got)
	}

	if got := rules["property-layout-mappings"]; !jsonEqual(t, got, []any{"flow-relative"}) && !jsonEqual(t, got, "flow-relative") {
		t.Errorf("property-layout-mappings = %v, want flow-relative", got)
	}

	if got := all.IgnoreFiles; !slices.Equal(got, []string{"dist/**"}) {
		t.Errorf("ignoreFiles = %v, want the generated globs", got)
	}

	overrides := all.Overrides
	lifted := map[string]any{"files": []any{"legacy/**/*.css"}, "rules": map[string]any{"selector-type-no-unknown": nil}}

	if !slices.ContainsFunc(overrides, func(o any) bool { return jsonEqual(t, o, lifted) }) {
		t.Errorf("overrides = %v, want the exception lifted in its files", overrides)
	}

	if slices.ContainsFunc(overrides, func(o any) bool { return strings.Contains(toJSON(t, o), "require-sri") }) {
		t.Error("an html-validate exception reaches stylelint")
	}
}

func TestHTMLValidate(t *testing.T) {
	t.Parallel()

	k := built(t)
	p := &Project{Baseline: Baseline{"widely"}}

	data, err := k.HTMLValidate(p, []string{"require-sri"})
	if err != nil {
		t.Fatal(err)
	}

	var config struct {
		Schema  string         `json:"$schema"`
		Root    bool           `json:"root"`
		Extends []string       `json:"extends"`
		Rules   map[string]any `json:"rules"`
	}

	if err = json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}

	if !config.Root || config.Extends == nil || len(config.Extends) > 0 || config.Schema == "" {
		t.Errorf("config = %s, want root, a schema and no presets", data)
	}

	if _, ok := config.Rules["require-sri"]; ok {
		t.Error("a lifted rule is still set")
	}

	if got := config.Rules["no-dup-id"]; got != "error" {
		t.Errorf("no-dup-id = %v, want error", got)
	}

	if got := config.Rules["valid-id"]; !jsonEqual(t, got, []any{"error", map[string]any{"relaxed": true}}) {
		t.Errorf("valid-id = %v, want its options", got)
	}

	if _, ok := config.Rules["attr-case"]; ok {
		t.Error("attr-case is off but set")
	}

	again, err := k.HTMLValidate(p, []string{"require-sri"})
	if err != nil || string(again) != string(data) {
		t.Error("two renders differ")
	}
}

func TestLifted(t *testing.T) {
	t.Parallel()

	k := built(t)
	p := &Project{Baseline: Baseline{"widely"}, Exceptions: []Exception{
		{Rule: "require-sri", Files: []string{"public/**/*.html"}, Why: "The analytics script changes on every release."},
		{Rule: "block-no-empty", Files: []string{"public/**"}, Why: "The legacy stylesheet keeps empty hooks for a script."},
	}}

	if got := k.Lifted(p, "public/a/index.html"); !slices.Equal(got, []string{"require-sri"}) {
		t.Errorf("Lifted = %v, want only the html-validate rule", got)
	}

	if got := k.Lifted(p, "index.html"); len(got) > 0 {
		t.Errorf("Lifted outside the files = %v", got)
	}
}

func TestParseProject(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, data string
		want       any
		err        string
	}{
		{name: "widely", data: "html-css:\n  baseline: widely\n", want: "widely"},
		{name: "a year", data: "html-css:\n  baseline: 2024\n", want: 2024},
		{name: "other sections", data: "go: {}\nhtml-css:\n  baseline: newly\n", want: "newly"},
		{name: "no section", data: "go: {}\n", err: "no html-css section"},
		{name: "no baseline", data: "html-css:\n  logical: true\n", err: "html-css.baseline is missing"},
		{name: "a year before Baseline", data: "html-css:\n  baseline: 2014\n", err: `baseline is "2014"`},
		{name: "a word", data: "html-css:\n  baseline: modern\n", err: `baseline is "modern"`},
		{name: "a misspelt field", data: "html-css:\n  baseline: widely\n  tailwnd: app.css\n", err: "field tailwnd not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p, err := ParseProject([]byte(tt.data))

			switch {
			case tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)):
				t.Errorf("error = %v, want %q", err, tt.err)
			case tt.err == "" && err != nil:
				t.Errorf("error = %v", err)
			case tt.err == "" && p.Baseline.Value() != tt.want:
				t.Errorf("baseline = %v, want %v", p.Baseline.Value(), tt.want)
			}
		})
	}
}

func TestLayersOf(t *testing.T) {
	t.Parallel()

	k := built(t)
	why := "The legacy pages predate the rule."

	layers, err := k.LayersOf(&Project{Tailwind: "app.css", Logical: true})
	if err != nil || !slices.Equal(layers, []string{LayerBase, LayerTailwind, LayerLogical}) {
		t.Errorf("LayersOf = %v, %v", layers, err)
	}

	tests := []struct {
		name string
		p    Project
		want string
	}{
		{name: "a stylesheet outside the project", p: Project{Tailwind: "../app.css"}, want: `tailwind is "../app.css"`},
		{name: "a stylesheet that is not CSS", p: Project{Tailwind: "tailwind.config.js"}, want: `tailwind is "tailwind.config.js"`},
		{name: "an unclosed glob", p: Project{Generated: []string{"dist/{a,b"}}, want: "opens a { it does not close"},
		{name: "an exception everywhere", p: Project{Exceptions: []Exception{{Rule: "require-sri", Files: []string{"**"}, Why: why}}}, want: "a project does not lift a rule everywhere"},
		{name: "an exception without a reason", p: Project{Exceptions: []Exception{{Rule: "require-sri", Files: []string{"a.html"}, Why: "old"}}}, want: "give the reason as a sentence"},
		{name: "an exception for an off rule", p: Project{Exceptions: []Exception{{Rule: "attr-case", Files: []string{"a.html"}, Why: why}}}, want: `"attr-case" is not a rule that is on`},
		{name: "an exception for another layer's rule", p: Project{Exceptions: []Exception{{Rule: "property-layout-mappings", Files: []string{"a.css"}, Why: why}}}, want: `"property-layout-mappings" is not a rule that is on`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if _, err := k.LayersOf(&tt.p); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestMatches(t *testing.T) {
	t.Parallel()

	tests := []struct {
		glob, file string
		want       bool
	}{
		{"**/*.css", "a.css", true},
		{"**/*.css", "a/b/c.css", true},
		{"*.css", "a/b.css", false},
		{"dist/**", "dist/a/b.js", true},
		{"dist/**", "src/dist/a.js", false},
		{"src/**/gen/*.css", "src/gen/a.css", true},
		{"src/**/gen/*.css", "src/x/y/gen/a.css", true},
		{"page?.html", "page1.html", true},
		{"page?.html", "page/.html", false},
		{"*.{html,htm}", "a.htm", true},
		{"*.{html,htm}", "a.xhtml", false},
		{"a+b.css", "a+b.css", true},
		{"a+b.css", "aab.css", false},
	}

	for _, tt := range tests {
		if got := Matches([]string{tt.glob}, tt.file); got != tt.want {
			t.Errorf("Matches(%q, %q) = %v, want %v", tt.glob, tt.file, got, tt.want)
		}
	}
}

func TestRefusedPackage(t *testing.T) {
	t.Parallel()

	k := built(t)
	base := []string{LayerBase}
	tailwind := []string{LayerBase, LayerTailwind}

	tests := []struct {
		layers []string
		name   string
		want   string
	}{
		{base, "sass", "CSS preprocessors is refused"},
		{base, "@unocss/core", "Other CSS frameworks is refused"},
		{base, "stylelint-config-standard", "Shared stylelint configs is refused"},
		{base, "tailwindcss", "tailwindcss belongs to the tailwind layer"},
		{tailwind, "tailwindcss", ""},
		{base, "autoprefixer", ""},
		{tailwind, "autoprefixer", "PostCSS plugins Tailwind 4 replaces is refused"},
		{base, "stylelint", ""},
	}

	for _, tt := range tests {
		got := k.RefusedPackage(tt.layers, tt.name)
		if tt.want == "" && got != "" || !strings.Contains(got, tt.want) {
			t.Errorf("RefusedPackage(%v, %s) = %q, want %q", tt.layers, tt.name, got, tt.want)
		}
	}
}

func TestFormatOptions(t *testing.T) {
	t.Parallel()

	if got := (&Project{}).FormatOptions(); got != nil {
		t.Errorf("FormatOptions without Tailwind = %v", got)
	}

	got := (&Project{Tailwind: "./src/app.css"}).FormatOptions()
	if !jsonEqual(t, got, map[string]any{"sortTailwindcss": map[string]any{"stylesheet": "./src/app.css"}}) {
		t.Errorf("FormatOptions = %v", got)
	}
}

func toJSON(t *testing.T, v any) string {
	t.Helper()

	data, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

// jsonEqual compares two values by their JSON, so YAML's and Go's number
// and list types compare equal.
func jsonEqual(t *testing.T, a, b any) bool {
	t.Helper()

	return toJSON(t, a) == toJSON(t, b)
}
