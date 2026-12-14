# Picks

Facts for choosing one library, service or tool per job, for the TypeScript kit (Node 26, Cloudflare Workers, React 19 in the browser) and the Go kit. Each job lists the candidates with their versions, licenses, maintenance, advisories, runtime support and sources.

This atlas records no decision and makes no recommendation. The decisions it informs are made in each kit, with the reasons next to them.

Snapshot: 2026-12-14.

## Files

| File | Jobs |
| --- | --- |
| [data-and-infra.md](data-and-infra.md) | PostgreSQL driver, migrations, Valkey and Redis, job queues, brokers, durable workflows, event schemas, object storage, document databases, embedded and edge SQL, ClickHouse, search, vector search, graph databases |
| [providers.md](providers.md) | Hosting, managed PostgreSQL, Valkey and Redis, auth, email, payments, traces and metrics, analytics and flags, LLM APIs, managed stores, logs, error tracking, managed brokers, workflow engines, secrets, object storage and CDN, DNS and registries, vector and graph services, platform SDKs and CLIs |
| [app-libraries.md](app-libraries.md) | Logging (and what OpenTelemetry costs), dates, IDs, configuration, password hashing, JOSE, money, retries, CLIs, testing, HTML sanitizing, React data and state, React forms, and Effect 4.2 across them |

## Method

Each file ends with its own method: which registries, APIs and pages were read, how counts were taken, and which numbers are the projects' own claims. Versions and dates were checked against the npm registry, proxy.golang.org, GitHub releases and the Terraform registry; advisories against the OSV API.

## Coverage limits

Each file ends with its own coverage limits. Across all three:

- No client was run on Cloudflare Workers, Bun or Deno. A Workers row reports what the vendor or Cloudflare states, or what the package imports.
- Benchmarks and performance numbers are the projects' own, unless a row says otherwise.
- Commit concentration for a monorepo covers the whole repository, not the one package.
- Prices, plans and licenses change. Each is as of the snapshot date, from the page cited.
