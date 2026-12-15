package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
	sqlkit "github.com/WolfieLeader/agentic-kit/kits/sql"
)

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
	_, ok := sqlkit.DrizzleMigration(file)

	return ok && outsideTestdata(file)
}

// drizzle checks a Drizzle project: every folder drizzle-kit writes to is
// named in sql.drizzle, the goose files are exactly the ones the kit derives
// from drizzle-kit's migrations, and the schema's columns are timestamptz and
// bigint.
func (c *checker) drizzle(context.Context) error {
	k, p, err := c.sqlProject()
	if err != nil {
		return err
	}

	inputs := c.Matched(drizzleInput)

	var findings []sqlkit.Finding

	schemas := 0

	for _, file := range c.Matched(func(file string) bool { return sqlkit.Script(file) && outsideTestdata(file) }) {
		data, err := c.Read(file)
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
		want, err := c.derive(inputs, d)
		if err != nil {
			return err
		}

		have, err := c.gooseFolder(d.Goose)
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
func unnamedOuts(inputs []string, named []sqlkit.Drizzle) []string {
	var outs []string

	for _, file := range inputs {
		out, _ := sqlkit.DrizzleMigration(file)
		if !slices.ContainsFunc(named, func(d sqlkit.Drizzle) bool { return d.Out == out }) && !slices.Contains(outs, out) {
			outs = append(outs, out)
		}
	}

	return outs
}

// derive returns the goose files the kit derives from the drizzle-kit
// migrations of one entry, by name.
func (c *checker) derive(inputs []string, d sqlkit.Drizzle) (map[string]string, error) {
	var mine []string

	for _, file := range inputs {
		if out, _ := sqlkit.DrizzleMigration(file); out == d.Out {
			mine = append(mine, file)
		}
	}

	return sqlkit.DeriveFolder(mine, func(file string) (string, error) {
		data, err := c.Read(file)

		return string(data), err
	})
}

// gooseFolder returns the SQL files directly in a folder, by name.
func (c *checker) gooseFolder(folder string) (map[string]string, error) {
	files := map[string]string{}

	for _, file := range c.Files {
		if path.Dir(file) == folder && path.Ext(file) == ".sql" {
			data, err := c.Read(file)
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
func (c *checker) drizzleFix(context.Context) error {
	_, p, err := c.sqlProject()
	if err != nil {
		return err
	}

	if len(p.Drizzle) == 0 {
		return step.Inapplicable("agentic-kit.yaml names no sql.drizzle folder")
	}

	root, err := os.OpenRoot(c.Dir)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	inputs := c.Matched(drizzleInput)

	var problems []error

	for _, d := range p.Drizzle {
		want, err := c.derive(inputs, d)
		if err != nil {
			problems = append(problems, err)

			continue
		}

		have, err := c.gooseFolder(d.Goose)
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
			if _, ok := want[name]; !ok && strings.HasPrefix(content, sqlkit.GeneratedPrefix) {
				problems = append(problems, root.Remove(path.Join(d.Goose, name)))
			}
		}
	}

	return errors.Join(append(problems, root.Close())...)
}
