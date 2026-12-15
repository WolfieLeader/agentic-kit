package sql

import (
	"slices"
	"strconv"
	"testing"
)

func TestCheckSchema(t *testing.T) {
	t.Parallel()

	k := load(t)

	tests := []struct {
		name, src string
		want      []string
	}{
		{"timestamptz and bigint", `import { bigint, pgTable, timestamp } from "drizzle-orm/pg-core";
export const t = pgTable("t", {
  id: bigint({ mode: "number" }).primaryKey().generatedAlwaysAsIdentity(),
  at: timestamp({ withTimezone: true, mode: "date" }).notNull(),
  on: timestamp("on", { mode: "string", withTimezone: true }),
});
`, nil},
		{"a timestamp without a time zone", `import { pgTable, timestamp } from "drizzle-orm/pg-core";
export const t = pgTable("t", {
  at: timestamp(),
  on: timestamp("on", { withTimezone: false }),
});
`, []string{"drizzle-timestamptz:3", "drizzle-timestamptz:4"}},
		{"narrow integers", `import { integer, pgTable, serial, smallint, smallserial } from "drizzle-orm/pg-core";
export const t = pgTable("t", { a: integer(), b: smallint(), c: serial(), d: smallserial() });
`, []string{"drizzle-bigint:2", "drizzle-bigint:2", "drizzle-bigint:2", "drizzle-bigint:2"}},
		{"an alias", `import { integer as int4, pgTable } from "drizzle-orm/pg-core";
export const t = pgTable("t", { a: int4() });
`, []string{"drizzle-bigint:2"}},
		{"a namespace import", `import * as pg from "drizzle-orm/pg-core";
export const t = pg.pgTable("t", { a: pg.integer(), at: pg.timestamp() });
`, []string{"drizzle-bigint:2", "drizzle-timestamptz:2"}},
		{"names in comments and strings", `import { pgTable, text } from "drizzle-orm/pg-core";
// integer() was here
export const t = pgTable("t", { a: text("integer()") });
`, nil},
		{"another module's integer", `import { integer } from "./mine";
export const a = integer();
`, nil},
		{"a method of the same name", `import { integer, pgTable } from "drizzle-orm/pg-core";
export const n = Number.integer(1);
`, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, f := range k.CheckSchema("db/schema.ts", tt.src) {
				got = append(got, f.Rule+":"+strconv.Itoa(f.Line))
			}

			slices.Sort(got)

			if !slices.Equal(got, tt.want) {
				t.Errorf("found %v, want %v", got, tt.want)
			}
		})
	}
}

func TestScript(t *testing.T) {
	t.Parallel()

	for file, want := range map[string]bool{"a.ts": true, "a.mjs": true, "a.tsx": true, "a.d.ts": false, "a.json": false, "a.go": false} {
		if Script(file) != want {
			t.Errorf("Script(%q) = %v, want %v", file, !want, want)
		}
	}
}
