package sql

import (
	"strings"
	"testing"
)

func TestDerive(t *testing.T) {
	t.Parallel()

	const source = "db/drizzle/20261201120000_init/migration.sql"

	content := "CREATE TABLE \"items\" (\n\t\"id\" bigint PRIMARY KEY\n);\n--> statement-breakpoint\n" +
		"CREATE FUNCTION touch() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN NEW.at := now(); RETURN NEW; END $$;\n--> statement-breakpoint\n" +
		"CREATE INDEX CONCURRENTLY \"items_id_idx\" ON \"items\" (\"id\");\n--> statement-breakpoint\n" +
		"ALTER TABLE \"items\" ADD COLUMN \"note\" text;\n"

	got, err := Derive(source, content)
	if err != nil {
		t.Fatal(err)
	}

	header := GeneratedPrefix + source + ". DO NOT EDIT.\n-- +goose Up\n"
	want := []Derived{
		{"2026120112000001_init.sql", header + transactionTimeouts +
			"-- +goose StatementBegin\nCREATE TABLE \"items\" (\n\t\"id\" bigint PRIMARY KEY\n);\n-- +goose StatementEnd\n" +
			"-- +goose StatementBegin\nCREATE FUNCTION touch() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN NEW.at := now(); RETURN NEW; END $$;\n-- +goose StatementEnd\n"},
		{"2026120112000002_init.sql", header + "-- +goose NO TRANSACTION\n" + concurrentTimeouts +
			"-- +goose StatementBegin\nCREATE INDEX CONCURRENTLY \"items_id_idx\" ON \"items\" (\"id\");\n-- +goose StatementEnd\n"},
		{"2026120112000003_init.sql", header + transactionTimeouts +
			"-- +goose StatementBegin\nALTER TABLE \"items\" ADD COLUMN \"note\" text;\n-- +goose StatementEnd\n"},
	}

	if len(got) != len(want) {
		t.Fatalf("derived %d files, want %d: %v", len(got), len(want), got)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Errorf("file %d:\n%s\n%s\nwant:\n%s\n%s", i+1, got[i].Name, got[i].Content, want[i].Name, want[i].Content)
		}

		if m := ReadMigration(got[i].Content); len(m.Statements) == 0 {
			t.Errorf("%s reads as no statements", got[i].Name)
		}
	}

	if f := (&Kit{}).CheckMigration(got[1].Name, got[1].Content); len(f) != 0 {
		t.Errorf("the concurrent part breaks the kit's own checks: %v", f)
	}
}

func TestDeriveRefuses(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct{ name, source, content, err string }{
		{"a file drizzle-kit did not write", "db/drizzle/init.sql", "SELECT 1;\n", "not a drizzle-kit migration"},
		{"an annotation", "db/drizzle/20261201120000_init/migration.sql", "SELECT '\n-- +goose Down\n';\n", "holds +goose"},
		{"too many parts", "db/drizzle/20261201120000_init/migration.sql", strings.Repeat("VACUUM items;\n", 100), "100 parts"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if _, err := Derive(tt.source, tt.content); err == nil || !strings.Contains(err.Error(), tt.err) {
				t.Errorf("derive: %v, want an error with %q", err, tt.err)
			}
		})
	}
}
