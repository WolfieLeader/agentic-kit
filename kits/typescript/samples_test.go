package typescript

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestPluginRulesDecided holds rules/kit.yaml to the rules the plugin
// exports: a rule added to one and not the other fails.
func TestPluginRulesDecided(t *testing.T) {
	t.Parallel()

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	source, err := embedded.ReadFile("oxlint-plugin.mjs")
	if err != nil {
		t.Fatal(err)
	}

	_, exported, _ := strings.Cut(string(source), "export default")

	var defined []string
	for _, m := range regexp.MustCompile(`(?m)^\s+"([a-z-]+)": \w+,$`).FindAllStringSubmatch(exported, -1) {
		defined = append(defined, m[1])
	}

	slices.Sort(defined)

	if decided := slices.Sorted(maps.Keys(k.Rules[ToolKit].Rules)); !slices.Equal(defined, decided) {
		t.Errorf("the plugin defines %v, and rules/kit.yaml decides %v", defined, decided)
	}
}

// want marks a line of a sample that a rule must report: // want: kit(no-second-way).
var want = regexp.MustCompile(`// want: (\S+)`)

// TestSamples lints testdata/samples with the configuration the kit renders
// and the tools it pins. Each line marked want must be reported by its rule,
// and no other line by any rule.
func TestSamples(t *testing.T) {
	t.Parallel()

	modules := toolModules(t)

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	p := &Project{Runtime: "node", Style: "plain", Role: "service"}

	for name, render := range map[string]func(*Project) ([]byte, error){
		OxlintConfig: k.Oxlintrc, TsconfigBase: k.Tsconfig, LocalTimeTypes: k.LocalTime, OxlintPlugin: k.Plugin,
	} {
		data, renderErr := render(p)
		if renderErr != nil {
			t.Fatal(renderErr)
		}

		writeFile(t, filepath.Join(dir, name), data)
	}

	writeFile(t, filepath.Join(dir, "tsconfig.json"), []byte(`{"extends": "./tsconfig.kit.json", "include": ["src"]}`))
	// oxlint 1.98.0 walks into a linked node_modules unless an ignore file names it.
	writeFile(t, filepath.Join(dir, ".gitignore"), []byte("node_modules\n"))

	wanted := map[string]bool{}

	samples, err := filepath.Glob("testdata/samples/*.ts")
	if err != nil || len(samples) == 0 {
		t.Fatalf("no samples: %v", err)
	}

	for _, sample := range samples {
		data, readErr := os.ReadFile(sample)
		if readErr != nil {
			t.Fatal(readErr)
		}

		writeFile(t, filepath.Join(dir, "src", filepath.Base(sample)), data)

		for i, line := range strings.Split(string(data), "\n") {
			if m := want.FindStringSubmatch(line); m != nil {
				wanted[fmt.Sprintf("src/%s:%d %s", filepath.Base(sample), i+1, m[1])] = true
			}
		}
	}

	if err = os.Symlink(modules, filepath.Join(dir, "node_modules")); err != nil {
		t.Fatal(err)
	}

	got := lint(t, dir)

	for _, line := range slices.Sorted(maps.Keys(wanted)) {
		if !got[line] {
			t.Errorf("not reported: %s", line)
		}
	}

	for _, line := range slices.Sorted(maps.Keys(got)) {
		if !wanted[line] {
			t.Errorf("reported, and not marked want: %s", line)
		}
	}
}

// toolModules returns the node_modules of testdata/tools, and skips the
// test when the tools are not installed, except in CI.
func toolModules(t *testing.T) string {
	t.Helper()

	modules, err := filepath.Abs(ToolsModules)
	if err == nil {
		_, err = os.Stat(modules)
	}

	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("the TypeScript tools are not installed: %v", err)
		}

		t.Skip("the TypeScript tools are not installed: run pnpm install --frozen-lockfile in testdata/tools")
	}

	return modules
}

// TestListsCurrent fails when the pinned oxlint or @effect/tsgo gains or
// drops a rule the lists in testdata do not: a bump the completeness tests
// would not see.
func TestListsCurrent(t *testing.T) {
	t.Parallel()

	modules := toolModules(t)

	k, err := Built()
	if err != nil {
		t.Fatal(err)
	}

	for file, list := range map[string]func() ([]byte, error){
		OxlintRulesFile:       func() ([]byte, error) { return k.ListOxlintRules(t.Context(), modules) },
		EffectDiagnosticsFile: func() ([]byte, error) { return k.ListEffectDiagnostics(modules) },
	} {
		got, listErr := list()
		if listErr != nil {
			t.Fatal(listErr)
		}

		have, readErr := os.ReadFile(file)
		if readErr != nil {
			t.Fatal(readErr)
		}

		if added, dropped := lineChanges(have, got); len(added)+len(dropped) > 0 {
			t.Errorf("the pinned tools changed %s: run go run ./cmd/refresh, then decide each new rule\nadded:\n%s\ndropped:\n%s",
				file, strings.Join(added, "\n"), strings.Join(dropped, "\n"))
		}
	}
}

// lineChanges returns the lines only in after, and the lines only in before.
func lineChanges(before, after []byte) (added, dropped []string) {
	was := strings.Split(strings.TrimSuffix(string(before), "\n"), "\n")
	is := strings.Split(strings.TrimSuffix(string(after), "\n"), "\n")

	for _, line := range is {
		if !slices.Contains(was, line) {
			added = append(added, line)
		}
	}

	for _, line := range was {
		if !slices.Contains(is, line) {
			dropped = append(dropped, line)
		}
	}

	return added, dropped
}

func writeFile(t *testing.T, name string, data []byte) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(name, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// lint runs the pinned oxlint over the folder, type-aware, and returns each
// finding as "file:line rule".
func lint(t *testing.T, dir string) map[string]bool {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), filepath.Join(dir, "node_modules", ".bin", "oxlint"),
		"-c", OxlintConfig, "--disable-nested-config", "-f", "json")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "OXLINT_TSGOLINT_PATH="+filepath.Join(dir, "node_modules", ".bin", "tsrs-lint"))

	var stdout, stderr bytes.Buffer

	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	// oxlint exits 1 when it finds something, which the samples hold: the
	// report below is the verdict, and an oxlint that failed to run leaves it
	// empty.
	_ = cmd.Run()

	var report struct {
		Diagnostics []struct {
			Code     string `json:"code"`
			Filename string `json:"filename"`
			Labels   []struct {
				Span struct {
					Line int `json:"line"`
				} `json:"span"`
			} `json:"labels"`
		} `json:"diagnostics"`
		Files int `json:"number_of_files"`
	}

	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil || report.Files == 0 {
		t.Fatalf("read oxlint's report (%v):\n%s\n%s", err, stdout.String(), stderr.String())
	}

	found := map[string]bool{}

	for _, d := range report.Diagnostics {
		line := 0
		if len(d.Labels) > 0 {
			line = d.Labels[0].Span.Line
		}

		found[fmt.Sprintf("%s:%d %s", filepath.ToSlash(d.Filename), line, d.Code)] = true
	}

	return found
}
