package main

import (
	"context"
	"path"
	"slices"
	"strings"

	sqlkit "github.com/WolfieLeader/agentic-kit/kits/sql"
)

// runnerRules are the SQL kit's checks of what applies migrations.
func runnerRules() []string {
	return []string{"drizzle-migrator", "drizzle-kit-apply", "migration-runner", "goose-provider"}
}

// migrationRunners checks that goose alone applies migrations: no
// drizzle-orm migrator, no drizzle-kit migrate or push, no other runner, and
// goose's Provider with a session lock in Go.
func (c *checker) migrationRunners(context.Context) error {
	files := c.matched(func(file string) bool {
		parts := strings.Split(path.Dir(file), "/")

		return sqlkit.RunnerFile(file) &&
			!slices.ContainsFunc(parts, func(p string) bool { return p == "testdata" || p == "vendor" || p == "node_modules" })
	})

	k, p, err := c.sqlProject()
	if err != nil {
		return err
	}

	var findings []sqlkit.Finding

	for _, file := range files {
		data, err := c.read(file)
		if err != nil {
			return err
		}

		findings = append(findings, k.CheckRunners(file, data)...)
	}

	return report(p, findings, runnerRules())
}
