package main

import (
	"context"
	"path"
	"regexp"
	"slices"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
	sqlkit "github.com/WolfieLeader/agentic-kit/kits/sql"
)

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
func (c *checker) gooseMigrations(ctx context.Context) error {
	files := c.Matched(gooseMigration)
	if len(files) == 0 {
		return step.Inapplicable("the repository has no SQL migration")
	}

	k, p, err := c.sqlProject()
	if err != nil {
		return err
	}

	var (
		findings []sqlkit.Finding
		problems []error
		folders  = map[string][]string{}
	)

	for _, file := range files {
		data, err := c.Read(file)
		if err != nil {
			return err
		}

		folders[path.Dir(file)] = append(folders[path.Dir(file)], file)
		findings = append(findings, k.CheckMigration(file, string(data))...)
		findings = append(findings, k.CheckStatements(file, string(data), p.Postgres)...)

		if sqlkit.UpDownName(file) {
			findings = append(findings, k.Report(file, 0, "no-down", "a .up.sql and .down.sql pair is golang-migrate's layout"))
		}

		// goose reads .env unless told not to (cmd/goose/main.go at v3.30.2).
		if _, stderr, err := step.Execute(ctx, c.Dir, "", nil, "goose", "-env", "none", "-dir", "./"+file, "validate"); err != nil {
			problems = append(problems, step.Failure("", logTime.ReplaceAllString(stderr, ""), err))
		}
	}

	for _, folder := range slices.Sorted(mapKeys(folders)) {
		findings = append(findings, k.CheckVersions(folders[folder])...)
	}

	return report(p, findings, gooseRules(), problems...)
}
