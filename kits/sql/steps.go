package sql

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// squawkFinding is one entry of squawk's JSON report. Its lines and columns
// count from 0.
type squawkFinding struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Level    string `json:"level"`
	Message  string `json:"message"`
	RuleName string `json:"rule_name"`
}

// sqlMigration matches a SQL file goose applies or drizzle-kit wrote: one
// under a folder named migrations or drizzle, and drizzle-kit's
// <time>_<name>/migration.sql in any folder. A testdata folder holds test
// data, which nothing applies.
func sqlMigration(file string) bool {
	if path.Ext(file) != ".sql" || !outsideTestdata(file) {
		return false
	}

	if _, drizzle := DrizzleMigration(file); drizzle {
		return true
	}

	return slices.ContainsFunc(strings.Split(path.Dir(file), "/"), func(part string) bool {
		return part == "migrations" || part == "drizzle"
	})
}

// gooseMigration matches the migrations goose applies: every SQL migration
// but drizzle-kit's own files, from which the kit derives goose's.
func gooseMigration(file string) bool {
	_, drizzle := DrizzleMigration(file)

	return sqlMigration(file) && !drizzle
}

// squawkSettings are the names squawk reads its settings from.
func squawkSettings(file string) bool {
	base := path.Base(file)

	return base == ".squawk.toml" || base == "squawk.toml"
}

// sqlProject loads the SQL kit and the sql section of the project's
// agentic-kit.yaml.
func sqlProject(r *step.Repo) (*Kit, *Project, error) {
	k, err := Load()
	if err != nil {
		return nil, nil, err
	}

	data, err := os.ReadFile(filepath.Join(r.Module, step.ProjectFile))
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", step.ProjectFile, err)
	}

	p, err := k.ParseProject(data, step.ProjectFile)

	return k, p, err
}

// report prints what is left of a step's findings once the project's
// exceptions for the step's rules have lifted theirs.
func report(p *Project, findings []Finding, rules []string, problems ...error) error {
	kept, unused := p.Lift(findings, rules)
	if len(kept) > 0 {
		problems = append(problems, errors.New(Strings(kept)))
	}

	return errors.Join(append(problems, unused...)...)
}

// migrations runs squawk on each migration as goose runs it: the Up section
// alone, inside a transaction unless the file says NO TRANSACTION, with the
// SQL kit's decisions and the project's PostgreSQL release. A Down section is
// the goose step's to refuse.
func Squawk(ctx context.Context, r *step.Repo) error {
	files := r.Matched(gooseMigration)
	settings := r.Matched(squawkSettings)

	if len(files)+len(settings) == 0 {
		return step.Inapplicable("the repository has no SQL migration")
	}

	k, p, err := sqlProject(r)
	if err != nil {
		return err
	}

	var findings []Finding

	for _, file := range settings {
		findings = append(findings, k.Report(file, 0, "squawk-settings", ""))
	}

	// squawk reads copies of the Up sections, at the same paths, so its
	// report names the files as they are.
	dir, err := os.MkdirTemp("", "kit-squawk-")
	if err != nil {
		return fmt.Errorf("make a folder for the Up sections: %w", err)
	}

	found, err := squawkUpSections(r, ctx, k, p, dir, files)
	findings = append(findings, found...)

	rules := append(Named(k.Rules, "on"), "squawk-settings")

	return errors.Join(r.JudgeLines(files, squawkIgnore), report(p, findings, rules, err), os.RemoveAll(dir))
}

func squawkUpSections(r *step.Repo, ctx context.Context, k *Kit, p *Project, dir string, files []string) ([]Finding, error) {
	repo, err := os.OpenRoot(r.Dir)
	if err != nil {
		return nil, fmt.Errorf("open the repository: %w", err)
	}

	sections, err := os.OpenRoot(dir)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open the folder for the Up sections: %w", err), repo.Close())
	}

	var inTransaction, alone []string

	contents := map[string]string{}

	for _, file := range files {
		data, readErr := repo.ReadFile(file)
		if readErr != nil {
			return nil, errors.Join(fmt.Errorf("read %s: %w", file, readErr), repo.Close(), sections.Close())
		}

		m := ReadMigration(string(data))
		contents[file] = string(data)

		writeErr := sections.MkdirAll(filepath.Dir(file), 0o750)
		if writeErr == nil {
			writeErr = sections.WriteFile(file, []byte(m.Up), 0o600)
		}

		if writeErr != nil {
			return nil, errors.Join(fmt.Errorf("copy the Up section of %s: %w", file, writeErr), repo.Close(), sections.Close())
		}

		// A name is passed with ./ before it: a file called --version is a
		// file. squawk reads each name as a glob (glob::glob in
		// crates/squawk/src/file_finding.rs), so its metacharacters are
		// escaped: app/[id].sql is that file, not app/i.sql.
		name := "./" + step.GlobEscaper.Replace(file)
		if m.Transaction {
			inTransaction = append(inTransaction, name)
		} else {
			alone = append(alone, name)
		}
	}

	problems := []error{repo.Close(), sections.Close()}

	var findings []Finding

	for _, run := range []struct {
		flag  string
		files []string
	}{{"--assume-in-transaction", inTransaction}, {"--no-assume-in-transaction", alone}} {
		if len(run.files) == 0 {
			continue
		}

		found, err := squawk(ctx, k, p, dir, run.flag, run.files)
		problems = append(problems, err)

		for _, f := range found {
			if !ConcurrentTimeout(contents[f.File], f.Line, f.Rule) {
				findings = append(findings, f)
			}
		}
	}

	return findings, errors.Join(problems...)
}

