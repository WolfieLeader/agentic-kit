package sql

import (
	"slices"
	"testing"
)

func TestCheckRunners(t *testing.T) {
	t.Parallel()

	k := load(t)

	tests := []struct {
		name, file, src string
		want            []string
	}{
		{"drizzle's migrator", "src/migrate.ts", `import { migrate } from "drizzle-orm/node-postgres/migrator";`, []string{"drizzle-migrator"}},
		{"the root migrator", "src/migrate.mjs", `const { migrate } = require("drizzle-orm/migrator");`, []string{"drizzle-migrator"}},
		{"a dynamic import", "src/migrate.ts", `await import("drizzle-orm/pglite/migrator");`, []string{"drizzle-migrator"}},
		{"the migrator named in a string", "src/doc.ts", `const note = "drizzle-orm/node-postgres/migrator";`, nil},
		{"drizzle-kit migrate in a script", "package.json", `{"scripts": {"db:migrate": "drizzle-kit migrate --config x.ts"}}`, []string{"drizzle-kit-apply"}},
		{"drizzle-kit push in CI", ".github/workflows/db.yml", "jobs:\n  db:\n    steps:\n      - run: pnpm drizzle-kit push\n", []string{"drizzle-kit-apply"}},
		{"drizzle-kit generate", "package.json", `{"scripts": {"db:generate": "drizzle-kit generate"}}`, nil},
		{"dbmate as a dependency", "package.json", `{"devDependencies": {"dbmate": "2.28.0"}}`, []string{"migration-runner"}},
		{"atlas in a Makefile", "Makefile", "migrate:\n\tatlas migrate apply --env prod\n", []string{"migration-runner"}},
		{"Atlas's settings", "atlas.hcl", "env \"prod\" {}\n", []string{"migration-runner"}},
		{"graphile-migrate's settings", ".gmrc", "{}\n", []string{"migration-runner"}},
		{"dbmate in go.mod", "go.mod", "module x\n\nrequire github.com/amacneil/dbmate/v2 v2.28.0\n", []string{"migration-runner"}},
		{"YAML that is not CI", "config/app.yaml", "note: drizzle-kit push\n", nil},
		{"goose's package runner", "cmd/migrate/main.go", "package main\n\nimport \"github.com/pressly/goose/v3\"\n\nfunc main() { _ = goose.Up(nil, \"migrations\") }\n", []string{"goose-provider"}},
		{"a Provider without a lock", "cmd/migrate/main.go", "package main\n\nimport g \"github.com/pressly/goose/v3\"\n\nfunc main() { _, _ = g.NewProvider(g.DialectPostgres, nil, nil) }\n", []string{"goose-provider"}},
		{"a Provider with a session lock", "cmd/migrate/main.go", "package main\n\nimport (\n\t\"github.com/pressly/goose/v3\"\n\t\"github.com/pressly/goose/v3/lock\"\n)\n\n" +
			"func main() {\n\tl, _ := lock.NewPostgresSessionLocker()\n\t_, _ = goose.NewProvider(goose.DialectPostgres, nil, nil, goose.WithSessionLocker(l))\n}\n", nil},
		{"goose in a test", "cmd/migrate/main_test.go", "package main\n\nimport \"github.com/pressly/goose/v3\"\n\nfunc f() { _ = goose.Up(nil, \"migrations\") }\n", nil},
		{"the goose CLI in a job", "deploy/migrate.sh", "#!/bin/sh\ngoose -env none -dir migrations up\n", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if !RunnerFile(tt.file) && tt.want != nil {
				t.Fatalf("RunnerFile(%q) is false", tt.file)
			}

			var got []string
			for _, f := range k.CheckRunners(tt.file, []byte(tt.src)) {
				got = append(got, f.Rule)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("found %v, want %v", got, tt.want)
			}
		})
	}
}
