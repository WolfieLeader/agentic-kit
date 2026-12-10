package main

import (
	"strings"
	"testing"
)

func TestCheckMigrationContent(t *testing.T) {
	t.Parallel()

	clean := []struct {
		name string
		sql  string
	}{
		{
			name: "create table with goose down drop",
			sql:  "-- +goose Up\nCREATE TABLE IF NOT EXISTS users (id uuid PRIMARY KEY);\n-- +goose Down\nDROP TABLE IF EXISTS users;\n",
		},
		{
			name: "add column not null with default",
			sql:  "-- +goose Up\nALTER TABLE users ADD COLUMN role text NOT NULL DEFAULT 'member';\n",
		},
		{
			name: "contract approved on previous line",
			sql:  "-- +goose Up\n-- contract-ok: column unused since v2.4\nALTER TABLE users DROP COLUMN legacy_name;\n",
		},
		{
			name: "contract approved inline",
			sql:  "TRUNCATE TABLE scratch_events; -- contract-ok: ephemeral staging cache\n",
		},
	}

	for _, tt := range clean {
		t.Run("clean/"+tt.name, func(t *testing.T) {
			t.Parallel()

			if got := checkMigrationContent("migrations/001.sql", tt.sql); len(got) > 0 {
				t.Errorf("unexpected problems: %v", got)
			}
		})
	}

	flagged := []struct {
		name string
		sql  string
		want string
	}{
		{
			name: "drop table",
			sql:  "-- +goose Up\nDROP TABLE users;\n",
			want: "DROP TABLE",
		},
		{
			name: "drop column",
			sql:  "ALTER TABLE users DROP COLUMN old_col;\n",
			want: "DROP COLUMN",
		},
		{
			name: "truncate",
			sql:  "SET lock_timeout = '1s';\nTRUNCATE TABLE users;\n",
			want: "TRUNCATE",
		},
		{
			name: "rename column",
			sql:  "ALTER TABLE users RENAME COLUMN a TO b;\n",
			want: "RENAME",
		},
		{
			name: "alter column type multiline",
			sql:  "ALTER TABLE users\n  ALTER COLUMN age TYPE bigint;\n",
			want: "ALTER COLUMN ... TYPE",
		},
		{
			name: "add column not null without default",
			sql:  "ALTER TABLE users ADD COLUMN email text NOT NULL;\n",
			want: "NOT NULL without DEFAULT",
		},
		{
			name: "bare contract-ok without reason",
			sql:  "-- contract-ok:\nDROP TABLE users;\n",
			want: "requires a non-empty reason",
		},
	}

	for _, tt := range flagged {
		t.Run("flagged/"+tt.name, func(t *testing.T) {
			t.Parallel()

			got := checkMigrationContent("migrations/002.sql", tt.sql)
			joined := strings.Join(got, "\n")
			if !strings.Contains(joined, tt.want) {
				t.Errorf("problems = %q, want substring %q", joined, tt.want)
			}
		})
	}
}
