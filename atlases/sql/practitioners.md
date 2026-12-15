# Practitioners

Guidance on safe migrations and queries from the PostgreSQL project, engineering teams that run large databases, and tool makers. Read on 2026-12-15; quotes are verbatim. Authors are named by organization only.

## Summary

| Source | Date | Main point |
| --- | --- | --- |
| [PostgreSQL docs](#postgresql-project) | v19 manual | Lock levels per command; `NOT VALID` then `VALIDATE`; timeouts per session, not per server |
| [PostgreSQL wiki, Don't Do This](#postgresql-project) | last edited 2026-11-11 | `timestamptz` over `timestamp`; identity over `serial`; no `varchar(n)` by default |
| [GitLab](#gitlab) | living docs | No downtime ever; reversible migrations tested in CI; lock retries; 100-query limit; short transactions |
| [Sentry](#sentry) | living docs | Post-deploy migrations for indexes; 5 s statement timeout; multi-step column removal |
| [GoCardless](#gocardless) | edited Jun 2024 | Lock queues turn a fast DDL into downtime; set `lock_timeout` |
| [PayPal (Braintree)](#paypal-braintree) | undated | Backward-compatible changes; take locks explicitly with a timeout and retry |
| [Xata](#xata) | undated | `lock_timeout` under 2 s, and retry it yourself |
| [postgres.ai](#postgresai) | 2021-09-23 | Low timeouts plus retries, or DDL can take the system down |
| [Atlas](#atlas) | 2024-04-01; living docs | Linear history with a checksum file; against down migrations |
| [squawk docs](#squawk) | v2.75.0 | A lint pass is not proof of safety; 1 s lock timeout with retry |
| [strong_migrations](#strong_migrations) | v3.0.0 | Dangerous operations are blocked by default, with the safe recipe |
| [Supabase](#supabase) | living docs | RLS on every exposed table; `service_role` bypasses RLS |
| [Rails guides](#rails) | v8.1 | N+1 defined; `strict_loading` |
| [Prisma Data Guide](#prisma) | living docs | Expand and contract |
| [PlanetScale](#planetscale) | living docs | Direct DDL refused on protected branches; schema reverts |
| [MySQL 8.4 manual](#mysql) | 8.4 | Online DDL: `ALGORITHM=INSTANT`/`INPLACE`, `LOCK=NONE` |
| [SQLite docs](#sqlite) | current | `ALTER TABLE` supports four changes; the rest is a 12-step rebuild |

## PostgreSQL project

- **Locks.** "So long as no deadlock situation is detected, a transaction seeking either a table-level or row-level lock will wait indefinitely for conflicting locks to be released. This means it is a bad idea for applications to hold transactions open for long periods of time." `SHARE` is "Acquired by `CREATE INDEX` (without `CONCURRENTLY`)." ([explicit locking](https://www.postgresql.org/docs/19/explicit-locking.html))
- **Constraints.** `NOT VALID` "is currently only allowed for foreign-key, `CHECK`, and not-null constraints". "With `NOT VALID`, the `ADD CONSTRAINT` command does not scan the table and can be committed immediately." Validation "acquires only a `SHARE UPDATE EXCLUSIVE` lock". ([ALTER TABLE](https://www.postgresql.org/docs/19/sql-altertable.html))
- **Defaults.** A non-volatile `DEFAULT` makes "the `ALTER TABLE` very fast even on large tables"; a volatile default, stored generated column or identity column "will cause the entire table and its indexes to be rewritten". (same page)
- **Timeouts.** "Setting `statement_timeout` in `postgresql.conf` is not recommended because it would affect all sessions." `lock_timeout`: "Unlike `statement_timeout`, this timeout can only occur while waiting for locks." ([client connection defaults](https://www.postgresql.org/docs/19/runtime-config-client.html))
- **Row security.** "If no policy exists for the table, a default-deny policy is used." "Superusers and roles with the `BYPASSRLS` attribute always bypass the row security system." ([row security policies](https://www.postgresql.org/docs/19/ddl-rowsecurity.html))
- **Don't Do This** (community wiki, last edited 11 November 2026): "Don't use timestamp (without time zone)", "Don't use serial", "Don't use varchar(n) by default", "Don't use char(n)", "Don't use NOT IN", "Don't use BETWEEN (especially with timestamps)" ([wiki](https://wiki.postgresql.org/wiki/Don%27t_Do_This)).

## GitLab

From [Migration style guide](https://docs.gitlab.com/development/migration_style_guide/), [Avoiding downtime in migrations](https://docs.gitlab.com/development/database/avoiding_downtime_in_migrations/), [Query count limits](https://docs.gitlab.com/development/database/query_count_limits/) and [Transaction guidelines](https://docs.gitlab.com/development/database/transaction_guidelines/).

- "Migrations are not allowed to require GitLab installations to be taken offline ever."
- "Your migration must be reversible." The `db:check-migrations` job "migrates and rolls back every new migration in `db/migrate` and `db/post_migrate`, and checks that the schema returns to its previous state."
- "By default, migrations are a single transaction." The production `statement_timeout` is `15s`; index helpers turn it off for the build.
- `with_lock_retries`: "Multiple shorter attempts to acquire the necessary lock allow the database to process other statements."
- Post-deployment migrations: "`<= 10 minutes`".
- The migration version "must be unique across the repository, and hand-typed versions often collide with existing migrations."
- Removing a column takes "three steps in three releases": ignore the column, drop it, remove the ignore rule, "because dropping a column is a destructive operation that can't be rolled back easily".
- "Each controller, API endpoint and Sidekiq worker is allowed to execute up to 100 SQL queries." "Do not use `without_counting` to hide N+1 queries."
- "the transaction block should finish as fast as possible"; no external network requests, Sidekiq jobs or emails inside it.

## Sentry

[Database migrations](https://develop.sentry.dev/backend/application-domains/database-migrations/): "When adding indexes to large tables you should use a `is_post_deployment` migration as creating the index could take longer than the migration statement timeout of 5s." Columns are deleted in steps: make the column nullable, remove its uses, mark it removed with `SafeRemoveField(..., deletion_action=DeletionAction.MOVE_TO_PENDING)` and deploy, then drop it with `DeletionAction.DELETE` in a later deploy. Sentry's schema editor raises on unsafe operations ([repos.md](repos.md#python)).

## GoCardless

[Zero-downtime Postgres migrations - the hard parts](https://gocardless.com/blog/zero-downtime-postgres-migrations-the-hard-parts) (page "Last edited Jun 2024"; the events are from the PostgreSQL 9.4 era):

- A planned migration took "around 15 seconds of unexpected API downtime": adding a foreign key waited behind a long query, and every query queued behind it.
- "Set `lock_timeout` in your migration scripts to a pause your app can tolerate. It's better to abort a deploy than take your application down."
- Set `log_lock_waits` to find these issues before they turn into downtime.
- `NOT VALID` still briefly holds an `AccessExclusive` lock on both tables of a foreign key (footnote 4).

## PayPal (Braintree)

[PostgreSQL at Scale: Database Schema Changes Without Downtime](https://medium.com/paypal-tech/postgresql-at-scale-database-schema-changes-without-downtime-20d3749ed680) (PayPal Technology Blog; no date on the fetched page):

- "New code and schemas be backward-compatible with live code and schemas."
- An `ACCESS EXCLUSIVE` request "causes all subsequent queries on this table to queue until the lock is released".
- "we acquire the lock explicitly ourselves ... when we fail to acquire a lock within several seconds, we pause before trying again".
- Avoid table renames: "it's very unlikely that your application code could safely handle a table being renamed underneath it."
- One claim does not match the PostgreSQL docs: plain `CREATE INDEX` takes `SHARE`, not `ACCESS EXCLUSIVE` ([recurring-checks.md](recurring-checks.md#1-lock-safe-ddl)).

## Xata

[Schema changes and the Postgres lock queue](https://xata.io/blog/migrations-and-exclusive-locks): "values of less than 2 seconds are common" for `lock_timeout`; "Postgres does not provide any mechanism by which such statements can be automatically retried." pgroll, Xata's tool, retries with backoff.

## postgres.ai

[Zero-downtime Postgres schema migrations need this: lock_timeout and retries](https://postgres.ai/blog/20210923-zero-downtime-postgres-schema-migrations-lock-timeout-and-retries) (2021-09-23): "if you just fire your DDL to a busy server, not protecting it with strict timeout settings, then one day you may find that your attempt to apply some DDL put the system down."

## Atlas

- [Migration directory integrity](https://atlasgo.io/concepts/migration-directory-integrity): "Applying changes to a database schema in the wrong order can be dangerous. For this reason, Atlas is built on a workflow that enforces a *linear history*." `atlas.sum` makes two branches that add migrations conflict in git.
- [The Myth of Down Migrations](https://atlasgo.io/blog/2024/04/01/migrate-down) (2024-04-01): "down migration files are actually a bad idea and should be actively avoided." Teams "usually do not revert the database changes, because doing so will result in data loss for their users."

## squawk

[Applying migrations safely](https://github.com/sbdchd/squawk/blob/v2.75.0/docs/docs/safe_migrations.md#L6-L14): a migration that passes lint is not automatically safe; set a short `lock_timeout` (1 s) with retries and a `statement_timeout` (5 s).

## strong_migrations

[README](https://github.com/ankane/strong_migrations/blob/v3.0.0/README.md): it "Detects potentially dangerous operations", "Prevents them from running by default" and "Provides instructions on safer ways to do what you want". Migrations get a long statement timeout of their own ([L28](https://github.com/ankane/strong_migrations/blob/v3.0.0/README.md#L28)).

## Supabase

[Row Level Security](https://supabase.com/docs/guides/database/postgres/row-level-security): "Enable RLS on every table in an exposed schema." `service_role` "bypasses RLS, so keep it server-side". "Views bypass RLS by default because they are usually created with the `postgres` user." Its example policies call `(select auth.uid())`.

## Rails

[Active Record Query Interface](https://guides.rubyonrails.org/active_record_querying.html#n-1-queries-problem): a query for N records "can sometimes trigger N extra queries; one for each record". With strict loading on, "an `ActiveRecord::StrictLoadingViolationError` will be raised if the record tries to lazily load any association".

## Prisma

[Using the expand and contract pattern for schema changes](https://www.prisma.io/dataguide/types/relational/expand-and-contract-pattern): "a multi-step process known as the _expand and contract pattern_ can be applied to safely migrate clients to use new data structures incrementally without taking the system offline."

## PlanetScale

[Safe migrations](https://planetscale.com/docs/vitess/schema-changes/safe-migrations): with it on, "Data Definition Language (DDL) statements issued to branches with safe migrations enabled will automatically be rejected"; changes go through deploy requests, which can be reverted.

## MySQL

[Online DDL operations](https://dev.mysql.com/doc/refman/8.4/en/innodb-online-ddl-operations.html) (8.4): a table per operation of whether it runs `INSTANT`, `INPLACE` or copies the table, and whether it permits concurrent DML. "Adding a column" is marked `Yes*` for instant; "Changing the column data type" rebuilds the table and permits no concurrent DML.

## SQLite

[ALTER TABLE](https://www.sqlite.org/lang_altertable.html): "SQLite supports a limited subset of ALTER TABLE": rename a table, rename a column, add a column, drop a column. Any other change follows a documented 12-step procedure that creates a new table, copies the rows and renames it.
