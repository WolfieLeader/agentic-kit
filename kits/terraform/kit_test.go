package terraform

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func built(t *testing.T) *Kit {
	t.Helper()

	k, err := Built()
	if err != nil {
		t.Fatalf("load the kit: %v", err)
	}

	return k
}

// TestEveryRuleIsDecided compares each ruleset's decisions with the rule
// names its pinned binary reports, in testdata/rules (refresh-rules.sh writes
// them): a rule the binary added, or one it dropped, fails here.
func TestEveryRuleIsDecided(t *testing.T) {
	t.Parallel()

	k := built(t)

	files, err := filepath.Glob("testdata/rules/*.txt")
	if err != nil || len(files) != len(k.Rulesets) {
		t.Fatalf("want one rule list per ruleset in testdata/rules, have %v (%v)", files, err)
	}

	for _, file := range files {
		data, readErr := os.ReadFile(file)
		if readErr != nil {
			t.Fatal(readErr)
		}

		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		name := strings.TrimSuffix(filepath.Base(file), ".txt")

		r := k.Rulesets[name]
		if r == nil {
			t.Errorf("%s: no rules/%s.yaml", file, name)

			continue
		}

		version := r.Version
		if r.Bundled {
			version += "-bundled"
		}

		if want := "# " + name + " " + version; lines[0] != want {
			t.Errorf("%s was made from %q, and rules/%s.yaml decides %s: run refresh-rules.sh and decide the difference", file, lines[0], name, version)
		}

		binary, decided := lines[1:], r.Rules()
		for _, rule := range binary {
			if !slices.Contains(decided, rule) {
				t.Errorf("%s: %s is not decided", name, rule)
			}
		}

		for _, rule := range decided {
			if !slices.Contains(binary, rule) {
				t.Errorf("%s: %s is decided and the release has no such rule", name, rule)
			}
		}
	}
}

// TestPinsMatchTools checks that tools/tools.tsv installs the releases the
// kit decides.
func TestPinsMatchTools(t *testing.T) {
	t.Parallel()

	k := built(t)

	f, err := os.Open("../../tools/tools.tsv")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	})

	pinned := map[string]string{}

	for s := bufio.NewScanner(f); s.Scan(); {
		if fields := strings.Split(s.Text(), "\t"); len(fields) > 2 && !strings.HasPrefix(fields[0], "#") {
			pinned[fields[0]] = fields[1]
		}
	}

	want := map[string]string{"tflint": k.TFLint}
	for name, e := range k.Engines {
		want[name] = e.Version
	}

	for name, r := range k.Rulesets {
		if !r.Bundled {
			want["tflint-ruleset-"+name] = r.Version
		}
	}

	for _, tool := range slices.Sorted(maps.Keys(want)) {
		if pinned[tool] != want[tool] {
			t.Errorf("tools/tools.tsv pins %s at %q, and the kit decides %q", tool, pinned[tool], want[tool])
		}
	}
}

// TestProjectSection covers what the terraform section refuses.
func TestProjectSection(t *testing.T) {
	t.Parallel()

	k := built(t)

	for _, tc := range []struct {
		yaml, want string
	}{
		{"terraform:\n  engine: opentofu\n", ""},
		{"terraform: {}\n", `engine is ""`},
		{"terraform:\n  engine: tofu\n", `engine is "tofu"`},
		{"terraform:\n  engine: terraform\n  rulesets: [oci]\n", `"oci" is not one of aws, azurerm, google`},
		{"terraform:\n  engine: terraform\n  platforms: [linux]\n", "os_arch pair"},
		{"terraform:\n  engine: terraform\n  exceptions:\n    - rule: terraform_naming_convention\n      path: x\n      why: off\n", "no ruleset the project runs turns this rule on"},
		{"terraform:\n  engine: terraform\n  exceptions:\n    - rule: aws_instance_invalid_type\n      path: x\n      why: aws is not on\n", "no ruleset the project runs turns this rule on"},
		{"terraform:\n  engine: terraform\n  exceptions:\n    - check: lock-file\n      why: everywhere\n", "name a path or a text"},
		{"terraform:\n  engine: terraform\n  exceptions:\n    - check: lock-file\n      path: x\n", "why is missing"},
		{"terraform:\n  engine: terraform\n  exceptions:\n    - check: nope\n      path: x\n      why: y\n", "the checks are"},
		{"terraform:\n  engine: terraform\n  exceptions:\n    - check: lock-file\n      rule: terraform_required_version\n      path: x\n      why: y\n", "one rule or one check"},
		{"terraform:\n  engine: terraform\n  unknown: 1\n", "field unknown not found"},
	} {
		p, err := ParseProject([]byte(tc.yaml))
		if err == nil {
			err = k.Check(p)
		}

		switch {
		case tc.want == "" && err != nil:
			t.Errorf("%q: %v", tc.yaml, err)
		case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
			t.Errorf("%q: got %v, want an error with %q", tc.yaml, err, tc.want)
		}
	}
}