// squawk runs squawk with the kit's decisions on the command line and an
// empty settings file, so no .squawk.toml in the folder or above it is read
// (crates/squawk/src/config.rs at v2.75.0).
func squawk(ctx context.Context, k *Kit, p *Project, dir, transaction string, files []string) ([]Finding, error) {
	args := append([]string{"--config", os.DevNull, "--reporter", "json", transaction}, k.SquawkArgs(p.Postgres)...)
	args = append(args, files...)

	// squawk exits 1 when it finds something, so its report is read either way.
	stdout, stderr, err := step.Execute(ctx, dir, "", nil, "squawk", args...)

	var report []squawkFinding
	if jsonErr := json.Unmarshal([]byte(stdout), &report); jsonErr != nil {
		return nil, errors.Join(err, errors.New(strings.TrimSpace(stdout+"\n"+stderr)))
	}

	findings := make([]Finding, 0, len(report))
	for _, f := range report {
		findings = append(findings, Finding{
			File: strings.TrimPrefix(f.File, "./"), Line: f.Line + 1, Rule: f.RuleName, Message: f.Message,
		})
	}

	return findings, nil
}

// squawkIgnore refuses every squawk-ignore comment: an exception lifts a
// rule for one migration in agentic-kit.yaml, where a review sees it, and a
// migration is one change, so a file is as narrow as a statement.
var squawkIgnore = step.EachLine(func(line string) string {
	// In any comment, it reads every statement of the file as if no
	// transaction held it (has_disable_assume_in_transaction in
	// crates/squawk_linter/src/ignore.rs).
	if strings.Contains(line, "squawk-disable-assume-in-transaction") {
		return "squawk-disable-assume-in-transaction: kit check reads each migration as goose runs it; " +
			"a migration that must run outside a transaction says so with -- +goose NO TRANSACTION"
	}

	return squawkIgnoreComment(line)
})

var squawkIgnoreComment = step.Refused(regexp.MustCompile(`squawk-ignore`),
	"squawk-ignore", "agentic-kit.yaml under sql.exceptions, with the rule, the file and why")

// gooseRules are the SQL kit's checks of goose migrations.
func gooseRules() []string {
	return []string{"no-down", "transaction", "no-transaction", "migration-version", "table-rewrite", "postgres-19", "set-expression"}
}

// logTime is the date and time Go's log package puts before what goose
// validate prints.
var logTime = regexp.MustCompile(`(?m)^\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2} `)

// gooseMigrations checks each migration the way goose reads it, with goose
// validate, which parses the file and its name and runs nothing, and with the
// SQL kit's own checks: no Down section, nothing a transaction refuses in a
// file that runs in one, one such statement alone in a NO TRANSACTION file,
// and one version per file in a folder.
func Goose(ctx context.Context, r *step.Repo) error {
	files := r.Matched(gooseMigration)
	if len(files) == 0 {
		return step.Inapplicable("the repository has no SQL migration")
	}

	k, p, err := sqlProject(r)
	if err != nil {
		return err
	}

	var (
		findings []Finding
		problems []error
		folders  = map[string][]string{}
	)

	for _, file := range files {
		data, err := r.Read(file)
		if err != nil {
			return err
		}

		folders[path.Dir(file)] = append(folders[path.Dir(file)], file)
		findings = append(findings, k.CheckMigration(file, string(data))...)
		findings = append(findings, k.CheckStatements(file, string(data), p.Postgres)...)

		if UpDownName(file) {
			findings = append(findings, k.Report(file, 0, "no-down", "a .up.sql and .down.sql pair is golang-migrate's layout"))
		}

		// goose reads .env unless told not to (cmd/goose/main.go at v3.30.2).
		if _, stderr, err := step.Execute(ctx, r.Dir, "", nil, "goose", "-env", "none", "-dir", "./"+file, "validate"); err != nil {
			problems = append(problems, step.Failure("", logTime.ReplaceAllString(stderr, ""), err))
		}
	}

	for _, folder := range slices.Sorted(mapKeys(folders)) {
		findings = append(findings, k.CheckVersions(folders[folder])...)
	}

	return report(p, findings, gooseRules(), problems...)
}

