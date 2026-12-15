package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// migrationHistory fails when a migration the default branch already has is
// changed or removed, or when a new migration sorts before one of those. A
// database that ran the old file never runs the change, and one built fresh
// runs a history no deployed database ran. goose refuses a migration older
// than the last one applied, unless told to allow it.
func (c *checker) migrationHistory(ctx context.Context) error {
	files := c.Matched(sqlMigration)
	if len(files) == 0 {
		return step.Inapplicable("the repository has no SQL migration")
	}

	base, err := c.defaultBranchBase(ctx)
	if err != nil {
		return err
	}

	applied, err := c.migrationsAt(ctx, base)
	if err != nil || len(applied) == 0 {
		return err
	}

	kept := slices.DeleteFunc(slices.Clone(files), func(file string) bool { _, ok := applied[file]; return !ok })

	hashes, err := step.OutputFrom(ctx, c.Dir, strings.Join(kept, "\n"), "git", "hash-object", "--stdin-paths")
	if err != nil {
		return fmt.Errorf("hash the migrations: %w", err)
	}

	now := map[string]string{}
	for i, hash := range strings.Fields(hashes) {
		now[kept[i]] = hash
	}

	return historyProblems(applied, now, files)
}

// historyProblems compares the migrations the default branch has (path to
// blob hash) with the ones in the folder now.
func historyProblems(applied, now map[string]string, files []string) error {
	var problems []string

	for _, file := range slices.Sorted(mapKeys(applied)) {
		switch hash, ok := now[file]; {
		case !ok:
			problems = append(problems, file+": removed, but the default branch has it, and databases ran it: add a migration that undoes it")
		case hash != applied[file]:
			problems = append(problems, file+": changed, but the default branch has it, and databases ran the old text: put the change in a new migration")
		}
	}

	last := map[string]string{}
	for file := range applied {
		root, key := migrationKey(file)
		last[root] = max(last[root], key)
	}

	for _, file := range files {
		if _, ok := applied[file]; ok {
			continue
		}

		if root, key := migrationKey(file); last[root] != "" && key <= last[root] {
			problems = append(problems, fmt.Sprintf("%s: sorts before %s, the last migration the default branch has: name it to sort after", file, last[root]))
		}
	}

	if len(problems) == 0 {
		return nil
	}

	return errors.New(strings.Join(problems, "\n"))
}

// migrationKey returns the folder a migration's order is kept in and the name
// that orders it: the file's name, or for Drizzle's <timestamp>_<name>/migration.sql
// the folder's.
func migrationKey(file string) (string, string) {
	dir := path.Dir(file)
	if path.Base(file) == "migration.sql" {
		return path.Dir(dir), path.Base(dir)
	}

	return dir, path.Base(file)
}

// defaultBranchBase returns the commit this branch left the default branch
// at, which origin/HEAD names. A pull request's run on GitHub Actions compares
// with the branch it merges into: actions/checkout v7.0.1 fetches the branches
// but never sets origin/HEAD (src/ref-helper.ts).
func (c *checker) defaultBranchBase(ctx context.Context) (string, error) {
	ref := "refs/remotes/origin/HEAD"
	if branch := os.Getenv("GITHUB_BASE_REF"); branch != "" {
		var err error
		if ref, err = c.remoteBranch(ctx, branch); err != nil {
			return "", err
		}
	} else if _, err := step.Output(ctx, c.Dir, "git", "rev-parse", "--verify", "--quiet", ref); err != nil {
		return "", step.Inapplicable("origin/HEAD does not name the default branch to compare migrations with: git remote set-head origin --auto")
	}

	base, err := step.Output(ctx, c.Dir, "git", "merge-base", "HEAD", ref)
	if err != nil {
		return "", fmt.Errorf("find where this branch left %s, to compare migrations with it: %w\n"+
			"fetch the whole history (actions/checkout with fetch-depth: 0)", strings.TrimPrefix(ref, "refs/remotes/"), err)
	}

	return strings.TrimSpace(base), nil
}

// remoteBranch returns the ref of origin's branch as git lists it, so that no
// text from the environment reaches a command.
func (c *checker) remoteBranch(ctx context.Context, branch string) (string, error) {
	listed, err := step.Output(ctx, c.Dir, "git", "for-each-ref", "--format=%(refname)", "refs/remotes/origin/")
	if err != nil {
		return "", fmt.Errorf("list origin's branches: %w", err)
	}

	for ref := range strings.Lines(listed) {
		if ref = strings.TrimSuffix(ref, "\n"); ref == "refs/remotes/origin/"+branch {
			return ref, nil
		}
	}

	return "", fmt.Errorf("origin/%s, the branch this pull request merges into, was not fetched, to compare migrations with it: "+
		"fetch the whole history (actions/checkout with fetch-depth: 0)", branch)
}

// migrationsAt returns the migrations in commit and their blob hashes.
func (c *checker) migrationsAt(ctx context.Context, commit string) (map[string]string, error) {
	listed, err := step.Output(ctx, c.Dir, "git", "ls-tree", "-r", "-z", "--full-tree", commit)
	if err != nil {
		return nil, fmt.Errorf("list the default branch's files: %w", err)
	}

	applied := map[string]string{}

	for entry := range strings.SplitSeq(listed, "\x00") {
		// <mode> <type> <hash>\t<path>
		meta, file, ok := strings.Cut(entry, "\t")
		if fields := strings.Fields(meta); ok && len(fields) == 3 && fields[1] == "blob" && sqlMigration(file) {
			applied[file] = fields[2]
		}
	}

	return applied, nil
}

func mapKeys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}