// fixture reads a fixture project: its section, its files, and the findings
// its want.txt lists.
func fixture(t *testing.T, name string) (*Project, fs.FS, []string, []string) {
	t.Helper()

	dir := filepath.Join("testdata", "fixtures", name)

	data, err := os.ReadFile(filepath.Join(dir, "agentic-kit.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	p, err := ParseProject(data)
	if err == nil {
		err = built(t).Check(p)
	}

	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}

	var files []string

	err = filepath.WalkDir(dir, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		rel, err := filepath.Rel(dir, file)
		files = append(files, filepath.ToSlash(rel))

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	var want []string
	if data, err = os.ReadFile(filepath.Join(dir, "want.txt")); err == nil {
		want = strings.Split(strings.TrimSpace(string(data)), "\n")
	} else if !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}

	return p, os.DirFS(dir), slices.DeleteFunc(files, func(f string) bool { return f == "want.txt" }), want
}

func found(findings []Finding) []string {
	lines := make([]string, len(findings))
	for i, f := range findings {
		lines[i] = fmt.Sprintf("%s:%d: %s", f.File, f.Line, f.Name)
	}

	slices.Sort(lines)

	return lines
}

// TestFixtures runs the kit's checks and the pinned TFLint with the rendered
// configuration over each fixture: flagged finds what its want.txt lists and
// nothing else, and clean finds nothing once its exception is lifted.
func TestFixtures(t *testing.T) {
	t.Parallel()

	k := built(t)

	for _, name := range []string{"clean", "flagged"} {
		p, fsys, files, want := fixture(t, name)

		scan, err := k.Inspect(fsys, files, p)
		if err != nil {
			t.Fatal(err)
		}

		findings := slices.Clone(scan.Findings)
		findings = append(findings, runTFLint(t, k, p, filepath.Join("testdata", "fixtures", name), scan.Dirs)...)

		var roots []string

		for _, d := range scan.Dirs {
			if d.Backend != "" {
				roots = append(roots, d.Path)
			}
		}

		var kept []Finding

		for _, f := range findings {
			if k.Lift(p, []Finding{f}, roots, nil) != nil {
				kept = append(kept, f)
			}
		}

		if got := found(kept); !slices.Equal(got, want) {
			t.Errorf("%s:\ngot\n%s\nwant\n%s\nfindings:\n%v", name, strings.Join(got, "\n"), strings.Join(want, "\n"), kept)
		}
	}
}

// runTFLint runs the pinned TFLint in each directory with the configuration
// the kit renders for the project, and the ruleset binaries on PATH.
func runTFLint(t *testing.T, k *Kit, p *Project, root string, dirs []*Dir) []Finding {
	t.Helper()

	tmp := t.TempDir()
	config := filepath.Join(tmp, ".tflint.hcl")

	if err := os.WriteFile(config, k.Config(p), 0o644); err != nil {
		t.Fatal(err)
	}

	plugins := filepath.Join(tmp, "plugins")

	for binary, at := range k.Plugins(p) {
		found, err := exec.LookPath(binary)
		if err != nil {
			t.Fatalf("%s is not installed: %v", binary, err)
		}

		target := filepath.Join(plugins, filepath.FromSlash(at))
		if err = os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}

		if err = os.Symlink(found, target); err != nil {
			t.Fatal(err)
		}
	}

	var findings []Finding

	for _, d := range dirs {
		cmd := exec.CommandContext(t.Context(), "tflint", "--chdir", d.Path, "--config", config, "--format", "json", "--no-color")
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "TFLINT_PLUGIN_DIR="+plugins)

		out, err := cmd.Output()

		var exit *exec.ExitError
		if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 2) {
			t.Fatalf("tflint in %s: %v\n%s", d.Path, err, out)
		}

		issues, err := ParseTFLint(out, d.Path)
		if err != nil {
			t.Fatal(err)
		}

		findings = append(findings, issues...)
	}

	return findings
}

