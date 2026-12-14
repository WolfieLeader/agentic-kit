package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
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

// migrations runs squawk on each migration as goose runs it: the Up section
// alone, inside a transaction unless the file says NO TRANSACTION. A Down
// section undoes its Up section, so a drop there is expected. A migration
// with no goose annotation is read whole, inside a transaction.
func (c *checker) migrations(ctx context.Context) error {
	files := c.matched(sqlMigration)
	if len(files) == 0 {
		return inapplicable("the repository has no SQL migration")
	}

	// squawk reads copies of the Up sections, at the same paths, so its
	// excluded_paths and its report name the files as they are.
	dir, err := os.MkdirTemp("", "kit-squawk-")
	if err != nil {
		return fmt.Errorf("make a folder for the Up sections: %w", err)
	}

	err = c.squawkUpSections(ctx, dir, files)

	return errors.Join(c.judgeLines(files, squawkIgnore), err, os.RemoveAll(dir))
}

func (c *checker) squawkUpSections(ctx context.Context, dir string, files []string) error {
	repo, err := os.OpenRoot(c.repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	sections, err := os.OpenRoot(dir)
	if err != nil {
		return errors.Join(fmt.Errorf("open the folder for the Up sections: %w", err), repo.Close())
	}

	var inTransaction, alone []string

	for _, file := range files {
		data, readErr := repo.ReadFile(file)
		if readErr != nil {
			return errors.Join(fmt.Errorf("read %s: %w", file, readErr), repo.Close(), sections.Close())
		}

		up, transaction := gooseUp(string(data))

		writeErr := sections.MkdirAll(filepath.Dir(file), 0o750)
		if writeErr == nil {
			writeErr = sections.WriteFile(file, []byte(up), 0o600)
		}

		if writeErr != nil {
			return errors.Join(fmt.Errorf("copy the Up section of %s: %w", file, writeErr), repo.Close(), sections.Close())
		}

		// A name is passed with ./ before it: a file called --version is a
		// file. squawk reads each name as a glob (glob::glob in
		// crates/squawk/src/file_finding.rs), so its metacharacters are
		// escaped: app/[id].sql is that file, not app/i.sql.
		name := "./" + globEscaper.Replace(file)
		if transaction {
			inTransaction = append(inTransaction, name)
		} else {
			alone = append(alone, name)
		}
	}

	problems := []error{repo.Close(), sections.Close()}
	if len(inTransaction) > 0 {
		problems = append(problems, c.squawk(ctx, dir, "--assume-in-transaction", inTransaction))
	}

	if len(alone) > 0 {
		problems = append(problems, c.squawk(ctx, dir, "--no-assume-in-transaction", alone))
	}

	return errors.Join(problems...)
}

// gooseUp returns what goose runs of a migration going up, and whether it
// runs it in a transaction. goose reads an annotation from any comment line
// that holds +goose, in any case.
func gooseUp(content string) (string, bool) {
	lines := strings.SplitAfter(content, "\n")
	up, transaction := content, true
	cut := false

	for i, line := range lines {
		if !strings.HasPrefix(strings.TrimSpace(line), "--") || !strings.Contains(line, "+goose") {
			continue
		}

		annotation := strings.TrimSpace(strings.Replace(strings.ReplaceAll(line, "--", ""), "+goose", "", 1))

		switch {
		case strings.EqualFold(annotation, "NO TRANSACTION"):
			transaction = false
		case strings.EqualFold(annotation, "Down") && !cut:
			up, cut = strings.Join(lines[:i], ""), true
		}
	}

	return up, transaction
}

// squawkIncluded are squawk's rules that are off by default and that the kit
// turns on: each changes what existing clients see or may do, so a migration
// that does it says why in a squawk-ignore comment. A project's .squawk.toml
// can still exclude one. The other rules off by default stay off:
// require-timeout-settings is an alias of two rules on by default, and
// require-table-schema, ban-add-column, ban-add-enum-value,
// ban-new-write-restriction, ban-set-default, ban-replace-view-function and
// ban-create-policy refuse what a migration normally does.
var squawkIncluded = []string{
	"ban-drop-index", "ban-drop-trigger", "ban-disable-trigger", "ban-drop-policy", "ban-alter-policy-condition",
	"ban-alter-policy-roles", "ban-alter-row-level-security", "ban-revoke", "ban-alter-role-options",
	"ban-alter-database-options", "ban-alter-system-options", "ban-alter-function-options", "ban-alter-view-options",
	"ban-replica-identity", "ban-alter-sequence-values", "ban-alter-extension", "ban-alter-generated-expression",
	"ban-add-composite-attribute", "ban-detach-inheritance",
}

// newestPostgres is the newest PostgreSQL release (19.0, 2026-11-19,
// postgresql.org/support/versioning). squawk v2.75.0 lints for 15.0 unless
// told otherwise (crates/squawk_linter/src/version.rs), which leaves out the
// rules of newer releases, such as prefer-repack from 19.
const newestPostgres = "19.0"

// globEscaper escapes what the glob crate reads as a pattern, the way its
// Pattern::escape does (src/lib.rs at v0.3.3, the release squawk and lychee
// lock).
var globEscaper = strings.NewReplacer("?", "[?]", "*", "[*]", "[", "[[]", "]", "[]]")

// setsPostgres is a pg_version line in .squawk.toml: the release of the
// project's server, which the kit leaves to squawk.
var setsPostgres = regexp.MustCompile(`(?m)^\s*pg_version\s*=`)

func (c *checker) squawk(ctx context.Context, dir, transaction string, files []string) error {
	config, newest := c.squawkConfig(), true

	if config != os.DevNull {
		root, err := os.OpenRoot(c.repo)
		if err != nil {
			return fmt.Errorf("open the repository: %w", err)
		}

		data, err := root.ReadFile(config)
		if err = errors.Join(err, root.Close()); err != nil {
			return fmt.Errorf("read %s: %w", config, err)
		}

		config, newest = filepath.Join(c.repo, config), !setsPostgres.Match(data)
	}

	args := []string{"--config", config, "--reporter", "json", "--include", strings.Join(squawkIncluded, ","), transaction}
	if newest {
		args = append(args, "--pg-version", newestPostgres)
	}

	args = append(args, files...)

	// squawk exits 1 when it finds something, so its report is read either way.
	stdout, stderr, err := execute(ctx, dir, "", nil, "squawk", args...)

	var findings []squawkFinding
	if jsonErr := json.Unmarshal([]byte(stdout), &findings); jsonErr != nil {
		return errors.Join(err, errors.New(strings.TrimSpace(stdout+"\n"+stderr)))
	}

	var lines []string
	for _, f := range findings {
		lines = append(lines, fmt.Sprintf("%s:%d:%d: %s: %s", f.File, f.Line+1, f.Column+1, f.RuleName, f.Message))
	}

	if len(lines) > 0 {
		return errors.New(strings.Join(lines, "\n"))
	}

	return err
}
