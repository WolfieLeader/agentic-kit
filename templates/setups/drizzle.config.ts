// Copy-and-adapt Drizzle Kit 1.0 configuration for PostgreSQL 18 / 19.
//
// Migration discipline:
// - Lint every generated migration with `squawk` before committing.
// - Never edit a migration that has already been applied (enforce via `kits/sql/scripts/check-migrations.sh`).
// - Drizzle 1.0 applies pending migrations inside one transaction; for `CREATE INDEX CONCURRENTLY`
//   or other non-transactional DDL, run a `goose` `-- +goose NO TRANSACTION` migration instead.
//
// In your repo, wrap with `defineConfig` from "drizzle-kit":
//   import { defineConfig } from "drizzle-kit";

export const drizzleConfig = {
  dialect: "postgresql",
  schema: "./src/db/schema.ts",
  out: "./drizzle",
  strict: true,
  verbose: true,
  dbCredentials: {
    url: process.env["DATABASE_URL"] ?? "",
  },
} as const;

export default drizzleConfig;
