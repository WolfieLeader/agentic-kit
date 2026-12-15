package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
	sqlkit "github.com/WolfieLeader/agentic-kit/kits/sql"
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

	if _, drizzle := sqlkit.DrizzleMigration(file); drizzle {
		return true
	}

	return slices.ContainsFunc(strings.Split(path.Dir(file), "/"), func(part string) bool {
		return part == "migrations" || part == "drizzle"
	})
}

// gooseMigration matches the migrations goose applies: every SQL migration
// but drizzle-kit's own files, from which the kit derives goose's.
func gooseMigration(file string) bool {
	_, drizzle := sqlkit.DrizzleMigration(file)

	return sqlMigration(file) && !drizzle
}

// squawkSettings are the names squawk reads its settings from.
func squawkSettings(file string) bool {
	base := path.Base(file)

	return base == ".squawk.toml" || base == "squawk.toml"
}

// sqlProject loads the SQL kit and the sql section of the project's
// agentic-kit.yaml.
func (c *checker) sqlProject() (*sqlkit.Kit, *sqlkit.Project, error) {
	k, err := sqlkit.Load()
	if err != nil {
		return nil, nil, err
	}

	data, err := os.ReadFile(filepath.Join(c.Module, kit.ProjectFile))
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", kit.ProjectFile, err)
	}

	p, err := k.ParseProject(data, kit.ProjectFile)

	return k, p, err
}

// report prints what is left of a step's findings once the project's
// exceptions for the step's rules have lifted theirs.
func report(p *sqlkit.Project, findings []sqlkit.Finding, rules []string, problems ...error) error {
	kept, unused := p.Lift(findings, rules)
	if len(kept) > 0 {
		problems = append(problems, errors.New(sqlkit.Strings(kept)))
	}

	return errors.Join(append(problems, unused...)...)
}

// migrations runs squawk on each migration as goose runs it: the Up section
// alone, inside a transaction unless the file says NO TRANSACTION, with the
// SQL kit's decisions and the project's PostgreSQL release. A Down section is
// the goose step's to refuse.
func (c *checker) migrations(ctx context.Context) error {
	files := c.Matched(gooseMigration)
	settings := c.Matched(squawkSettings)

	if len(files)+len(settings) == 0 {
		return step.Inapplicable("the repository has no SQL migration")
	}

	k, p, err := c.sqlProject()
	if err != nil {
		return err
	}

	var findings []sqlkit.Finding

	for _, file := range settings {
		findings = append(findings, k.Report(file, 0, "squawk-settings", ""))
	}

	// squawk reads copies of the Up sections, at the same paths, so its
	// report names the files as they are.
	dir, err := os.MkdirTemp("", "kit-squawk-")
	if err != nil {
		return fmt.Errorf("make a folder for the Up sections: %w", err)
	}

	found, err := c.squawkUpSections(ctx, k, p, dir, files)
	findings = append(findings, found...)

	rules := append(sqlkit.Named(k.Rules, "on"), "squawk-settings")

	return errors.Join(c.JudgeLines(files, squawkIgnore), report(p, findings, rules, err), os.RemoveAll(dir))
}

func (c *checker) squawkUpSections(ctx context.Context, k *sqlkit.Kit, p *sqlkit.Project, dir string, files []string) ([]sqlkit.Finding, error) {
	repo, err := os.OpenRoot(c.Dir)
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

		m := sqlkit.ReadMigration(string(data))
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
		name := "./" + globEscaper.Replace(file)
		if m.Transaction {
			inTransaction = append(inTransaction, name)
		} else {
			alone = append(alone, name)
		}
	}

	problems := []error{repo.Close(), sections.Close()}

	var findings []sqlkit.Finding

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
			if !sqlkit.ConcurrentTimeout(contents[f.File], f.Line, f.Rule) {
				findings = append(findings, f)
			}
		}
	}

	return findings, errors.Join(problems...)
}

// globEscaper escapes what the glob crate reads as a pattern, the way its
// Pattern::escape does (src/lib.rs at v0.3.3, the release squawk and lychee
// lock).
var globEscaper = strings.NewReplacer("?", "[?]", "*", "[*]", "[", "[[]", "]", "[]]")

// squawk runs squawk with the kit's decisions on the command line and an
// empty settings file, so no .squawk.toml in the folder or above it is read
// (crates/squawk/src/config.rs at v2.75.0).
func squawk(ctx context.Context, k *sqlkit.Kit, p *sqlkit.Project, dir, transaction string, files []string) ([]sqlkit.Finding, error) {
	args := append([]string{"--config", os.DevNull, "--reporter", "json", transaction}, k.SquawkArgs(p.Postgres)...)
	args = append(args, files...)

	// squawk exits 1 when it finds something, so its report is read either way.
	stdout, stderr, err := step.Execute(ctx, dir, "", nil, "squawk", args...)

	var report []squawkFinding
	if jsonErr := json.Unmarshal([]byte(stdout), &report); jsonErr != nil {
		return nil, errors.Join(err, errors.New(strings.TrimSpace(stdout+"\n"+stderr)))
	}

	findings := make([]sqlkit.Finding, 0, len(report))
	for _, f := range report {
		findings = append(findings, sqlkit.Finding{
			File: strings.TrimPrefix(f.File, "./"), Line: f.Line + 1, Rule: f.RuleName, Message: f.Message,
		})
	}

	return findings, nil
}
