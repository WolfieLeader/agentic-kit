package sql

import (
	"encoding/json/v2"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// migrationFixture is a goose migration of testdata/fixtures, the rules its
// "-- want:" line says it breaks, and the PostgreSQL major its
// "-- postgres:" line declares, 18 without one.
type migrationFixture struct {
	name, path, content string
	want                []string
	postgres            int
}

func migrationFixtures(t *testing.T, kind string) []migrationFixture {
	t.Helper()

	files, err := filepath.Glob(filepath.Join("testdata", "fixtures", kind, "*.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no %s fixtures: %v", kind, err)
	}

	all := make([]migrationFixture, 0, len(files))

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}

		f := migrationFixture{name: filepath.Base(file), path: file, content: string(data), postgres: oldestPostgres}

		for line := range strings.Lines(f.content) {
			line = strings.TrimSpace(line)
			if want, ok := strings.CutPrefix(line, "-- want: "); ok {
				f.want = strings.Split(want, ", ")
			}

			if v, ok := strings.CutPrefix(line, "-- postgres: "); ok {
				if f.postgres, err = strconv.Atoi(v); err != nil {
					t.Fatalf("%s: %v", file, err)
				}
			}
		}

		if kind == "flagged" && len(f.want) == 0 {
			t.Fatalf("%s has no -- want: line", file)
		}

		all = append(all, f)
	}

	return all
}

// check runs squawk with the kit's decisions on the Up section, as goose runs
// it, and the kit's own checks, as kit check does, and returns the rules that
// fire.
func (f migrationFixture) check(t *testing.T, k *Kit) []string {
	t.Helper()

	m := ReadMigration(f.content)
	up := filepath.Join(t.TempDir(), f.name)

	if err := os.WriteFile(up, []byte(m.Up), 0o600); err != nil {
		t.Fatal(err)
	}

	transaction := "--assume-in-transaction"
	if !m.Transaction {
		transaction = "--no-assume-in-transaction"
	}

	args := append([]string{"--config", os.DevNull, "--reporter", "json", transaction}, k.SquawkArgs(f.postgres)...)
	out, err := exec.CommandContext(t.Context(), "squawk", append(args, up)...).Output()

	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("squawk: %v", err)
	}

	var report []struct {
		Line int    `json:"line"`
		Rule string `json:"rule_name"`
	}

	if err := json.Unmarshal(out, &report); err != nil {
		t.Fatalf("squawk's report: %v\n%s", err, out)
	}

	var rules []string

	for _, r := range report {
		if !ConcurrentTimeout(f.content, r.Line+1, r.Rule) {
			rules = append(rules, r.Rule)
		}
	}

	for _, found := range slices.Concat(k.CheckMigration(f.name, f.content), k.CheckStatements(f.name, f.content, f.postgres)) {
		rules = append(rules, found.Rule)
	}

	slices.Sort(rules)

	return slices.Compact(rules)
}

// TestMigrationFixtures runs the pinned squawk and the kit's own checks over
// every fixture: a flagged one breaks exactly the rules it names, a clean
// one, written the way the messages say, breaks none, and every rule that is
// on is broken by some flagged fixture.
func TestMigrationFixtures(t *testing.T) {
	t.Parallel()

	k := load(t)
	covered := map[string]bool{}

	for _, f := range migrationFixtures(t, "flagged") {
		got := f.check(t, k)
		want := slices.Sorted(slices.Values(f.want))

		if !slices.Equal(got, want) {
			t.Errorf("%s: broke %v, want %v", f.name, got, want)
		}

		for _, r := range got {
			covered[r] = true
		}
	}

	for _, f := range migrationFixtures(t, "clean") {
		if got := f.check(t, k); len(got) > 0 {
			t.Errorf("%s: broke %v, want none", f.name, got)
		}
	}

	for _, r := range slices.Concat(Named(k.Rules, stateOn), migrationChecks) {
		if !covered[r] {
			t.Errorf("no flagged fixture breaks %s", r)
		}
	}
}

// migrationChecks are the kit's own checks of one migration file.
var migrationChecks = []string{"no-down", "transaction", "no-transaction", "table-rewrite", "postgres-19", "set-expression"}
