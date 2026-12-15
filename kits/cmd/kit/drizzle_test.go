package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sqlkit "github.com/WolfieLeader/agentic-kit/kits/sql"
)

// TestDrizzleFixDerivesGooseFiles writes goose's files from drizzle-kit's
// migration, passes the SQL steps on them, and fails the drizzle step once a
// derived file is edited by hand or drizzle-kit writes a migration the kit has
// not derived.
func TestDrizzleFixDerivesGooseFiles(t *testing.T) {
	t.Parallel()

	files := passing()
	files["agentic-kit.yaml"] += "sql:\n  drizzle:\n    - out: drizzle\n      goose: db/migrations\n"
	files["drizzle/20261201120000_init/migration.sql"] = "CREATE TABLE \"items\" (\n\t\"id\" bigint PRIMARY KEY\n);\n" +
		"--> statement-breakpoint\nCREATE INDEX CONCURRENTLY \"items_id_idx\" ON \"items\" (\"id\");\n"
	dir := repository(t, ".", files)

	steps := only("squawk", "goose", "drizzle", "migration runner")

	fix, err := newChecker(t.Context(), dir, true, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	if err = sqlkit.FixDrizzle(t.Context(), &fix.Repo); err != nil {
		t.Fatalf("drizzle fix: %v", err)
	}

	derived, err := filepath.Glob(filepath.Join(dir, "db", "migrations", "*.sql"))
	if err != nil || len(derived) != 2 {
		t.Fatalf("derived %v (%v), want a file for the table and one for the concurrent index", derived, err)
	}

	check := func(want string) {
		t.Helper()

		c, err := newChecker(t.Context(), dir, true, false)
		if err != nil {
			t.Fatalf("read the repository: %v", err)
		}

		var out bytes.Buffer

		err = c.run(t.Context(), steps, &out)
		if want == "" && err != nil {
			t.Fatalf("check: %v, want a pass\n%s", err, out.String())
		}

		if want != "" && (err == nil || !strings.Contains(out.String(), want)) {
			t.Fatalf("check: %v, want a failure with %q\n%s", err, want, out.String())
		}
	}

	check("")

	if err = os.WriteFile(derived[0], []byte("-- +goose Up\nSELECT 1;\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	check("db/migrations/2026120112000001_init.sql: drizzle-derived: changed")

	if err = sqlkit.FixDrizzle(t.Context(), &fix.Repo); err != nil {
		t.Fatalf("drizzle fix: %v", err)
	}

	check("")

	write(t, dir, "drizzle/20261202120000_more/migration.sql", "CREATE TABLE \"more\" (\"id\" bigint PRIMARY KEY);\n")
	check("db/migrations/2026120212000001_more.sql: drizzle-derived: missing")
}