// TestTFLintKnowsEveryRule renders a configuration that turns every decided
// rule of every ruleset on, and runs the pinned TFLint with it: a rule name
// the release does not have is an error there, so the list in testdata/rules
// cannot keep a rule the binary dropped.
func TestTFLintKnowsEveryRule(t *testing.T) {
	t.Parallel()

	k := built(t)
	all := &Kit{TFLint: k.TFLint, Rulesets: map[string]*Ruleset{}}
	p := &Project{Engine: "opentofu"}

	for name, r := range k.Rulesets {
		every := *r
		every.Groups = []Group{{State: "on", Why: "every rule", Rules: r.Rules()}}
		// The rules that cannot run without a setting get one.
		every.Settings = map[string]map[string]any{}
		for _, rule := range []string{"aws_resource_missing_tags", "aws_provider_missing_default_tags", "azurerm_resource_missing_tags"} {
			if slices.Contains(r.Rules(), rule) {
				every.Settings[rule] = map[string]any{"tags": []any{}}
			}
		}

		all.Rulesets[name] = &every

		if !r.Bundled {
			p.Rulesets = append(p.Rulesets, name)
		}
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte("locals {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// TFLint fails with "Rule not found" on a name no ruleset has; the
	// findings themselves do not matter here.
	runTFLint(t, all, p, dir, []*Dir{{Path: "."}})
}

// TestConfigRefusesSuppression checks that a rule the kit turns on cannot be
// turned off by a comment: the configuration makes every on rule not
// ignorable.
func TestConfigRefusesSuppression(t *testing.T) {
	t.Parallel()

	k := built(t)
	config := string(k.Config(&Project{Engine: "opentofu", Rulesets: []string{"aws", "azurerm", "google"}}))

	for _, r := range k.Rulesets {
		for _, rule := range r.On() {
			if !strings.Contains(config, fmt.Sprintf("rule %q {\n  enabled   = true\n  ignorable = false\n", rule)) {
				t.Errorf("%s is on and the configuration does not make it so, not ignorable", rule)
			}
		}

		for _, rule := range slices.DeleteFunc(r.Rules(), func(rule string) bool { return slices.Contains(r.On(), rule) }) {
			if strings.Contains(config, fmt.Sprintf("rule %q", rule)) {
				t.Errorf("%s is off and the configuration names it", rule)
			}
		}
	}

	if !strings.HasPrefix(config, ConfigMarker) || !strings.Contains(config, "disabled_by_default = true") {
		t.Errorf("the configuration does not start with the marker or does not turn rules off by default:\n%.400s", config)
	}
}

// TestChecks covers the forms of each check beyond the fixtures.
func TestChecks(t *testing.T) {
	t.Parallel()

	k := built(t)
	p := &Project{Engine: "terraform"}
	lock := "provider \"registry.terraform.io/hashicorp/aws\" {\n  hashes = [\"h1:a\", \"h1:b\", \"h1:c\"]\n}\n"

	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"partial s3 backend, every file locks", map[string]string{
			"main.tf":           "terraform {\n  backend \"s3\" {}\n}\n",
			"prod.s3.tfbackend": "use_lockfile = true\n",
		}, nil},
		{"partial s3 backend, one file does not lock", map[string]string{
			"main.tf":            "terraform {\n  backend \"s3\" {}\n}\n",
			"prod.s3.tfbackend":  "use_lockfile = true\n",
			"stage.s3.tfbackend": "bucket = \"b\"\n",
		}, []string{"stage.s3.tfbackend:1: state-locking"}},
		{"http backend without a lock address", map[string]string{
			"main.tf": "terraform {\n  backend \"http\" {\n    address = \"https://example.com\"\n  }\n}\n",
		}, []string{"main.tf:2: state-locking"}},
		{"consul with its lock off", map[string]string{
			"main.tf": "terraform {\n  backend \"consul\" {\n    lock = false\n  }\n}\n",
		}, []string{"main.tf:3: state-locking"}},
		{"inmem", map[string]string{"main.tf": "terraform {\n  backend \"inmem\" {}\n}\n"}, []string{"main.tf:2: state-locking"}},
		{"cloud and pg lock by themselves", map[string]string{
			"a/main.tf": "terraform {\n  cloud {}\n}\n",
			"b/main.tf": "terraform {\n  backend \"pg\" {}\n}\n",
		}, nil},
		{"a root with providers and a lock file", map[string]string{
			"main.tf":             "terraform {\n  backend \"pg\" {}\n}\nresource \"aws_s3_bucket\" \"b\" {}\n",
			".terraform.lock.hcl": lock,
		}, nil},
		{"a root of terraform_data alone needs no lock file", map[string]string{
			"main.tf": "terraform {\n  backend \"pg\" {}\n}\nresource \"terraform_data\" \"d\" {}\n",
		}, nil},
		{"variables in provider requirements and required_version", map[string]string{
			"main.tf": "terraform {\n  required_version = var.v\n  required_providers {\n    aws = {\n      source  = \"hashicorp/aws\"\n      version = var.aws\n    }\n  }\n}\n",
		}, []string{"main.tf:2: literal-pins", "main.tf:4: literal-pins"}},
		{"module sources in JSON", map[string]string{
			"main.tf.json": `{"module": {"a": {"source": "github.com/org/repo?ref=main"}, "b": {"source": "git::ssh://git@example.com/r.git?ref=0123456789abcdef0123456789abcdef01234567"}}}`,
		}, []string{"main.tf.json:1: module-source-pin"}},
		{"a source with no ref", map[string]string{
			"main.tf": "module \"a\" {\n  source = \"git@github.com:org/repo.git\"\n}\n",
		}, []string{"main.tf:2: module-source-pin"}},
		{"registry, local and archive sources", map[string]string{
			"main.tf": "module \"a\" {\n  source  = \"org/name/aws\"\n  version = \"1.0.0\"\n}\nmodule \"b\" {\n  source = \"../b\"\n}\n",
		}, nil},
		{"secret variables", map[string]string{
			"main.tf": "variable \"client_secret\" {\n  type      = string\n  ephemeral = true\n}\n" +
				"variable \"password\" {\n  type      = string\n  sensitive = true\n  default   = null\n}\n" +
				"variable \"token_ttl\" {\n  type = number\n}\n" +
				"variable \"github_token\" {\n  type = string\n}\n",
		}, []string{"main.tf:13: secret-variables"}},
		{"suppressions in comments, not in strings", map[string]string{
			"main.tf":         "locals {\n  a = \"tflint-ignore: all\" # trivy:ignore:AVD-AWS-0001\n  // checkov:skip=CKV_AWS_1\n  /* kics-scan ignore */\n}\n",
			"test.tftest.hcl": "# tflint-ignore-file: all\n",
			"x.tfvars":        "# tfsec:ignore:aws-s3\n# cortex:skip=CKV_AWS_1\n",
		}, []string{"main.tf:2: inline-suppression", "main.tf:3: inline-suppression", "main.tf:4: inline-suppression", "test.tftest.hcl:1: inline-suppression", "x.tfvars:1: inline-suppression", "x.tfvars:2: inline-suppression"}},
		{"OpenTofu's own files", map[string]string{
			"a.tofu.json": "{}", "b.tofutest.hcl": "", "c.tftest.hcl": "",
		}, []string{"a.tofu.json:1: tofu-files", "b.tofutest.hcl:1: tofu-files"}},
		{"state and the working folder", map[string]string{
			"x/terraform.tfstate.1700000000.backup": "{}", ".terraform/modules/modules.json": "{}", "testdata/terraform.tfstate": "{}",
		}, []string{".terraform/modules/modules.json:1: state-in-git", "x/terraform.tfstate.1700000000.backup:1: state-in-git"}},
		{"a syntax error", map[string]string{"main.tf": "locals {\n"}, []string{"main.tf:1: syntax"}},
	} {
		fsys := fstest.MapFS{}
		for name, data := range tc.files {
			fsys[name] = &fstest.MapFile{Data: []byte(data)}
		}

		scan, err := k.Inspect(fsys, slices.Sorted(maps.Keys(tc.files)), p)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}

		if got := found(scan.Findings); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v, want %v\n%v", tc.name, got, tc.want, scan.Findings)
		}
	}
}