// drizzleRules are the SQL kit's checks of Drizzle projects.
func drizzleRules() []string {
	return []string{"drizzle-folder", "drizzle-derived", "drizzle-timestamptz", "drizzle-bigint"}
}

// outsideTestdata reports whether a file is outside every testdata folder.
func outsideTestdata(file string) bool {
	return !slices.Contains(strings.Split(path.Dir(file), "/"), "testdata")
}

// drizzleInput matches a migration drizzle-kit wrote.
func drizzleInput(file string) bool {
	_, ok := DrizzleMigration(file)

	return ok && outsideTestdata(file)
}

// drizzle checks a Drizzle project: every folder drizzle-kit writes to is
// named in sql.drizzle, the goose files are exactly the ones the kit derives
// from drizzle-kit's migrations, and the schema's columns are timestamptz and
// bigint.
func CheckDrizzle(ctx context.Context, r *step.Repo) error {
	k, p, err := sqlProject(r)
	if err != nil {
		return err
	}

	inputs := r.Matched(drizzleInput)

	var findings []Finding

	schemas := 0

	for _, file := range r.Matched(func(file string) bool { return Script(file) && outsideTestdata(file) }) {
		data, err := r.Read(file)
		if err != nil {
			return err
		}

		if bytes.Contains(data, []byte("drizzle-orm/pg-core")) {
			schemas++
			findings = append(findings, k.CheckSchema(file, string(data))...)
		}
	}

	if len(inputs) == 0 && len(p.Drizzle) == 0 && schemas == 0 {
		return step.Inapplicable("the repository has no Drizzle schema or drizzle-kit migration")
	}

	for _, out := range unnamedOuts(inputs, p.Drizzle) {
		findings = append(findings, k.Report(out, 0, "drizzle-folder", ""))
	}

	for _, d := range p.Drizzle {
		want, err := derive(r, inputs, d)
		if err != nil {
			return err
		}

		have, err := gooseFolder(r, d.Goose)
		if err != nil {
			return err
		}

		for _, name := range slices.Sorted(mapKeys(want)) {
			switch got, ok := have[name]; {
			case !ok:
				findings = append(findings, k.Report(path.Join(d.Goose, name), 0, "drizzle-derived", "missing"))
			case got != want[name]:
				findings = append(findings, k.Report(path.Join(d.Goose, name), 0, "drizzle-derived", "changed"))
			}
		}

		for _, name := range slices.Sorted(mapKeys(have)) {
			if _, ok := want[name]; !ok {
				findings = append(findings, k.Report(path.Join(d.Goose, name), 0, "drizzle-derived", "derived from no drizzle-kit migration"))
			}
		}
	}

	return report(p, findings, drizzleRules())
}

// unnamedOuts returns the folders drizzle-kit wrote migrations to that no
// sql.drizzle entry names.
func unnamedOuts(inputs []string, named []Drizzle) []string {
	var outs []string

	for _, file := range inputs {
		out, _ := DrizzleMigration(file)
		if !slices.ContainsFunc(named, func(d Drizzle) bool { return d.Out == out }) && !slices.Contains(outs, out) {
			outs = append(outs, out)
		}
	}

	return outs
}

// derive returns the goose files the kit derives from the drizzle-kit
// migrations of one entry, by name.
func derive(r *step.Repo, inputs []string, d Drizzle) (map[string]string, error) {
	var mine []string

	for _, file := range inputs {
		if out, _ := DrizzleMigration(file); out == d.Out {
			mine = append(mine, file)
		}
	}

	return DeriveFolder(mine, func(file string) (string, error) {
		data, err := r.Read(file)

		return string(data), err
	})
}

// gooseFolder returns the SQL files directly in a folder, by name.
func gooseFolder(r *step.Repo, folder string) (map[string]string, error) {
	files := map[string]string{}

	for _, file := range r.Files {
		if path.Dir(file) == folder && path.Ext(file) == ".sql" {
			data, err := r.Read(file)
			if err != nil {
				return nil, err
			}

			files[path.Base(file)] = string(data)
		}
	}

	return files, nil
}

