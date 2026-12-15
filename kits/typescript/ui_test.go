package typescript

import (
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// uiPlugins are the oxlint plugins the UI layers decide, as the
// configuration names them.
var uiPlugins = []string{"react", "jsx-a11y", "react-perf"}

// TestUILayers checks what the UI layers add to a TanStack Start app on
// Workers: the runtime's types survive the web-app's, the route tree is
// skipped as generated, and Start's loosening of verbatimModuleSyntax wins.
func TestUILayers(t *testing.T) {
	t.Parallel()

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	p := &Project{Runtime: "workers", UI: "react", Framework: "tanstack-start", Style: "plain", Role: "web-app"}

	layers, err := k.LayersOf(p)
	if err != nil {
		t.Fatal(err)
	}

	options := k.CompilerOptions(layers)
	if got := toStrings(options["lib"]); !slices.Equal(got, []string{"esnext", "dom"}) {
		t.Errorf("lib = %v, want [esnext dom]", got)
	}

	if got := toStrings(options["types"]); !slices.Equal(got, []string{"./worker-configuration.d.ts", "vite/client"}) {
		t.Errorf("types = %v, want the Workers types and then Vite's", got)
	}

	if options["jsx"] != "react-jsx" || options["verbatimModuleSyntax"] != false {
		t.Errorf("jsx = %v, verbatimModuleSyntax = %v, want react-jsx and false", options["jsx"], options["verbatimModuleSyntax"])
	}

	if ignore := toStrings(render(t, k, p)["ignorePatterns"]); !slices.Contains(ignore, "src/routeTree.gen.ts") {
		t.Errorf("ignorePatterns = %v, want the route tree", ignore)
	}

	if _, err := k.LayersOf(&Project{UI: "react", Framework: "tanstack-start", Style: "plain", Role: "web-app"}); err == nil {
		t.Error("TanStack Start without a runtime passes, want it to need one")
	}
}

// TestUIFixtures runs the pinned oxlint over testdata/fixtures with the
// configuration the kit renders for a TanStack Start web app:
//   - <layer>/flagged/<plugin>/<rule>.tsx reports that rule,
//   - <layer>/flagged/imports/* reports a banned import,
//   - <layer>/clean/** reports nothing,
//
// and every UI rule the layers turn on has its flagged fixture.
func TestUIFixtures(t *testing.T) {
	t.Parallel()

	oxlint, err := filepath.Abs(filepath.Join("testdata", "tools", "node_modules", ".bin", "oxlint"))
	if err == nil {
		_, err = os.Stat(oxlint)
	}

	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("oxlint is not installed: %v", err)
		}

		t.Skip("oxlint is not installed: run pnpm install --frozen-lockfile in testdata/tools")
	}

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	config := render(t, k, &Project{Runtime: "workers", UI: "react", Framework: "tanstack-start", Style: "plain", Role: "web-app"})

	// A fixture is a lone file without the packages and types the base
	// layer's type-aware rules read, so only the UI rules and the import
	// bans run. The kit's own JS rules are tested on testdata/samples.
	rules := object(t, config["rules"])
	for name := range rules {
		plugin, _, _ := strings.Cut(name, "/")
		if !slices.Contains(uiPlugins, plugin) && name != ruleImports {
			delete(rules, name)
		}
	}

	delete(config, "options")
	delete(config, "overrides")
	delete(config, "jsPlugins")

	data, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}

	rc := filepath.Join(t.TempDir(), "oxlintrc.json")
	if err = os.WriteFile(rc, data, 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.CommandContext(t.Context(), oxlint, "-c", rc, "-f", "json", "testdata/fixtures")

	out, err := cmd.Output()
	if exit := (*exec.ExitError)(nil); err != nil && !errors.As(err, &exit) {
		t.Fatalf("oxlint: %v", err)
	}

	var report struct {
		Diagnostics []struct {
			Filename string `json:"filename"`
			Code     string `json:"code"`
			Message  string `json:"message"`
		} `json:"diagnostics"`
	}

	if err = json.Unmarshal(out, &report); err != nil {
		t.Fatalf("read oxlint's report: %v\n%s", err, out)
	}

	got := map[string][]string{}
	for _, d := range report.Diagnostics {
		code := d.Code
		if code == "" {
			code = "parse error: " + d.Message
		}

		got[filepath.ToSlash(d.Filename)] = append(got[filepath.ToSlash(d.Filename)], code)
	}

	covered := map[string]bool{}

	err = filepath.WalkDir(filepath.Join("testdata", "fixtures"), func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		name = filepath.ToSlash(name)
		codes := got[name]
		parts := strings.Split(strings.TrimPrefix(name, "testdata/fixtures/"), "/")

		switch {
		case parts[1] == "clean":
			if len(codes) > 0 {
				t.Errorf("%s: a clean fixture reports %v", name, codes)
			}
		case parts[2] == "imports":
			if !slices.Contains(codes, "eslint(no-restricted-imports)") {
				t.Errorf("%s: reports %v, want a banned import", name, codes)
			}
		default:
			plugin, rule := parts[2], strings.TrimSuffix(parts[3], path.Ext(parts[3]))
			covered[plugin+"/"+rule] = true

			// oxlint reports the two hooks rules under react-hooks.
			if !slices.Contains(codes, plugin+"("+rule+")") && !slices.Contains(codes, "react-hooks("+rule+")") {
				t.Errorf("%s: reports %v, want %s/%s", name, codes, plugin, rule)
			}
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	for name := range rules {
		if name != ruleImports && !covered[name] {
			t.Errorf("%s is on and has no flagged fixture", name)
		}
	}
}
