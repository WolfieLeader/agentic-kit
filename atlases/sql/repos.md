# Surveyed repositories

28 public repositories that check SQL migrations or queries in CI, read at the commit linked in each row. Snapshot: 2026-12-15.

## How they were picked

1. GitHub code search for each tool's name in workflow files or its config file (counts below).
2. Repositories with the most stars from those results, plus known users of a pattern (`SET LOCAL enable_seqscan` tests, append-only migration journals, migration number checks), skipping forks, archives, tutorials and repositories with no commit in 2026, except mergestat/mergestat, kept for its pinned sqlfluff version.
3. Each row was kept only if the check was found in a file at the pinned commit. Two candidates were dropped: ent/ent and tuist/tuist use Atlas only in examples or docs, with no CI check on their own migrations.

Stars, default branch and license come from the GitHub API on 2026-12-15. "Last commit" is the pinned commit's date.

## Code search totals

`search/code` `total_count` on 2026-12-15. GitHub caps code search and counts files, not repositories; read them as "how common", not as a census.

| Query | Files |
| --- | --- |
| `squawk path:.github/workflows` | 422 |
| `squawk-action path:.github/workflows` | 32 |
| `filename:.squawk.toml` | 229 |
| `strong_migrations filename:Gemfile` | 1,320 |
| `pgtap path:.github/workflows` | 2,252 |
| `"atlas migrate lint" path:.github/workflows` | 43 |
| `"drizzle-kit check" path:.github/workflows` | 408 |
| `"sqlfluff lint" path:.github/workflows` | 1,180 |
| `"sqlc vet" path:.github/workflows` | 70 |
| `"eugene lint" path:.github/workflows` | 0 |
| `"pg_prove" path:.github/workflows` | 192 |
| `"lintmigrations" path:.github/workflows` | 66 |
| `"django-migration-linter"` | 1,896 |
| `excellent_migrations filename:mix.exs` | 38 |
| `"SET LOCAL enable_seqscan"` | 13,472 |

## Table

Columns: **Lint** is a migration or SQL linter; **History** is a check on the order or immutability of migration files; **Down** is a check or test of down migrations; **DB test** is a test that runs against a real database for schema, plan or privilege facts; **Drift** is a check that the schema in code matches the migrations.

