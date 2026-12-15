# SQL kit

What it is: the rules `kit check` holds PostgreSQL migrations, Drizzle schemas and migration runners to, decided one by one with a fact for each.
Why: a migration runs once, on the production database, while the old code is still serving. A lock, a rewrite or a dropped column there is an outage, and no single tool catches all of it.
The one rule: drizzle-kit writes the migrations, goose applies them, squawk checks them, and a project never turns a check off in the file. It lifts one rule for the files a pattern names, in `agentic-kit.yaml`, with a reason.

## Decisions

| # | Decision | Why |
| --- | --- | --- |
| 1 | **One runner: goose.** drizzle-kit writes a TypeScript project's migrations and `kit fix` derives goose files from them; goose applies both Go and TypeScript projects' migrations. Drizzle's migrator, `drizzle-kit migrate`, `drizzle-kit push`, dbmate, Atlas and graphile-migrate are refused. | Drizzle's migrator runs every pending migration in one transaction, so it cannot run `CREATE INDEX CONCURRENTLY`, and goose runs a file outside a transaction when it says `-- +goose NO TRANSACTION` ([goose README at v3.30.2](https://github.com/pressly/goose/blob/v3.30.2/README.md#L314)). |
| 2 | **Timeouts live in each migration.** squawk's `require-lock-timeout` and `require-statement-timeout` stay on. | A migration that waits for a lock queues every query behind it; the file that takes the lock is where its limit is read and reviewed. |
| 3 | **No down migrations.** A `-- +goose Down` section fails `no-down`. | A Down section is code no test runs, and running one on a database with data loses what was written since the Up section ran. |
| 4 | **timestamptz and bigint**, in the SQL (squawk's `prefer-timestamp-tz`, `prefer-bigint-over-int`, `prefer-bigint-over-smallint`) and in the Drizzle schema (`drizzle-timestamptz`, `drizzle-bigint`). | A timestamp without a zone stores a wall-clock time from no known zone, and a 32-bit key runs out; the schema check reports it before drizzle-kit writes the SQL. |
| 5 | **squawk is the only migration linter.** Every one of its 78 rules is decided in [squawk.yaml](squawk.yaml). | One owner per finding. |
| 6 | **Database tests are templates** (UTC, role posture, query plans), each of which plants its violations first and fails unless it catches them. | 0 of 28 surveyed repos assert their runtime role or session time zone ([atlas](../../atlases/sql/README.md)). |
| 7 | **`kit check` stays offline.** The templates run in the project's own database tests. | A check that needs a database gives a different answer on each machine. |
| 8 | **No query linter.** sqlc checks Go queries (`sqlc vet`), and Drizzle builds TypeScript queries from the schema. | Both read the schema the migrations make, which a text linter does not. |
| 9 | **PostgreSQL only.** | Every rule above is PostgreSQL's. |
| 10 | **One migrator at a time.** Go services apply migrations with goose's Provider and a session lock (`goose-provider`). Another runtime runs `goose -env none -dir migrations up` once per deploy, in a single migrate job, never at the start of each replica. | goose's package functions and its command line take no lock; `goose.WithSessionLocker` ([provider_options.go:74](https://github.com/pressly/goose/blob/v3.30.2/provider_options.go#L74)) with `lock.NewPostgresSessionLocker` ([lock/postgres.go:71](https://github.com/pressly/goose/blob/v3.30.2/lock/postgres.go#L71)) does. |
| 11 | **PostgreSQL 18 is the floor, 19 is behind a declaration.** `sql.postgres` is the oldest major the project runs on, 18 unless it says 19, and squawk lints for it. | Only one managed service ran 19 in production on 2026-12-15, and 19's `REPACK` is a syntax error on 18 ([postgres-18-19.md](../../atlases/sql/postgres-18-19.md#recommendation)). |
| 12 | **Files sqlc reads keep to PostgreSQL 17 syntax.** sqlc's own syntax error enforces it; the table below gives the 17 form. | sqlc v1.31.1 parses with PostgreSQL 17's parser and refuses `VIRTUAL`, `WITHOUT OVERLAPS`, `NOT NULL ... NOT VALID`, `ON CONFLICT DO SELECT` and `RETURNING old/new`. |

## What runs

| Step | Reads | Fails on |
| --- | --- | --- |
| `squawk` | the Up section of every goose migration (`.sql` under a `migrations` or `drizzle` folder), inside a transaction unless the file says `NO TRANSACTION` | a squawk rule that is on; a `.squawk.toml` or `squawk.toml` (`squawk-settings`) |
| `goose` | the same files | what `goose -env none validate` refuses, and the kit's own checks below |
| `drizzle` | drizzle-kit's `<time>_<name>/migration.sql` files, the goose folders named in `sql.drizzle`, and every script that imports `drizzle-orm/pg-core` | the Drizzle checks below |
| `migration runner` | scripts, `package.json`, `go.mod`, Go files, shell, Make, just, Procfile, Dockerfile, CI, Compose and Taskfile files | a runner other than goose, or goose without a lock |

squawk v2.75.0 runs with `--config` set to an empty file and the kit's decisions on the command line: 65 rules on (47 of the 51 on by default, and 18 of the 27 opt-in), 13 off. Every `squawk-ignore` comment fails the `squawk` step.

The kit's own checks ([checks.yaml](checks.yaml)):

| Check | Fails on |
| --- | --- |
| `no-down` | a `-- +goose Down` section, or golang-migrate's `.up.sql` and `.down.sql` |
| `transaction` | a statement PostgreSQL refuses in a transaction block (`CONCURRENTLY`, `VACUUM`, `ALTER SYSTEM`, ...) in a file goose runs in one |
| `no-transaction` | a `NO TRANSACTION` file with anything but `SET` and one such statement: a second one that fails leaves the first applied and the version unrecorded |
| `migration-version` | two files of a folder with the same goose version |
| `table-rewrite` | `VACUUM FULL` or `CLUSTER` on a project that declares 18 (squawk's `prefer-repack` reports them from 19) |
| `postgres-19` | `REPACK` on a project that declares 18 |
| `set-expression` | `ALTER COLUMN ... SET EXPRESSION` |
| `drizzle-folder` | a drizzle-kit folder no `sql.drizzle` entry names |
| `drizzle-derived` | a goose file that differs from what `kit fix` derives, is missing, or is left over |
| `drizzle-timestamptz` | `timestamp()` without `withTimezone: true` |
| `drizzle-bigint` | `integer()`, `smallint()`, `serial()`, `smallserial()` |
| `drizzle-migrator` | an import of `drizzle-orm/.../migrator` |
| `drizzle-kit-apply` | `drizzle-kit migrate` or `drizzle-kit push` in a script, CI or a Makefile |
| `migration-runner` | dbmate, graphile-migrate or Atlas: a dependency, a command or its settings file |
| `goose-provider` | goose's package-level `Up`, `Down`, `Run`, ... or a `NewProvider` without `goose.WithSessionLocker(...)` among its arguments, outside tests |

## The calls a project may notice

- **A concurrent build has no timeout.** On a `CONCURRENTLY` statement in a `NO TRANSACTION` file, the kit lifts the two timeout findings, and the file sets both to 0: the build blocks no reads or writes, and a timeout that stops it part way leaves an `INVALID` index behind.
- **`prefer-robust-stmts` is off.** Its fix, `IF NOT EXISTS`, keeps the `INVALID` index a failed concurrent build left, so a retry reports success with no usable index.
- **`prefer-text-field` is off.** Its fix drops the length limit, and 3 of 5 surveyed configs turn it off.
- **`require-enum-value-ordering` is off.** drizzle-kit appends enum values without `AFTER`.
- **`ban-alter-generated-expression` is off.** It also reports every generated column added to a table, which breaks no insert that names its columns; `set-expression` keeps its other half.
- **`adding-not-nullable-field` and `constraint-missing-not-valid` stay on for 18 and 19.** Their fixes (a `CHECK` constraint; `NOT VALID` then `VALIDATE CONSTRAINT`) are right on both; `NOT NULL ... NOT VALID` is a syntax error only on 17, which the kit refuses as `sql.postgres`.

## PostgreSQL 18 and 19

| Write | Not | Where |
| --- | --- | --- |
| `id uuid PRIMARY KEY DEFAULT uuidv7()` on a new table | `gen_random_uuid()` for a key the index sorts by | 18 |
| `ADD CONSTRAINT c NOT NULL col NOT VALID`, then `VALIDATE CONSTRAINT c` in the next migration | `SET NOT NULL` on a large table | 18, not where sqlc reads |
| `GENERATED ALWAYS AS (expr) VIRTUAL`, the keyword written out | a bare `GENERATED ALWAYS AS (expr)`, which is virtual on 18 and stored on 17 | 18, not where sqlc reads |
| `REPACK (CONCURRENTLY) t` alone in a `NO TRANSACTION` file | `VACUUM FULL`, `CLUSTER` | 19 declared |
| `INSERT ... ON CONFLICT DO SELECT ... RETURNING` | `ON CONFLICT DO UPDATE SET x = x` | 19 declared, TypeScript |

In files sqlc reads, the PostgreSQL 17 form: `CHECK (col IS NOT NULL) NOT VALID`, then `VALIDATE CONSTRAINT` and `SET NOT NULL` ([fixtures](testdata/fixtures/clean)); `STORED`; `EXCLUDE USING gist` for `WITHOUT OVERLAPS`; a CTE that selects the row before an `UPDATE` for `RETURNING old/new`.

Drizzle 1.0.0-rc.6 has no helper for three of them. The raw `sql` forms the kit allows:

| Feature | Write |
| --- | --- |
| `uuidv7()` | `uuid("id").primaryKey().default(sql\`uuidv7()\`)` |
| A virtual column | `.generatedAlwaysAs(sql\`price * 100\`)` in the schema, then change `STORED` to `VIRTUAL` in the `migration.sql` drizzle-kit writes, and run `kit fix` |
| `RETURNING old/new` | ``db.execute(sql`UPDATE orders SET status = ${status} WHERE id = ${id} RETURNING old.status, new.status`)`` |

## Drizzle projects

```yaml
sql:
  postgres: 18
  drizzle:
    - out: db/drizzle        # drizzle-kit's out folder
      goose: db/migrations   # where kit fix writes the goose files
```

1. Change the schema, then `drizzle-kit generate`. For a concurrent index or another statement that cannot run in a transaction, write it into the `migration.sql` drizzle-kit wrote (`drizzle-kit generate --custom` for an empty one).
2. `kit fix` writes one goose file per part: the statements that run in a transaction together, each other statement in a `NO TRANSACTION` file of its own. A file is named `<drizzle time><two-digit part>_<name>.sql`, starts with `-- Code generated by kit fix`, and sets the timeouts.
3. `kit check` fails until the goose folder matches what `kit fix` derives.

The goose folder sits under a folder named `migrations`, where `kit check` finds goose migrations.

## Exceptions

```yaml
sql:
  exceptions:
    - rule: ban-drop-table
      path: ^db/migrations/20261201120000.._drop_archive\.sql$
      why: The archive table has been unread since the 2026-11 release.
```

`rule` is a squawk rule or a check above that is on. A rule that is off, a path that matches every file, a missing reason, and an exception that lifts nothing all fail the step.

## Templates

[templates/](templates) holds three SQL files to copy into the project's database tests and run with `psql -v ON_ERROR_STOP=1 -f` after the migrations. Each plants its violations in a block that rolls back and fails unless it catches them, then checks the database. A failure raises SQLSTATE `KIT01`.

| Template | Run as | Fails when |
| --- | --- | --- |
| [utc.sql](templates/utc.sql) | the application's role | the session time zone is not UTC, or a column is `timestamp without time zone` |
| [roles.sql](templates/roles.sql) | an administrator, with `PGOPTIONS='-c kit.runtime_role=<role>'` | the role is `SUPERUSER`, `BYPASSRLS`, `CREATEROLE`, `CREATEDB` or `REPLICATION`; reads or writes every table or the server's files; owns a table or is a member of its owner; has `TRUNCATE` or `CREATE` on a schema; has an MD5 password; or lacks its own `TimeZone`, `statement_timeout` or `idle_in_transaction_session_timeout` |
| [query-plans.sql](templates/query-plans.sql) | any role that reads the tables | a listed query's generic plan, with sequential scans off, does not use the index named for it |

`KIT_POSTGRES=1 go test -run TestTemplates ./kits/sql/` runs each on PostgreSQL 18.7 and 19.0 in docker, from images pinned by digest, passing on a project that keeps the rule and failing once it breaks it. CI runs it in the `SQL templates` job.

## Known limits

- goose's command line runs a `NO TRANSACTION` file's statements on a connection pool (`migration_sql.go` at v3.30.2), so a session `SET` may in theory reach a different connection than the statement after it. The Provider runs them on one connection.
- squawk v2.75.0 knows PostgreSQL 19 (`prefer-repack`) and parses its syntax. What it misses: no rule checks that a statement exists in the declared release, which `postgres-19` covers for `REPACK` only, and `adding-not-nullable-field` names the `CHECK` path, not 18's `NOT NULL ... NOT VALID`.

## Picks

| Job | Pick | Refused |
| --- | --- | --- |
| Apply migrations | goose v3.30.2 | Drizzle's migrator, `drizzle-kit migrate` and `push`, dbmate, Atlas, graphile-migrate |
| Write TypeScript migrations | drizzle-kit 1.0.0-rc.6 | hand-written goose files next to Drizzle's |
| Lint migrations | squawk v2.75.0 | a second migration linter |
| Check Go queries | sqlc v1.31.1 | a SQL text linter |

The facts behind each are in [atlases/sql/](../../atlases/sql/README.md).

## Upgrades

`sh kits/sql/rules.sh` writes the rules squawk has at the pinned release into [testdata/rules/squawk.txt](testdata/rules/squawk.txt). The tests fail when one has no decision, a decision names one that is gone, or a default differs from squawk's. [testdata/fixtures](testdata/fixtures) holds a migration that breaks each rule that is on, and correct ones that must pass; the tests run the pinned squawk on them.
