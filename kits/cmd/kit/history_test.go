package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sqlkit "github.com/WolfieLeader/agentic-kit/kits/sql"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// TestMigrationHistory changes a repository whose default branch, which
// origin/HEAD names, has two migrations, and runs the step on the change.
func TestMigrationHistory(t *testing.T) {
	t.Parallel()

	base := map[string]string{
		"migrations/001_init.sql":                       "-- +goose Up\nCREATE TABLE a (id int);\n",
		"migrations/002_more.sql":                       "-- +goose Up\nCREATE TABLE b (id int);\n",
		"drizzle/20260101000000_init/migration.sql":     "CREATE TABLE c (id int);\n",
		"drizzle/20260201000000_next/migration.sql":     "CREATE TABLE d (id int);\n",
		"db/queries/users.sql":                          "SELECT 1;\n",
		"migrations/README.md":                          "# Migrations\n",
		"drizzle/20260201000000_next/snapshot.json":     "{}\n",
		"services/api/migrations/001_users.sql":         "-- +goose Up\nCREATE TABLE u (id int);\n",
		"services/api/migrations/002_users_indexes.sql": "-- +goose Up\nSELECT 1;\n",
	}

	for _, tt := range []struct {
		name  string
		write map[string]string
		drop  []string
		want  []string
	}{
		{name: "a new migration after the last", write: map[string]string{
			"migrations/003_add.sql":                   "-- +goose Up\nCREATE TABLE e (id int);\n",
			"drizzle/20260301000000_add/migration.sql": "CREATE TABLE f (id int);\n",
		}},
		{name: "a file that is not a migration changes", write: map[string]string{"db/queries/users.sql": "SELECT 2;\n"}},
		{
			name: "an applied migration is edited", write: map[string]string{"migrations/002_more.sql": "-- +goose Up\nCREATE TABLE b (id bigint);\n"},
			want: []string{"migrations/002_more.sql: changed, but the default branch has it"},
		},
		{
			name: "an applied Drizzle migration is edited", write: map[string]string{"drizzle/20260101000000_init/migration.sql": "CREATE TABLE c (id bigint);\n"},
			want: []string{"drizzle/20260101000000_init/migration.sql: changed"},
		},
		{
			name: "an applied migration is removed", drop: []string{"migrations/001_init.sql"},
			want: []string{"migrations/001_init.sql: removed, but the default branch has it"},
		},
		{
			name: "an applied migration is renamed", drop: []string{"migrations/002_more.sql"},
			write: map[string]string{"migrations/004_more.sql": "-- +goose Up\nCREATE TABLE b (id int);\n"},
			want:  []string{"migrations/002_more.sql: removed"},
		},
		{
			name: "a new migration sorts before the last", write: map[string]string{"migrations/001_early.sql": "-- +goose Up\nSELECT 1;\n"},
			want: []string{"migrations/001_early.sql: sorts before 002_more.sql"},
		},
		{
			name: "a new Drizzle migration sorts before the last", write: map[string]string{"drizzle/20260115000000_mid/migration.sql": "SELECT 1;\n"},
			want: []string{"drizzle/20260115000000_mid/migration.sql: sorts before 20260201000000_next"},
		},
		{name: "each folder keeps its own order", write: map[string]string{"services/api/migrations/003_x.sql": "-- +goose Up\nSELECT 1;\n"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := folder(t, base)
			git(t, dir, "init", "-q", "-b", "main")
			git(t, dir, "add", "-A")
			git(t, dir, "commit", "-q", "-m", "base")
			git(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
			git(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
			git(t, dir, "switch", "-q", "-c", "change")

			for name, content := range tt.write {
				write(t, dir, name, content)
			}

			for _, name := range tt.drop {
				if err := os.Remove(filepath.Join(dir, name)); err != nil {
					t.Fatal(err)
				}
			}

			c, err := newChecker(t.Context(), dir, true, true)
			if err != nil {
				t.Fatalf("read the repository: %v", err)
			}

			err = sqlkit.MigrationHistory(t.Context(), &c.Repo)
			if len(tt.want) == 0 {
				if err != nil {
					t.Errorf("migrationHistory = %v, want nothing", err)
				}

				return
			}

			for _, want := range tt.want {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("migrationHistory = %v, want %q", err, want)
				}
			}
		})
	}
}

// TestMigrationHistoryNeedsTheDefaultBranch checks the step without
// origin/HEAD, and with a shallow history it cannot compare.
func TestMigrationHistoryNeedsTheDefaultBranch(t *testing.T) {
	alone(t)

	dir := folder(t, map[string]string{"migrations/001_init.sql": "-- +goose Up\nSELECT 1;\n"})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "base")

	c, err := newChecker(t.Context(), dir, true, true)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	var nothing step.Inapplicable
	if err = sqlkit.MigrationHistory(t.Context(), &c.Repo); !errors.As(err, &nothing) || !strings.Contains(err.Error(), "git remote set-head origin --auto") {
		t.Errorf("migrationHistory without origin/HEAD = %v, want a skip that says how to set it", err)
	}

	// A pull request's run names the branch it merges into, and
	// actions/checkout fetches that branch but sets no origin/HEAD.
	t.Setenv("GITHUB_BASE_REF", "release")

	if err = sqlkit.MigrationHistory(t.Context(), &c.Repo); err == nil || errors.As(err, &nothing) || !strings.Contains(err.Error(), "origin/release") {
		t.Errorf("migrationHistory in a pull request without its base branch = %v, want a failure", err)
	}

	git(t, dir, "update-ref", "refs/remotes/origin/release", "HEAD")
	write(t, dir, "migrations/001_init.sql", "-- +goose Up\nSELECT 3;\n")

	if err = sqlkit.MigrationHistory(t.Context(), &c.Repo); err == nil || !strings.Contains(err.Error(), "migrations/001_init.sql: changed") {
		t.Errorf("migrationHistory in a pull request = %v, want the change found", err)
	}

	write(t, dir, "migrations/001_init.sql", "-- +goose Up\nSELECT 1;\n")
	t.Setenv("GITHUB_BASE_REF", "")

	// origin/HEAD names a commit this branch shares no history with.
	git(t, dir, "switch", "-q", "--orphan", "other")
	write(t, dir, "migrations/001_init.sql", "-- +goose Up\nSELECT 2;\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "other")
	git(t, dir, "update-ref", "refs/remotes/origin/main", "main")
	git(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")

	if err = sqlkit.MigrationHistory(t.Context(), &c.Repo); err == nil || errors.As(err, &nothing) || !strings.Contains(err.Error(), "fetch-depth: 0") {
		t.Errorf("migrationHistory with no shared history = %v, want a failure that says to fetch it", err)
	}
}