| Repository | Stars | License | Stack | Lint | History | Down | DB test | Drift |
| --- | ---: | --- | --- | --- | --- | --- | --- | --- |
| [mastodon/mastodon](https://github.com/mastodon/mastodon/tree/272e0d1acb7c9333eb9e2b1d6fc27e3a3c0354ab) | 50,670 | AGPL-3.0 | Rails, PostgreSQL | strong_migrations | — | — | migrations on PostgreSQL 14-17, pre- and post-deploy | — |
| [forem/forem](https://github.com/forem/forem/tree/8f82dce347de7e067e3072eb5b843748f2c3e431) | 22,849 | AGPL-3.0 | Rails, PostgreSQL | strong_migrations with `check_down` | — | checked by strong_migrations | `EXPLAIN` test with `enable_seqscan = off` | — |
| [rubygems/rubygems.org](https://github.com/rubygems/rubygems.org/tree/45fb63cf529e9f08f093b1da5f443e86ff63eba1) | 2,446 | MIT | Rails, PostgreSQL | strong_migrations with timeouts | — | — | — | — |
| [openstreetmap/openstreetmap-website](https://github.com/openstreetmap/openstreetmap-website/tree/fb357432d1076546df3825996fb3862d1479f681) | 2,920 | GPL-2.0 | Rails, PostgreSQL | strong_migrations | — | — | — | — |
| [gitlabhq/gitlabhq](https://github.com/gitlabhq/gitlabhq/tree/d7b9a6176ab4e279465ba3ee09922cde2b74de47) | 24,539 | NOASSERTION | Rails, PostgreSQL | 45 `Migration/*` RuboCop cops | — | required by its docs | — | — |
| [zammad/zammad](https://github.com/zammad/zammad/tree/ea0b296fc132884691862ed86cf87755c848989a) | 6,200 | AGPL-3.0 | Rails, PostgreSQL | — | — | — | `EXPLAIN` test with `enable_seqscan = off` | — |
| [omnivore-app/omnivore](https://github.com/omnivore-app/omnivore/tree/bc8edc97a36008f1c77a3f278fcb75a6ae4a9373) | 16,461 | AGPL-3.0 | SQL files, PostgreSQL | squawk (changed files) | — | — | — | — |
| [frain-dev/convoy](https://github.com/frain-dev/convoy/tree/5b3015a92aa87959cdf432dcf2945ffe23e3e1bd) | 2,898 | NOASSERTION | Go, `-- +migrate` SQL files, sqlc | squawk; own index-vs-DDL check | — | — | — | — |
| [chdsbd/kodiak](https://github.com/chdsbd/kodiak/tree/68f5d3d2d9ab26ce62ddb2d9d2a883423081a50f) | 1,124 | AGPL-3.0 | Django, PostgreSQL | squawk on `sqlmigrate` output | — | — | — | — |
| [discord/access](https://github.com/discord/access/tree/c7a4c1b07834f0a7637ba0afaed8b5a7917b29ab) | 494 | Apache-2.0 | Flask, Alembic | squawk (hash-pinned) | single Alembic head | `downgrade -1` then `upgrade` | — | `alembic check` |
| [PrairieLearn/PrairieLearn](https://github.com/PrairieLearn/PrairieLearn/tree/8938f3e9699f14c121ae89c1a40403186da24aac) | 544 | NOASSERTION | Node, SQL files, PostgreSQL | squawk; sqlfluff | — | — | — | — |
| [DependencyTrack/dependency-track](https://github.com/DependencyTrack/dependency-track/tree/e737604039b7026d0b40043482d7d11f2738e0ac) | 4,621 | Apache-2.0 | Java, Flyway, PostgreSQL | squawk 2.63.0 (image digest) on changed files | — | — | — | — |
| [formbricks/formbricks](https://github.com/formbricks/formbricks/tree/89a493635a8c741f0867d2e62a30abe9ce8dcfcf) | 13,389 | NOASSERTION | Prisma, PostgreSQL | squawk 2.63.0 | — | — | — | — |
| [coder/coder](https://github.com/coder/coder/tree/29adcec3ef18f5473165284d93bd1135b86526fd) | 17,651 | AGPL-3.0 | Go, `.up.sql`/`.down.sql` files, sqlc | `sqlc vet` on PostgreSQL 17 | — | 659 up / 659 down; down tested | up with fixtures | `sqlc verify` |
| [openmeterio/openmeter](https://github.com/openmeterio/openmeter/tree/baf4b3fb544c24d11acc76b092fe7fb9bc7839f5) | 2,496 | Apache-2.0 | Go, ent, Atlas | `atlas migrate lint --latest 10` | `atlas.sum` append-only script; `migrate validate` | — | — | `atlas` diff |
| [simstudioai/sim](https://github.com/simstudioai/sim/tree/0d8667dde17795f01de65cf8ec565a6f43f76d44) | 30,319 | Apache-2.0 | Drizzle, PostgreSQL | own expand/contract classifier | — | — | lock-wait logging in CI | `drizzle-kit generate` diff |
| [CapSoftware/Cap](https://github.com/CapSoftware/Cap/tree/ab926cd3fcdbfd83e6f52e276f8e8ff03cf9153c) | 26,591 | NOASSERTION | Drizzle, MySQL | — | `_journal.json` append-only | — | — | — |
| [immich-app/immich](https://github.com/immich-app/immich/tree/b701b6fa06a7dd39a974f09ba10617e336378f07) | 121,527 | AGPL-3.0 | TypeScript, PostgreSQL | — | `migrations verify-order --append-only-from` | — | — | — |
| [multica-ai/multica](https://github.com/multica-ai/multica/tree/d7269eefb848e5afb0d8357105535b94da3ccf81) | 60,545 | NOASSERTION | Go, SQL files | — | duplicate number check, re-run on open PRs | — | — | — |
| [getsentry/sentry](https://github.com/getsentry/sentry/tree/e0602e79241047c0fd4de06e6b4552056a58d294) | 45,995 | NOASSERTION | Django, PostgreSQL | safe schema editor; SQL posted on PRs | `migrations_lockfile.txt` | — | apply twice | `makemigrations --check` |
| [PostHog/posthog](https://github.com/PostHog/posthog/tree/91bf421c3992a75773e7b2a5194978f76b57fa22) | 41,573 | NOASSERTION | Django, PostgreSQL | `analyze_migration_risk --fail-on-blocked` | deleted-migration lint | — | — | `makemigrations --check` |
| [zulip/zulip](https://github.com/zulip/zulip/tree/72006fe6d674eb932b4d54bbdb284a46af6ea158) | 26,451 | Apache-2.0 | Django, PostgreSQL | no auto-named migrations | — | — | — | `makemigrations --check` |
| [HumanSignal/label-studio](https://github.com/HumanSignal/label-studio/tree/c3f68b0aab44403757a6e63d5c4fd2c7606f5f68) | 28,883 | Apache-2.0 | Django, PostgreSQL and SQLite | django-migration-linter | — | — | migrations on SQLite and PostgreSQL | — |
| [pgpartman/pg_partman](https://github.com/pgpartman/pg_partman/tree/e0a6c384a6c77846d2560f9251089339c9637814) | 2,863 | NOASSERTION | PostgreSQL extension | — | — | — | pgTAP via `pg_prove` | — |
| [supabase/dbdev](https://github.com/supabase/dbdev/tree/f4f945c6227849c49f4f2d06c35b27e27dff030e) | 444 | Apache-2.0 | Supabase, PostgreSQL | — | — | — | pgTAP via `supabase test db` | — |
| [artifacthub/hub](https://github.com/artifacthub/hub/tree/d4cdf71678a7d44b58994b0f6ba9c20351017a16) | 2,126 | Apache-2.0 | Go, PostgreSQL functions | — | — | — | pgTAP via `pg_prove` | — |
| [MIT-LCP/mimic-code](https://github.com/MIT-LCP/mimic-code/tree/e3e0310d9ad49dfba7947f630a55e4c7fdfa68f2) | 3,459 | MIT | SQL concepts (BigQuery, PostgreSQL) | sqlfluff 4.1.0 annotations | — | — | — | — |
| [mergestat/mergestat](https://github.com/mergestat/mergestat/tree/3719edfccd226f0d4343d11b96e20f441df108d3) | 541 | MIT | Go, PostgreSQL | sqlfluff 1.3.2 | — | — | — | — |

Totals, of 28: a linter, cop or own lint script 21 (squawk 7, strong_migrations 4, sqlfluff 3 with PrairieLearn also in squawk, Atlas 1, `sqlc vet` 1, django-migration-linter 1, own code 5: GitLab, Sim, Sentry, PostHog, Zulip); a history check 7; down migrations checked or tested 4; a real-database test 10; a drift check 7. mergestat/mergestat's last commit is 2024-05-28; it is kept for its pinned sqlfluff version only.

## Evidence per repository

### Rails

- **mastodon/mastodon.** `strong_migrations` in the [Gemfile L92](https://github.com/mastodon/mastodon/blob/272e0d1acb7c9333eb9e2b1d6fc27e3a3c0354ab/Gemfile#L92); `start_after` and `target_version 14` in [config/initializers/strong_migrations.rb L3-L4](https://github.com/mastodon/mastodon/blob/272e0d1acb7c9333eb9e2b1d6fc27e3a3c0354ab/config/initializers/strong_migrations.rb#L3-L4). [test-migrations.yml](https://github.com/mastodon/mastodon/blob/272e0d1acb7c9333eb9e2b1d6fc27e3a3c0354ab/.github/workflows/test-migrations.yml#L28-L33) runs on PostgreSQL 14, 15, 16 and 17, first with `SKIP_POST_DEPLOYMENT_MIGRATIONS` and then without, and checks the result each time ([L76-L108](https://github.com/mastodon/mastodon/blob/272e0d1acb7c9333eb9e2b1d6fc27e3a3c0354ab/.github/workflows/test-migrations.yml#L76-L108)). At this commit `db/post_migrate` holds 83 files and `db/migrate` 554.
- **forem/forem.** [Initializer L2-L11](https://github.com/forem/forem/blob/8f82dce347de7e067e3072eb5b843748f2c3e431/config/initializers/strong_migrations.rb#L2-L11): `start_after`, `enable_check(:remove_index)`, `target_postgresql_version 15`, `check_down = true`. A query spec sets `SET LOCAL enable_seqscan = off` and expects the plan to name an index ([unpublish_alls_query_spec.rb L59-L67](https://github.com/forem/forem/blob/8f82dce347de7e067e3072eb5b843748f2c3e431/spec/queries/audit_log/unpublish_alls_query_spec.rb#L59-L67)).
- **rubygems/rubygems.org.** [Initializer L4-L17](https://github.com/rubygems/rubygems.org/blob/45fb63cf529e9f08f093b1da5f443e86ff63eba1/config/initializers/strong_migrations.rb#L4-L17): `lock_timeout = 10.seconds`, `statement_timeout = 1.hour`, `auto_analyze`, `target_version = "18"`.
- **openstreetmap/openstreetmap-website.** `strong_migrations` in the [Gemfile L69](https://github.com/openstreetmap/openstreetmap-website/blob/fb357432d1076546df3825996fb3862d1479f681/Gemfile#L69); `start_after` in the [initializer L3](https://github.com/openstreetmap/openstreetmap-website/blob/fb357432d1076546df3825996fb3862d1479f681/config/initializers/strong_migrations.rb#L3).
- **gitlabhq/gitlabhq** (read-only mirror; pinned commit 2026-10-23). [`rubocop/cop/migration`](https://github.com/gitlabhq/gitlabhq/tree/d7b9a6176ab4e279465ba3ee09922cde2b74de47/rubocop/cop/migration) holds 45 cops, among them `add_concurrent_index`, `add_concurrent_foreign_key`, `datetime`, `timestamps`, `round_timestamp`, `prevent_index_creation`, `with_lock_retries_disallowed_method` and `prevent_single_statement_with_disable_ddl_transaction`. Its docs are in [practitioners.md](practitioners.md#gitlab).
- **zammad/zammad.** [spec/models/user_spec.rb L362-L366, L417-L421](https://github.com/zammad/zammad/blob/ea0b296fc132884691862ed86cf87755c848989a/spec/models/user_spec.rb#L362-L366): `SET LOCAL enable_seqscan = off`, then asserts the `EXPLAIN` output names an index.

### squawk users

- **omnivore-app/omnivore.** [lint-migrations.yml L13-L25](https://github.com/omnivore-app/omnivore/blob/bc8edc97a36008f1c77a3f278fcb75a6ae4a9373/.github/workflows/lint-migrations.yml#L13-L25): `sbdchd/squawk-action@v1` on changed `*.do.*.sql` files against `main`. No `.squawk.toml`.
- **frain-dev/convoy.** [lint-migrations.yml L31-L45](https://github.com/frain-dev/convoy/blob/5b3015a92aa87959cdf432dcf2945ffe23e3e1bd/.github/workflows/lint-migrations.yml#L31-L45): lists changed migrations, runs its own [`cmd/validate-migrations`](https://github.com/frain-dev/convoy/blob/5b3015a92aa87959cdf432dcf2945ffe23e3e1bd/cmd/validate-migrations/main.go#L170-L194) (it fails a `-- +migrate` block that mixes index operations with other DDL, and tells the author to keep index operations in a `notransaction` block), then `squawk-action` pinned to a commit SHA (v2.0.1). [.squawk.toml L1-L8](https://github.com/frain-dev/convoy/blob/5b3015a92aa87959cdf432dcf2945ffe23e3e1bd/.squawk.toml#L1-L8) excludes six rules.
- **chdsbd/kodiak.** [web_api.yml L86-L123](https://github.com/chdsbd/kodiak/blob/68f5d3d2d9ab26ce62ddb2d9d2a883423081a50f/.github/workflows/web_api.yml#L86-L123): starts PostgreSQL 12, renders changed Django migrations to SQL with [`s/squawk.py`](https://github.com/chdsbd/kodiak/blob/68f5d3d2d9ab26ce62ddb2d9d2a883423081a50f/web_api/s/squawk.py#L10), and lints them with `squawk-action@v1`, version `latest`.
- **discord/access.** [db-migrations.yml L72-L116](https://github.com/discord/access/blob/c7a4c1b07834f0a7637ba0afaed8b5a7917b29ab/.github/workflows/db-migrations.yml#L72-L116): fails on more than one Alembic head, installs squawk from hash-pinned wheels, lints migrations changed since `HEAD^1`, runs `alembic upgrade head`, `alembic check`, then `downgrade -1` and `upgrade head` again. [.squawk.toml](https://github.com/discord/access/blob/c7a4c1b07834f0a7637ba0afaed8b5a7917b29ab/.squawk.toml#L5-L55) sets `pg_version = "14.0"` and excludes 11 rules, each with a reason.
- **PrairieLearn/PrairieLearn.** [.squawk.toml L1-L23](https://github.com/PrairieLearn/PrairieLearn/blob/8938f3e9699f14c121ae89c1a40403186da24aac/.squawk.toml#L1-L23): `pg_version = "16.0"`, `assume_in_transaction = true`, 13 excluded rules, old migrations in `excluded_paths`. [Makefile L170-L172](https://github.com/PrairieLearn/PrairieLearn/blob/8938f3e9699f14c121ae89c1a40403186da24aac/Makefile#L170-L172) runs sqlfluff and squawk.
- **DependencyTrack/dependency-track.** [ci-lint.yaml L112-L128](https://github.com/DependencyTrack/dependency-track/blob/e737604039b7026d0b40043482d7d11f2738e0ac/.github/workflows/ci-lint.yaml#L112-L128) calls [`make lint-migrations`](https://github.com/DependencyTrack/dependency-track/blob/e737604039b7026d0b40043482d7d11f2738e0ac/Makefile#L85-L109), which lints changed migrations with the squawk 2.63.0 image pinned by digest ([L28](https://github.com/DependencyTrack/dependency-track/blob/e737604039b7026d0b40043482d7d11f2738e0ac/Makefile#L28)). [.squawk.toml L17-L26](https://github.com/DependencyTrack/dependency-track/blob/e737604039b7026d0b40043482d7d11f2738e0ac/.squawk.toml#L17-L26).
- **formbricks/formbricks.** [packages/database/.squawk.toml L1-L15](https://github.com/formbricks/formbricks/blob/89a493635a8c741f0867d2e62a30abe9ce8dcfcf/packages/database/.squawk.toml#L1-L15); `lint:migrations` and `squawk-cli` 2.63.0 in [package.json L68, L103](https://github.com/formbricks/formbricks/blob/89a493635a8c741f0867d2e62a30abe9ce8dcfcf/packages/database/package.json#L68): `squawk --config ./.squawk.toml`. A recent migration sets `lock_timeout = '1s'` and adds a `CHECK ... NOT VALID` ([migration.sql](https://github.com/formbricks/formbricks/blob/89a493635a8c741f0867d2e62a30abe9ce8dcfcf/packages/database/migration/20261214110002_validate_knowledge_graphs/migration.sql)).

### Go

- **coder/coder.** CI runs `sqlc vet` against PostgreSQL 17 ([ci.yaml L1488-L1492](https://github.com/coder/coder/blob/29adcec3ef18f5473165284d93bd1135b86526fd/.github/workflows/ci.yaml#L1488-L1492)); the [Makefile L1779-L1787](https://github.com/coder/coder/blob/29adcec3ef18f5473165284d93bd1135b86526fd/Makefile#L1779-L1787) runs `sqlc verify` and `sqlc vet`. `coderd/database/migrations` holds 659 `.up.sql` and 659 `.down.sql` files; [`fix_migration_numbers.sh`](https://github.com/coder/coder/blob/29adcec3ef18f5473165284d93bd1135b86526fd/coderd/database/migrations/fix_migration_numbers.sh) renumbers a branch's migrations after a rebase. [migrate_test.go](https://github.com/coder/coder/blob/29adcec3ef18f5473165284d93bd1135b86526fd/coderd/database/migrations/migrate_test.go#L209) runs every migration up with fixture data (L209) and runs down after up (L349).
- **openmeterio/openmeter.** `make migrate-check` ([Makefile L62-L94](https://github.com/openmeterio/openmeter/blob/baf4b3fb544c24d11acc76b092fe7fb9bc7839f5/Makefile#L62-L94)): schema diff, `atlas migrate --env local lint --latest 10`, `atlas migrate validate`. CI downloads Atlas and checks its sha256 ([ci.yaml L354-L377](https://github.com/openmeterio/openmeter/blob/baf4b3fb544c24d11acc76b092fe7fb9bc7839f5/.github/workflows/ci.yaml#L354-L377)). [pr-checks.yaml L45](https://github.com/openmeterio/openmeter/blob/baf4b3fb544c24d11acc76b092fe7fb9bc7839f5/.github/workflows/pr-checks.yaml#L45) runs a script that fails when `atlas.sum` changes other than by appending. [atlas.hcl L69-L85](https://github.com/openmeterio/openmeter/blob/baf4b3fb544c24d11acc76b092fe7fb9bc7839f5/atlas.hcl#L69-L85): `non_linear` error, `destructive` not an error, `data_depend` and `incompatible` errors; dev database `docker://postgres/15`.
- **multica-ai/multica.** [migration-numbers.yml L44](https://github.com/multica-ai/multica/blob/d7269eefb848e5afb0d8357105535b94da3ccf81/.github/workflows/migration-numbers.yml#L44) runs [`scripts/check-migration-numbers.mjs --base origin/main`](https://github.com/multica-ai/multica/blob/d7269eefb848e5afb0d8357105535b94da3ccf81/scripts/check-migration-numbers.mjs#L2-L14): fails on a duplicate numeric prefix, and re-runs on open pull requests when `main` gains a migration.
- **artifacthub/hub.** [ci.yml L89-L93](https://github.com/artifacthub/hub/blob/d4cdf71678a7d44b58994b0f6ba9c20351017a16/.github/workflows/ci.yml#L89-L93): `create extension pgtap`, then `pg_prove` on schema and function tests.
- **mergestat/mergestat.** [lint_sql.yml L13-L17](https://github.com/mergestat/mergestat/blob/3719edfccd226f0d4343d11b96e20f441df108d3/.github/workflows/lint_sql.yml#L13-L17): `pip install sqlfluff==1.3.2`, then `sqlfluff lint`.

### TypeScript

- **simstudioai/sim.** `check:migrations` in [package.json L81](https://github.com/simstudioai/sim/blob/0d8667dde17795f01de65cf8ec565a6f43f76d44/package.json#L81) runs [`scripts/check-migrations-safety.ts`](https://github.com/simstudioai/sim/blob/0d8667dde17795f01de65cf8ec565a6f43f76d44/scripts/check-migrations-safety.ts#L3-L25) on new migration files only: statements that break the running app are a hard error, some need an annotation `-- migration-safe: <reason>`, others warn. CI sets `log_lock_waits = on` and `deadlock_timeout = 1000` on the test database so lock waits show in the log ([checks.yml L193](https://github.com/simstudioai/sim/blob/0d8667dde17795f01de65cf8ec565a6f43f76d44/.github/workflows/checks.yml#L193)) and fails when `drizzle-kit generate` produces a new file ([L873-L882](https://github.com/simstudioai/sim/blob/0d8667dde17795f01de65cf8ec565a6f43f76d44/.github/workflows/checks.yml#L873-L882)).
- **CapSoftware/Cap.** [validate-migration-journal.yml L45-L71](https://github.com/CapSoftware/Cap/blob/ab926cd3fcdbfd83e6f52e276f8e8ff03cf9153c/.github/workflows/validate-migration-journal.yml#L45-L71): fails when Drizzle's `_journal.json` loses or changes an entry, or changes its `version` or `dialect`. [infra-database.yml L93](https://github.com/CapSoftware/Cap/blob/ab926cd3fcdbfd83e6f52e276f8e8ff03cf9153c/.github/workflows/infra-database.yml#L93) applies with `drizzle-kit migrate`.
- **immich-app/immich.** [migration-order.yml L59-L60](https://github.com/immich-app/immich/blob/b701b6fa06a7dd39a974f09ba10617e336378f07/.github/workflows/migration-order.yml#L59-L60): `migrations verify-order --append-only-from` an `ORDER` file.
- **PrairieLearn/PrairieLearn** also runs sqlfluff on its query files ([.sqlfluff](https://github.com/PrairieLearn/PrairieLearn/blob/8938f3e9699f14c121ae89c1a40403186da24aac/.sqlfluff#L9)).

### Python

- **getsentry/sentry.** [migrations.yml L80-L93](https://github.com/getsentry/sentry/blob/e0602e79241047c0fd4de06e6b4552056a58d294/.github/workflows/migrations.yml#L80-L93) posts the SQL of each added migration on the pull request. [scripts/migration-check.sh L7](https://github.com/getsentry/sentry/blob/e0602e79241047c0fd4de06e6b4552056a58d294/scripts/migration-check.sh#L7) runs `makemigrations --check` and [`migrations_lockfile.txt`](https://github.com/getsentry/sentry/blob/e0602e79241047c0fd4de06e6b4552056a58d294/migrations_lockfile.txt#L1-L6) records the latest migration per app: "If you have a conflict in this file, it means that someone has committed a migration ahead of you." Its schema editor builds on `django_zero_downtime_migrations` ([schema.py L12-L16](https://github.com/getsentry/sentry/blob/e0602e79241047c0fd4de06e6b4552056a58d294/src/sentry/db/postgres/schema.py#L12-L16)) and raises on changing the type of an indexed column (L132), renaming a table (L171), deleting a model (L181) and removing a field (L194). [migrations-drift.yml L44-L61](https://github.com/getsentry/sentry/blob/e0602e79241047c0fd4de06e6b4552056a58d294/.github/workflows/migrations-drift.yml#L44-L61) applies migrations twice.
- **PostHog/posthog.** The `check-migrations` job ([.depot/workflows/ci-backend.yml L2417](https://github.com/PostHog/posthog/blob/91bf421c3992a75773e7b2a5194978f76b57fa22/.depot/workflows/ci-backend.yml#L2417)) prints `sqlmigrate` for each changed migration (L2722), runs `analyze_migration_risk --fail-on-blocked` (L2781; [command](https://github.com/PostHog/posthog/blob/91bf421c3992a75773e7b2a5194978f76b57fa22/posthog/management/commands/analyze_migration_risk.py#L18-L22)) and `makemigrations --check --dry-run` (L3032). A separate step lints deleted migrations (L2141).
- **zulip/zulip.** [tools/test-migrations L5-L36](https://github.com/zulip/zulip/blob/72006fe6d674eb932b4d54bbdb284a46af6ea158/tools/test-migrations#L5-L36): fails on auto-named migrations and runs `makemigrations --check --dry-run`.
- **HumanSignal/label-studio.** [test_migrations.yml L117-L125](https://github.com/HumanSignal/label-studio/blob/c3f68b0aab44403757a6e63d5c4fd2c7606f5f68/.github/workflows/test_migrations.yml#L117-L125): `lintmigrations --warnings-as-errors --git-commit-id <base SHA>`, in a SQLite job and a PostgreSQL job (L23, L65); options in [settings/base.py L1136-L1140](https://github.com/HumanSignal/label-studio/blob/c3f68b0aab44403757a6e63d5c4fd2c7606f5f68/label_studio/core/settings/base.py#L1136-L1140).
- **MIT-LCP/mimic-code.** [lint_sqlfluff.yml L25-L42](https://github.com/MIT-LCP/mimic-code/blob/e3e0310d9ad49dfba7947f630a55e4c7fdfa68f2/.github/workflows/lint_sqlfluff.yml#L25-L42): `sqlfluff==4.1.0`, `--nofail` with annotations; [.sqlfluff L1-L25](https://github.com/MIT-LCP/mimic-code/blob/e3e0310d9ad49dfba7947f630a55e4c7fdfa68f2/.sqlfluff#L1-L25).

### PostgreSQL extensions and Supabase

- **pgpartman/pg_partman.** [ci.yml L17-L21](https://github.com/pgpartman/pg_partman/blob/e0a6c384a6c77846d2560f9251089339c9637814/.github/workflows/ci.yml#L17-L21) installs pgTAP and runs `pg_prove`.
- **supabase/dbdev.** [pgTAP.yaml L14-L20](https://github.com/supabase/dbdev/blob/f4f945c6227849c49f4f2d06c35b27e27dff030e/.github/workflows/pgTAP.yaml#L14-L20): `supabase start`, then `supabase test db`.

## squawk configuration across the five configs

Five of the seven squawk users keep a `.squawk.toml` (omnivore and kodiak run the defaults). Every excluded rule is on by default at v2.75.0; `require-timeout-settings` is an alias, and excluding it excludes `require-lock-timeout` and `require-statement-timeout` ([lib.rs L203-L211, L779-L784](https://github.com/sbdchd/squawk/blob/v2.75.0/crates/squawk_linter/src/lib.rs#L203-L211)). The reasons the repos give are in [recurring-checks.md](recurring-checks.md#excluded-squawk-rules).

| Excluded rule | Repos | Which |
| --- | ---: | --- |
| `require-lock-timeout` / `require-statement-timeout` (directly or via the alias) | 4 | discord/access, PrairieLearn, DependencyTrack, formbricks (statement only) |
| `prefer-identity` | 3 | discord/access, PrairieLearn, convoy |
| `prefer-text-field` | 3 | discord/access, PrairieLearn, convoy |
| `prefer-bigint-over-int` | 3 | PrairieLearn, convoy, formbricks |
| `require-concurrent-index-creation`, `require-concurrent-index-deletion` | 2 | discord/access, PrairieLearn |
| `adding-not-nullable-field` | 2 | discord/access, PrairieLearn |
| `prefer-timestamp-tz` | 2 | discord/access, formbricks |
| `ban-drop-table` | 2 | PrairieLearn, convoy |
| `adding-required-field`, `ban-drop-column`, `ban-drop-not-null`, `renaming-column`, `renaming-table` | 1 | PrairieLearn |
| `adding-foreign-key-constraint`, `constraint-missing-not-valid`, `disallowed-unique-constraint` | 1 | discord/access |
| `prefer-robust-stmts`, `prefer-bigint-over-smallint` | 1 | convoy |

`pg_version` is set by four: 14.0 (discord/access), 14.0.0 (DependencyTrack), 15.0 (formbricks), 16.0 (PrairieLearn). `assume_in_transaction` is `true` in PrairieLearn and `false` in formbricks, whose comment says Prisma adds no transaction around a file it can parse.
