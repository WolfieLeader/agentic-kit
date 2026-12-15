# Incidents

Public outages caused by a schema migration, a migration command, or a database privilege change, from the owners' own postmortems. Read on 2026-12-15. Each row names the check from [recurring-checks.md](recurring-checks.md) that targets the same failure; none of the postmortems says a specific tool would have prevented it.

## Summary

| Date | Who | What broke | Impact | Same failure as |
| --- | --- | --- | --- | --- |
| 2012-09-10 | GitHub | Online MySQL migration load failed health checks; failover to a cold replica | Downtime ("Monday's downtime") | [Timeouts and throttling](recurring-checks.md#2-timeouts-and-retries) |
| 2018-11-09 | Basecamp | `int` primary key hit 2,147,483,647 | ~5 h read-only | squawk `prefer-bigint-over-int` |
| 2021-11-27 | GitHub | Final rename of an online migration deadlocked read replicas | 2 h 50 m degraded | [Expand and contract](recurring-checks.md#3-expand-and-contract) |
| PostgreSQL 9.4 era | GoCardless | Foreign key waited for a lock; queries queued behind it | ~15 s API down | [Lock-safe DDL](recurring-checks.md#1-lock-safe-ddl), timeouts |
| 2024-01-24 | Linear | `TRUNCATE ... CASCADE` in a migration emptied related tables | ~5 h of data lost, restored from backup | [Role posture](recurring-checks.md#8-rls-and-role-posture), lint |
| 2024-02-21 | Resend | A local migration command ran against production and dropped all tables | ~12 h down | [Role posture](recurring-checks.md#8-rls-and-role-posture) |
| 2025-11-18 | Cloudflare | A grant change made a metadata query return duplicate rows | Core traffic failing ~3 h | [Role posture](recurring-checks.md#8-rls-and-role-posture) |
| 2026-05-04 | GitHub | Online migration plus peak traffic saturated database connections | ~1 h 6 m degraded | [Timeouts and throttling](recurring-checks.md#2-timeouts-and-retries) |

## GitHub, 2012-09-10

[GitHub availability this week](https://github.blog/news-insights/the-library/github-availability-this-week/) (2012-09-14): "We use a two-pass migration system to allow for zero-downtime MySQL schema migration." "Monday's migration caused higher load on the database than our operations team has previously seen ... So high, in fact, that they caused Percona Replication Manager's health checks to fail on the master." The failover landed on a server with "a cold InnoDB buffer pool", which failed its health checks in turn.

## Basecamp, 2018-11-09

[Postmortem on the read-only outage of Basecamp on November 9th, 2018](https://signalvnoise.com/svn3/postmortem-on-the-read-only-outage-of-basecamp-on-november-9th-2018/): "Basecamp 3 was in read-only mode for almost five hours." "The root cause was that our database hit the ceiling of 2,147,483,647 on our very busy events table." The post adds that Rails "moved to a new default for database tables in version 5.1 that was released in 2017", lifting the ceiling to 9,223,372,036,854,775,807.

**Check.** squawk `prefer-bigint-over-int` and `prefer-identity` are on by default; three of five surveyed configs exclude `prefer-bigint-over-int` ([repos.md](repos.md#squawk-configuration-across-the-five-configs)).

## GitHub, 2021-11-27

[GitHub Availability Report: November 2021](https://github.blog/news-insights/company-news/github-availability-report-november-2021/): "The final step in a migration is to perform a rename to move the updated table into the correct place. During the final step of this migration a significant portion of our MySQL read replicas entered a semaphore deadlock." GitHub "paused schema migrations until we know more on safeguarding against this issue" and plans to run migrations "in canary mode on a single shard".

## GoCardless

[Zero-downtime Postgres migrations - the hard parts](https://gocardless.com/blog/zero-downtime-postgres-migrations-the-hard-parts): "we took around 15 seconds of unexpected API downtime during a planned database migration". Adding a foreign key needed a lock on a table that a long-running query held; every later query on that table queued behind the `ALTER`. Fix named: "Set `lock_timeout` in your migration scripts".

**Check.** squawk `require-lock-timeout`, eugene E9, pgls `requireIdleInTransactionTimeout`.

## Linear, 2024-01-24

[Linear incident on Jan 24th, 2024](https://linear.app/now/linear-incident-on-jan-24th-2024) (2024-01-30): a migration ran `TRUNCATE TABLE <new_table> CASCADE;` to clear test data. "However, `CASCADE` simply truncates the entire contents of any tables that have foreign keys to the table." "When pull requests include migration, we do include CI warnings for dangerous migrations, like large indexing operations. The pull request was tested locally and reviewed by multiple engineers but the cascade operation was missed." Point-in-time recovery existed, but "the engineering team had never tested point-in-time recovery", so data from 04:47 to 09:56 UTC was restored by hand.

Remediations, verbatim:

- "No user on the production databases should have `TRUNCATE` privileges."
- "Improve how migrations are created and applied to the database. This includes better review practices from database admins—separate from code reviews—and linting of dangerous operations."
- "Make testing of database migrations in a staging environment easier and automated to reduce friction."

**Check.** squawk `ban-truncate-cascade` (on by default); pgls `banTruncate` and `banTruncateCascade`; a role posture test that the runtime role lacks `TRUNCATE`.

## Resend, 2024-02-21

[Incident report for February 21, 2024](https://resend.com/blog/incident-report-for-february-21-2024): "we performed a database migration command locally, but it incorrectly pointed to the production environment instead, which dropped all tables in production." Users could not send email or use the API "for 12 hours from 05:01 to 17:05 UTC". The first restore failed and a second backup was used. Remediation: "No accessible user role should have write privileges on the production database."

**Check.** No migration linter sees this: the SQL was valid. Only role posture (who can connect to production with DDL rights) targets it.

## Cloudflare, 2025-11-18

[Cloudflare outage on November 18, 2025](https://blog.cloudflare.com/18-november-2025-outage/): a change at 11:05 UTC made users' implicit access to tables in the `r0` database explicit. A query on `system.columns` that did not filter by database then returned each column twice, the Bot Management feature file doubled, and the proxy failed on it. "Core traffic was largely flowing as normal by 14:30"; 5xx volume returned to normal at 17:06. The database is ClickHouse, not PostgreSQL.

**Check.** Two lessons carry over: a grant change is a schema change and needs the same review; a catalog query should name its schema.

## GitHub, 2026-05-04

[GitHub availability report: May 2026](https://github.blog/news-insights/company-news/github-availability-report-may-2026/) (2026-06-11): "The disruption was triggered by a routine online schema migration running against a large, heavily-accessed database table. The migration had been progressing without issue for several hours, but as traffic ramped up toward the weekly peak, the combined load from the migration and normal production traffic saturated database connection capacity." Impact lasted "approximately one hour and six minutes". Follow-ups: "dynamic throttling that adapts to live cluster load" and "automated circuit breakers that will pause in-flight migrations when latency or connection utilization on the underlying database crosses safe thresholds". The same report describes a second incident in which "we ran a large database migration, which caused replication delays on several replica hosts".

## Not verified

- A 2026 GitHub incident in which a migration removed indexes that a query still named in an index hint was found only through search snippets. The August and September 2026 availability reports were read and do not describe it; the primary source was not found.