// drizzleFix writes the goose files the kit derives from drizzle-kit's
// migrations, and removes the derived files no migration derives any more. A
// file in the goose folder the kit did not write stays, for kit check to
// report.
func FixDrizzle(ctx context.Context, r *step.Repo) error {
	_, p, err := sqlProject(r)
	if err != nil {
		return err
	}

	if len(p.Drizzle) == 0 {
		return step.Inapplicable("agentic-kit.yaml names no sql.drizzle folder")
	}

	root, err := os.OpenRoot(r.Dir)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	inputs := r.Matched(drizzleInput)

	var problems []error

	for _, d := range p.Drizzle {
		want, err := derive(r, inputs, d)
		if err != nil {
			problems = append(problems, err)

			continue
		}

		have, err := gooseFolder(r, d.Goose)
		if err != nil {
			problems = append(problems, err)

			continue
		}

		problems = append(problems, root.MkdirAll(d.Goose, 0o750))

		for name, content := range want {
			if have[name] != content {
				problems = append(problems, root.WriteFile(path.Join(d.Goose, name), []byte(content), 0o644))
			}
		}

		for name, content := range have {
			if _, ok := want[name]; !ok && strings.HasPrefix(content, GeneratedPrefix) {
				problems = append(problems, root.Remove(path.Join(d.Goose, name)))
			}
		}
	}

	return errors.Join(append(problems, root.Close())...)
}

// runnerRules are the SQL kit's checks of what applies migrations.
func runnerRules() []string {
	return []string{"drizzle-migrator", "drizzle-kit-apply", "migration-runner", "goose-provider"}
}

// migrationRunners checks that goose alone applies migrations: no
// drizzle-orm migrator, no drizzle-kit migrate or push, no other runner, and
// goose's Provider with a session lock in Go.
func MigrationRunner(ctx context.Context, r *step.Repo) error {
	files := r.Matched(func(file string) bool {
		parts := strings.Split(path.Dir(file), "/")

		return RunnerFile(file) &&
			!slices.ContainsFunc(parts, func(p string) bool { return p == "testdata" || p == "vendor" || p == "node_modules" })
	})

	k, p, err := sqlProject(r)
	if err != nil {
		return err
	}

	var findings []Finding

	for _, file := range files {
		data, err := r.Read(file)
		if err != nil {
			return err
		}

		findings = append(findings, k.CheckRunners(file, data)...)
	}

	return report(p, findings, runnerRules())
}

// migrationHistory fails when a migration the default branch already has is
// changed or removed, or when a new migration sorts before one of those. A
// database that ran the old file never runs the change, and one built fresh
// runs a history no deployed database ran. goose refuses a migration older
// than the last one applied, unless told to allow it.
func MigrationHistory(ctx context.Context, r *step.Repo) error {
	files := r.Matched(sqlMigration)
	if len(files) == 0 {
		return step.Inapplicable("the repository has no SQL migration")
	}

	base, err := defaultBranchBase(r, ctx)
	if err != nil {
		return err
	}

	applied, err := migrationsAt(r, ctx, base)
	if err != nil || len(applied) == 0 {
		return err
	}

	kept := slices.DeleteFunc(slices.Clone(files), func(file string) bool { _, ok := applied[file]; return !ok })

	hashes, err := step.OutputFrom(ctx, r.Dir, strings.Join(kept, "\n"), "git", "hash-object", "--stdin-paths")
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
func defaultBranchBase(r *step.Repo, ctx context.Context) (string, error) {
	ref := "refs/remotes/origin/HEAD"
	if branch := os.Getenv("GITHUB_BASE_REF"); branch != "" {
		var err error
		if ref, err = remoteBranch(r, ctx, branch); err != nil {
			return "", err
		}
	} else if _, err := step.Output(ctx, r.Dir, "git", "rev-parse", "--verify", "--quiet", ref); err != nil {
		return "", step.Inapplicable("origin/HEAD does not name the default branch to compare migrations with: git remote set-head origin --auto")
	}

	base, err := step.Output(ctx, r.Dir, "git", "merge-base", "HEAD", ref)
	if err != nil {
		return "", fmt.Errorf("find where this branch left %s, to compare migrations with it: %w\n"+
			"fetch the whole history (actions/checkout with fetch-depth: 0)", strings.TrimPrefix(ref, "refs/remotes/"), err)
	}

	return strings.TrimSpace(base), nil
}

// remoteBranch returns the ref of origin's branch as git lists it, so that no
// text from the environment reaches a command.
func remoteBranch(r *step.Repo, ctx context.Context, branch string) (string, error) {
	listed, err := step.Output(ctx, r.Dir, "git", "for-each-ref", "--format=%(refname)", "refs/remotes/origin/")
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
func migrationsAt(r *step.Repo, ctx context.Context, commit string) (map[string]string, error) {
	listed, err := step.Output(ctx, r.Dir, "git", "ls-tree", "-r", "-z", "--full-tree", commit)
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
