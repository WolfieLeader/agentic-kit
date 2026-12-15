# Open questions for the owner

Decisions the SQL kit needs before it is written. Each gives the options and the evidence from this atlas; none is decided here. The migration runner comes first because most of the others depend on it.

Legend: ⚠️ needs a decision.

| # | Decision | Blocks |
| --- | --- | --- |
| 1 | [Migration runner for Drizzle projects](#1-migration-runner-for-drizzle-projects) | how the kit reads files; `CONCURRENTLY`; down migrations |
| 2 | [Where lock and statement timeouts live](#2-where-lock-and-statement-timeouts-live) | squawk config |
| 3 | [Down migrations](#3-down-migrations) | file layout; a down test |
| 4 | [ORM column types against squawk's `prefer-*` rules](#4-orm-column-types-against-squawks-prefer--rules) | squawk config; Drizzle schema rules |
| 5 | [A second migration linter](#5-a-second-migration-linter) | the step list |
| 6 | [UTC and role posture tests](#6-utc-and-role-posture-tests) | test templates |
| 7 | [Checks that need a database](#7-checks-that-need-a-database) | `kit check` stays offline |
| 8 | [Query linting](#8-query-linting) | the step list |
| 9 | [MySQL and SQLite](#9-mysql-and-sqlite) | scope |
| 10 | [Concurrent migration runs](#10-concurrent-migration-runs) | runner config |

## 1. Migration runner for Drizzle projects

⚠️ The [ROADMAP](../../ROADMAP.md) picks Drizzle ORM 1.0 with drizzle-kit writing migrations, and leaves open which tool applies them. The Go kit already runs goose.

**The constraint.** Drizzle's migrator runs every pending migration in one transaction, and rc.6 removed `.concurrently()` because "migrations run inside a transaction, where `create index concurrently` can't be executed" ([picks atlas](../picks/data-and-infra.md#drizzle-kit-and-the-drizzle-migrator-100-rc6)). squawk's `require-concurrent-index-creation` is on by default, and the kit keeps it on. So with Drizzle's migrator, a project cannot satisfy squawk on an index for a table with data, short of excluding the rule as two surveyed repos do ([recurring-checks.md](recurring-checks.md#excluded-squawk-rules)).

| Option | For | Against |
| --- | --- | --- |
| **A. Drizzle's migrator** (`migrate()` from `drizzle-orm/postgres/migrator`, or `drizzle-kit migrate`) | One tool; reads drizzle-kit's folders as written; the kit's `migration history` step already keys on `<ts>_<name>/migration.sql` | All pending migrations in one transaction; no `CONCURRENTLY`; no lock against two runners ([issue #874](https://github.com/drizzle-team/drizzle-orm/issues/874), open); runs older missing folders out of order |
| **B. goose CLI on drizzle-kit's SQL** | Same runner as the Go kit; one transaction per file; `-- +goose NO TRANSACTION` allows `CONCURRENTLY`; optional advisory lock in the Go API | goose needs "exactly one `-- +goose Up` annotation" per file ([goose README L314](https://github.com/pressly/goose/blob/v3.30.2/README.md#L314)), which drizzle-kit does not write: someone or something must add it; the CLI has no lock flag; a second toolchain (Go binary) in a TypeScript project |
| **C. dbmate** | One transaction per file, `transaction:false` per file; `--migration-lock`; npm package wraps the binary | Needs `-- migrate:up` markers, also not written by drizzle-kit; "does not prevent migrations from being applied out of order" |
| **D. Atlas** | Plans from the Drizzle schema; `atlas.sum`; `txmode none` per file | The Drizzle integration (`external_schema`) is not in the Community Edition; `migrate lint` and PG101-PG103 are Pro; the standard binary is under the Atlas MSA ([picks atlas](../picks/data-and-infra.md#atlas-and-drizzle)) |
| **E. graphile-migrate** | Per-migration transaction; `--! no-transaction`; advisory lock; hash chain | Hand-written SQL in `current.sql`, not drizzle-kit output; 2.0 is a release candidate; one author wrote 94% of commits in 52 weeks |

**Evidence from surveyed repos.** Sim and CapSoftware/Cap use drizzle-kit and check the folder themselves; neither runs `CONCURRENTLY` through Drizzle ([repos.md](repos.md#typescript)). No surveyed repo runs goose or dbmate on drizzle-kit output.

## 2. Where lock and statement timeouts live

⚠️ squawk's `require-lock-timeout` and `require-statement-timeout` want a `SET` in each file. Four of five surveyed squawk configs turn one or both off ([repos.md](repos.md#squawk-configuration-across-the-five-configs)).

| Option | Evidence |
| --- | --- |
| **A. In each file** (keep both rules on, as the kit does today) | squawk's own guide: a 1 s `lock_timeout`, retried, and a 5 s `statement_timeout`; formbricks writes `lock_timeout = '1s'` in a migration; GoCardless, Xata, postgres.ai all say set it |
| **B. On the migration role or connection** (turn the rules off, test the setting instead) | PostgreSQL: setting them in `postgresql.conf` "is not recommended because it would affect all sessions", which leaves role or connection; DependencyTrack sets them "once at connection init"; strong_migrations and GitLab set them in the runner |
| **C. Both**: file for lock, runner for statement | formbricks: a global statement timeout "can abort valid migrations"; GitLab turns its 15 s timeout off for index builds |

Retry on lock timeout is a runner feature (GitLab `with_lock_retries`, strong_migrations `lock_timeout_retries`, pgroll); none of the runners in decision 1 documents one (not checked in their source).

## 3. Down migrations

⚠️

| Option | Evidence |
| --- | --- |
| **A. Required and tested** | GitLab requires reversible migrations and rolls each one back in CI; coder keeps 659 down files and tests them; discord/access runs `downgrade -1` |
| **B. Not written** | Atlas: "down migration files are actually a bad idea"; reverting "will result in data loss"; Drizzle has no down migrations |
| **C. Optional, not tested** | goose and dbmate allow a Down section; 24 of 28 surveyed repos test none |

Option A rules out the Drizzle migrator (decision 1, option A).

## 4. ORM column types against squawk's `prefer-*` rules

⚠️ Drizzle's `timestamp()` is `timestamp without time zone` unless `withTimezone: true` ([timestamp.ts L131-L136](https://github.com/drizzle-team/drizzle-orm/blob/v1.0.0-rc.6/drizzle-orm/src/pg-core/columns/timestamp.ts#L131-L136)), and `integer()` is `integer` ([integer.ts L29-L30](https://github.com/drizzle-team/drizzle-orm/blob/v1.0.0-rc.6/drizzle-orm/src/pg-core/columns/integer.ts#L29-L30)). squawk's `prefer-timestamp-tz` and `prefer-bigint-over-int` are on by default and fire on that output. formbricks excluded both for the same reason with Prisma.

| Option | Effect |
| --- | --- |
| **A. Keep the rules; require `withTimezone: true` and `bigint` in the schema** | Matches the PostgreSQL wiki ("Don't use timestamp (without time zone)") and Basecamp's int overflow ([incidents.md](incidents.md#basecamp-2018-11-09)); needs a lint rule on the Drizzle schema or the generated SQL catches it late |
| **B. Exclude per project** | What formbricks and discord/access did; loses the check |
| **C. Keep `prefer-timestamp-tz`, exclude `prefer-bigint-over-int`** | Splits by risk: wrong time zone is silent; `int` overflow is loud and far off for most tables |

## 5. A second migration linter

⚠️ squawk covers locks and rewrites. pgls v0.28.2 has rules squawk v2.75.0 does not: `banDeleteWithoutWhere`, `banUpdateWithoutWhere`, `banTruncate`, `requireSeparateConstraintValidation`, `avoidWideLockWindow`, `runningStatementWhileHoldingAccessExclusive`, `requireIdleInTransactionTimeout` ([tools.md](tools.md#postgres-language-server)). Linear's data loss was a `TRUNCATE ... CASCADE` (squawk's `ban-truncate-cascade` catches that one).

| Option | Evidence |
| --- | --- |
| **A. squawk only** (today) | 7 of 28 surveyed repos; none runs pgls or eugene |
| **B. squawk plus pgls file rules** | MIT, offline for file rules; 8 false-positive issues, 0 open; 37 of its 63 rules run only on the migrations folder; no surveyed use |
| **C. squawk plus eugene `lint`** | MIT, offline; 15 hints, overlaps squawk; no surveyed use in workflows (code search: 0) |

## 6. UTC and role posture tests

⚠️ No surveyed public repo tests these in CI ([recurring-checks.md](recurring-checks.md#7-timestamptz-and-utc)). Three postmortems name role privileges as the fix ([incidents.md](incidents.md)). Candidate test templates, each against a real database in the project's tests:

- The session `TimeZone` is `UTC` for the app role, and every `timestamp` column is `timestamptz`.
- The runtime role is not a superuser, has no `BYPASSRLS`, does not own the tables, and has no `TRUNCATE` or DDL rights.
- Every table in an exposed schema has RLS on (Supabase's rule; splinter 0013 and 0008 check it).
- A planted violation (a table without RLS, a `timestamp` column) makes each test fail, so the test is known to work.

pgTAP has functions for most of these (`is_superuser()`, `table_privs_are()`, `policies_are()`, `col_type_is()`); plain SQL in the project's test runner works too.

**Decide:** ship these as kit templates, as an atlas recommendation only, or not at all.

## 7. Checks that need a database

⚠️ `kit check` is offline and gives the same answer every run; `kit audit` runs what asks the network ([ROADMAP](../../ROADMAP.md)). Several SQL checks need a running PostgreSQL, which is neither.

| Check | Needs |
| --- | --- |
| `sqlc vet` `sqlc/db-prepare` and `EXPLAIN` rules | a database with the schema applied |
| pgls `typecheck` rules and its 23 database rules | a database |
| eugene `trace` (real locks per statement) | a throwaway server |
| Atlas `migrate lint` | a dev database |
| splinter lints | a database |
| pgTAP, query-plan tests (`enable_seqscan = off`) | a database |

| Option | Effect |
| --- | --- |
| **A. Project tests only** | The kit ships templates; the project's CI starts PostgreSQL |
| **B. A third command** (for example `kit db`) that starts a container | Same answer every run if the image is pinned by digest; slower; needs Docker |
| **C. Fold into `kit check` when a database URL is set** | Breaks "same answer every run" across machines |

## 8. Query linting

⚠️ sqlfluff 4.6.0 has 81 rules, mostly layout and naming; 6 catch a likely wrong result ([tools.md](tools.md#sqlfluff)). sqruff is the faster Rust port. 3 of 28 surveyed repos run sqlfluff; PrairieLearn excludes rules for known false positives. With Drizzle, most queries are TypeScript, not `.sql` files, so a SQL linter sees only migrations and hand-written SQL.

| Option | Evidence |
| --- | --- |
| **A. None** | Drizzle builds queries; sqlc (Go) already checks queries against the schema |
| **B. sqruff on `.sql` files, correctness rules only** (`AM04`, `AM07`-`AM09`, `RF01`, `ST11`) | Offline, Apache-2.0, SARIF output; 10 false-positive issues, 1 open |
| **C. sqlfluff with `core`** | Python toolchain; 93 false-positive issues, 2 open |

## 9. MySQL and SQLite

⚠️ The ROADMAP lists PostgreSQL first, then MySQL and SQLite.

- **MySQL.** No offline migration linter with squawk's depth was found. skeema lints `CREATE` files but runs them on a MySQL server; strong_migrations covers MySQL only for Rails; the MySQL 8.4 manual's online DDL table is the reference for which changes copy the table ([practitioners.md](practitioners.md#mysql)). GitHub's three migration incidents are all MySQL ([incidents.md](incidents.md)).
- **SQLite.** `ALTER TABLE` supports four changes; anything else is the 12-step rebuild ([practitioners.md](practitioners.md#sqlite)). Lock safety matters less (one writer); the risk is the rebuild losing data or constraints. sqlfluff and sqruff parse both dialects.

**Decide:** PostgreSQL only for the first SQL kit, or which MySQL and SQLite checks come with it.

## 10. Concurrent migration runs

⚠️ Two deploys that migrate at once can apply the same migration twice. Drizzle's migrator takes no lock; goose locks only through the Go API's session locker; dbmate has `--migration-lock`; graphile-migrate takes an advisory lock ([picks atlas](../picks/data-and-infra.md#2-migrations)). dbmate warns that PgBouncer in transaction mode will not hold the lock.

| Option | Effect |
| --- | --- |
| **A. Runner's lock** | Depends on decision 1 |
| **B. Deploy pipeline serializes migrations** | No database feature needed; the kit cannot check it |
| **C. Kit wrapper takes `pg_advisory_lock` around the runner** | Works with any runner; must use a session connection, not a transaction pooler |
