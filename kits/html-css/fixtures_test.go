package htmlcss

import (
	"encoding/json/v2"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fixtureProjects are the projects whose configuration each fixture folder
// runs with, one per layer.
func fixtureProjects() map[string]*Project {
	return map[string]*Project{
		LayerBase:     {Baseline: Baseline{"widely"}},
		LayerTailwind: {Baseline: Baseline{"widely"}, Tailwind: "app.css"},
		LayerLogical:  {Baseline: Baseline{"widely"}, Logical: true},
	}
}

// tools returns the pinned tools' node_modules: CI installs them in
// testdata/tools before the tests.
func tools(t *testing.T) string {
	t.Helper()

	modules, err := filepath.Abs(filepath.Join("testdata", "tools", "node_modules"))
	if err == nil {
		_, err = os.Stat(modules)
	}

	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("the HTML and CSS tools are not installed: %v", err)
		}

		t.Skip("the HTML and CSS tools are not installed: run pnpm install --frozen-lockfile in kits/html-css/testdata/tools")
	}

	return modules
}

// findings runs both tools over a copy of the folder with the project's
// configuration and returns the rules each file broke, by file name.
func findings(t *testing.T, k *Kit, p *Project, folder string) map[string][]string {
	t.Helper()

	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(folder)); err != nil {
		t.Fatalf("copy %s: %v", folder, err)
	}

	if err := os.Symlink(tools(t), filepath.Join(dir, "node_modules")); err != nil {
		t.Fatalf("link the tools: %v", err)
	}

	stylelint, err := k.Stylelint(p)
	if err != nil {
		t.Fatalf("render stylelint: %v", err)
	}

	html, err := k.HTMLValidate(p, nil)
	if err != nil {
		t.Fatalf("render html-validate: %v", err)
	}

	for name, data := range map[string][]byte{StylelintConfig: stylelint, "html-validate.json": html} {
		if err = os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}

	var css, pages []string

	for _, e := range entries {
		switch filepath.Ext(e.Name()) {
		case ".css":
			css = append(css, e.Name())
		case ".html":
			pages = append(pages, e.Name())
		}
	}

	found := map[string][]string{}

	if len(css) > 0 {
		report := runTool(t, dir, "stylelint", func(out string) []string {
			return append([]string{"--config", StylelintConfig, "--formatter", "json", "--output-file", out}, css...)
		})

		var files []struct {
			Source   string `json:"source"`
			Warnings []struct {
				Rule string `json:"rule"`
			} `json:"warnings"`
			Invalid []struct {
				Text string `json:"text"`
			} `json:"invalidOptionWarnings"`
		}

		if err = json.Unmarshal(report, &files); err != nil {
			t.Fatalf("read stylelint's report: %v\n%s", err, report)
		}

		for _, f := range files {
			for _, w := range f.Invalid {
				t.Errorf("stylelint refuses an option the kit sets: %s", w.Text)
			}

			for _, w := range f.Warnings {
				found[filepath.Base(f.Source)] = append(found[filepath.Base(f.Source)], w.Rule)
			}
		}
	}

	if len(pages) > 0 {
		report := runTool(t, dir, "html-validate", func(out string) []string {
			return append([]string{"--config", "html-validate.json", "--formatter", "json=" + out}, pages...)
		})

		var files []struct {
			Path     string `json:"filePath"`
			Messages []struct {
				Rule string `json:"ruleId"`
			} `json:"messages"`
		}

		if err = json.Unmarshal(report, &files); err != nil {
			t.Fatalf("read html-validate's report: %v\n%s", err, report)
		}

		for _, f := range files {
			for _, m := range f.Messages {
				found[filepath.Base(f.Path)] = append(found[filepath.Base(f.Path)], m.Rule)
			}
		}
	}

	return found
}

// runTool runs a pinned tool and returns the report it writes to the file
// args names: a pipe would cut a long report short.
func runTool(t *testing.T, dir, name string, args func(out string) []string) []byte {
	t.Helper()

	out := filepath.Join(t.TempDir(), "report.json")
	cmd := exec.CommandContext(t.Context(), filepath.Join(dir, "node_modules", ".bin", name), args(out)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "NO_COLOR=1")

	// Both tools exit non-zero when they find something; the report says what.
	output, err := cmd.CombinedOutput()

	report, readErr := os.ReadFile(out)
	if readErr != nil {
		t.Fatalf("run %s: %v: %v\n%s", name, err, readErr, output)
	}

	return report
}

// fixtureFile is the flagged fixture of a rule.
func fixtureFile(rule, tool string) string {
	ext := ".css"
	if tool == ToolHTMLValidate {
		ext = ".html"
	}

	return strings.ReplaceAll(rule, "/", "-") + ext
}

// covered are the rules a layer's flagged fixtures must show: the rules it
// turns on, and the rules whose options it changes, which must still catch
// what the change does not allow.
func covered(k *Kit, layer string) map[string]string {
	rules := map[string]string{}

	for _, set := range k.Rules {
		for name, r := range set.Rules {
			if slices.Contains(r.On, layer) {
				rules[name] = set.Tool
			}
		}
	}

	for name := range k.Layers[layer].Options {
		rules[name] = k.ToolOf(name)
	}

	return rules
}

// TestFixtures runs the pinned tools over each layer's fixtures. Every rule
// the layer turns on or changes has a flagged file that breaks it; every
// clean file passes every rule.
func TestFixtures(t *testing.T) {
	t.Parallel()

	k, err := Built()
	if err != nil {
		t.Fatalf("load the kit: %v", err)
	}

	for layer, p := range fixtureProjects() {
		t.Run(layer, func(t *testing.T) {
			t.Parallel()

			flagged := filepath.Join("testdata", "fixtures", layer, "flagged")
			found := findings(t, k, p, flagged)
			want := covered(k, layer)
			files := map[string]bool{}

			for _, rule := range slices.Sorted(maps.Keys(want)) {
				file := fixtureFile(rule, want[rule])
				files[file] = true

				if _, err := os.Stat(filepath.Join(flagged, file)); err != nil {
					t.Errorf("%s has no flagged fixture: write %s", rule, filepath.Join(flagged, file))

					continue
				}

				if !slices.Contains(found[file], rule) {
					t.Errorf("%s: %s is not reported; found %v", file, rule, found[file])
				}
			}

			entries, err := os.ReadDir(flagged)
			if err != nil {
				t.Fatalf("read %s: %v", flagged, err)
			}

			for _, e := range entries {
				if !files[e.Name()] {
					t.Errorf("%s/%s is not the fixture of a rule the layer turns on or changes", flagged, e.Name())
				}
			}

			clean := filepath.Join("testdata", "fixtures", layer, "clean")
			if _, err := os.Stat(clean); err != nil {
				t.Fatalf("the %s layer has no clean fixtures: %v", layer, err)
			}

			for file, rules := range findings(t, k, p, clean) {
				t.Errorf("clean fixture %s breaks %v", file, rules)
			}
		})
	}
}
