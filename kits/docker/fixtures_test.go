package docker

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// hadolint runs the pinned hadolint over files in dir with the kit's settings.
func hadolint(t *testing.T, k *Kit, dir string, files ...string) []Finding {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), "hadolint", append([]string{"--no-color", "--format", "json", "--config", "/dev/stdin"}, files...)...)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(k.HadolintConfig())

	var stderr bytes.Buffer

	cmd.Stderr = &stderr

	out, err := cmd.Output()

	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) || stderr.Len() > 0 {
		t.Fatalf("hadolint: %v\n%s", err, stderr.String())
	}

	found, err := HadolintFindings(out)
	if err != nil {
		t.Fatal(err)
	}

	return found
}

// fixture is a file of testdata/fixtures, and the rules its first comment
// line says it breaks.
type fixture struct {
	name, dir string
	data      []byte
	flags     []string
}

func fixtures(t *testing.T, kind string) []fixture {
	t.Helper()

	dir, err := filepath.Abs(filepath.Join("testdata", "fixtures", kind))
	if err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	var all []fixture

	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".in") {
			continue
		}

		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}

		f := fixture{name: e.Name(), dir: dir, data: data}

		for line := range strings.Lines(string(data)) {
			if flags, ok := strings.CutPrefix(strings.TrimSpace(line), "# flags: "); ok {
				f.flags = strings.Split(flags, ",")
				slices.Sort(f.flags)
			}
		}

		if kind == "flagged" && len(f.flags) == 0 {
			t.Fatalf("%s has no # flags: line", e.Name())
		}

		all = append(all, f)
	}

	return all
}

// check runs every check of the kit over a fixture, as kit check does.
func (f fixture) check(t *testing.T, k *Kit) []Finding {
	t.Helper()

	has := func(name string) bool {
		_, err := os.Stat(filepath.Join(f.dir, filepath.FromSlash(name)))

		return err == nil
	}

	if strings.HasSuffix(f.name, ".compose.yaml.in") {
		return k.Compose(t.Context(), f.dir, f.name, f.data, has).Findings
	}

	return append(k.Dockerfile(t.Context(), f.name, f.data, nil), hadolint(t, k, f.dir, f.name)...)
}

func rules(found []Finding) []string {
	var names []string

	for _, f := range found {
		names = append(names, f.Rule)
	}

	slices.Sort(names)

	return slices.Compact(names)
}

// TestFlagged: each flagged fixture breaks exactly the rules its comment
// names, and every rule that is on is broken by one of them.
func TestFlagged(t *testing.T) {
	t.Parallel()

	k := load(t)
	covered := map[string]bool{}

	for _, f := range fixtures(t, "flagged") {
		got := f.check(t, k)
		if !slices.Equal(rules(got), f.flags) {
			t.Errorf("%s: got %v, want %v\n%v", f.name, rules(got), f.flags, got)
		}

		for _, r := range f.flags {
			covered[r] = true
		}
	}

	for _, rules := range [][]Rule{k.Rules, k.Checks, k.Own} {
		for _, r := range Named(rules, stateOn) {
			if !covered[r] {
				t.Errorf("%s is on and no flagged fixture breaks it", r)
			}
		}
	}
}

// TestClean: correct Dockerfiles and Compose files pass, those of the rules
// the kit turns off among them.
func TestClean(t *testing.T) {
	t.Parallel()

	k := load(t)

	for _, f := range fixtures(t, "clean") {
		if got := f.check(t, k); len(got) > 0 {
			t.Errorf("%s: %v", f.name, got)
		}
	}
}

// TestTemplates: the Dockerfiles a project copies pass every check.
func TestTemplates(t *testing.T) {
	t.Parallel()

	k := load(t)

	entries, err := os.ReadDir("templates")
	if err != nil {
		t.Fatal(err)
	}

	has := func(name string) bool {
		_, err := os.Stat(filepath.Join("templates", name))

		return err == nil
	}

	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".Dockerfile") {
			continue
		}

		data, err := os.ReadFile(filepath.Join("templates", e.Name()))
		if err != nil {
			t.Fatal(err)
		}

		found := slices.Concat(k.Dockerfile(t.Context(), e.Name(), data, nil), k.Dockerignore(e.Name(), has), hadolint(t, k, "templates", e.Name()))
		if len(found) > 0 {
			t.Errorf("%s: %v", e.Name(), found)
		}
	}
}
