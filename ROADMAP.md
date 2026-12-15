# Roadmap

agentic-kit gives coding agents what they need to build a project to a high standard, and gives people a reason to trust the result. This page says what the kit will hold and in what order it gets built.

## How it is built

- **Shared core first, then kits in parallel.** The list below is a map, not a promise to build everything at once. What every kit uses lands first and alone: one `kit` binary, the language-neutral steps and the agent guard. After it, kits are built side by side, each in its own folder, and each is finished, tested and useful before it is marked done.
- **Atlas first.** An [atlas](atlases/README.md) records what public projects and companies do, with sources. A [kit](kits/README.md) makes decisions and cites the atlas for each one. No kit is written before its atlas.
- **Newest release only.** A kit targets the newest stable release of its language, runtime and frameworks, and uses everything that release has. Older releases are not supported. A release candidate is used only where the owner names it, and the picks below say where: Drizzle ORM 1.0.0-rc.6, and tsrs for a project that opts in.
- **Opinionated.** One pick per job: a library, a tool, a way to do it. What the pick replaces is banned, and the ban's message names the pick. An agent with two ways to do something uses both. Where the pick depends on what a project runs, the project chooses one, and the other is banned. An exception to one pick per job is named in the picks table with its reason; the only one is Effect Schema next to Zod in the Effect style.
- **Every kit has the same parts**: an atlas, decisions for every rule of every linter, a stack of picks, layers, fixtures, security checks (SAST and SCA), and the same check commands. [kits/README.md](kits/README.md) describes them and how a kit decides.
- **Layers, not presets.** A project picks one layer per axis (for example a runtime, a UI library and a role). A later layer may tighten an earlier one. It may loosen one only with a written reason.
- **Upgrades are decided.** When a linter gains a rule, the kit's tests fail until that rule is on or off with a reason.
- **Experimental layers.** A layer for a framework that is still in preview is marked experimental until the framework has a stable release.

## Kits

Targets were the newest stable releases on 2026-12-10.

| Kit | Targets | Axes and layers | Atlas |
| --- | --- | --- | --- |
| [Go](kits/go/README.md) | Go 1.27 (`go1.27.5`), golangci-lint 2.16 | Role: service, library, CLI. One stack for every role. | [go-lint](atlases/go-lint/README.md) |
| TypeScript | Node 26, TypeScript 7, React 19, Astro 7, Effect 4.2, Zod 4.6 | Runtime: Node, Cloudflare Workers, Convex, Bun, browser, Expo (React Native), NitroUI (experimental). UI: React, Vue, Svelte, SolidJS, Effect UI (experimental). Framework: Astro, Next.js, TanStack Start, SvelteKit, Nuxt. Role: service, web app, mobile app, library, CLI. Style: Effect (recommended) or plain. | [typescript](atlases/typescript/README.md) |
| HTML and CSS | HTML, HTMX 2, CSS, Tailwind 4 | Documents and templates; HTMX attributes; stylesheets. | [html-css](atlases/html-css/README.md) |
| Markdown | Markdown, MDX | Docs, agent instruction files and skills. | not needed: rumdl, lychee and the skills checks hold it |
| SQL | PostgreSQL first | Dialect: PostgreSQL, MySQL, SQLite. Kind: migrations, queries. | [sql](atlases/sql/README.md) |
| [Docker](kits/docker/README.md) | hadolint 2.16.1 (ShellCheck 0.12.0), BuildKit 0.35.2 checks, Compose Specification (compose-go 2.18.0) | Dockerfiles, Compose files. One rule set; exceptions file by file. | [docker](atlases/docker/README.md) |
| [Kubernetes](kits/kubernetes/README.md) | Kubernetes 1.37 (`v1.37.4`), Helm 4.3.3, kubeconform 0.8.0, kube-linter 0.8.3 | Manifests, Helm charts. One set of checks; exceptions in `agentic-kit.yaml`. | [kubernetes](atlases/kubernetes/README.md) |
| [Terraform](kits/terraform/README.md) | OpenTofu 1.13.11 or Terraform 1.17.3 (the project names one), TFLint 0.66.0 | Engine: opentofu (recommended), terraform. Rulesets: aws, azurerm, google. Layer: module rules in directories without a backend. | [terraform](atlases/terraform/README.md) |
| [GitHub Actions](kits/github-actions/README.md) | actionlint v1.7.12, zizmor v1.33.1 | Workflows, composite actions, Dependabot and Renovate configuration. | [github-actions](atlases/github-actions/README.md) |
| Rust, Python, Swift, Kotlin | Set by each atlas. | Set by each atlas. | not started |

SQL appears twice: as its own kit for migration and query files, and inside each language kit as rules for how code uses a database.

### TypeScript layers

A project picks one layer per axis. Every layer below is planned; the slice says when it is built.

| Axis | Layer | Slice |
| --- | --- | --- |
| Runtime | Node 26 | first |
| Runtime | Cloudflare Workers, with the platform's bindings (storage, queues, Durable Objects) | first |
| Runtime | Convex | second |
| Runtime | Bun | second |
| Runtime | Browser | second |
| Runtime | Expo (React Native) | second |
| Runtime | NitroUI | experimental |
| UI | React 19 | first |
| UI | Vue | second |
| UI | Svelte | second |
| UI | SolidJS | second |
| UI | Effect UI | experimental |
| Framework | Astro 7 | second |
| Framework | Next.js | second |
| Framework | TanStack Start | second |
| Framework | SvelteKit | second |
| Framework | Nuxt | second |
| Server | Hono or Effect's HTTP server (open pick) | first |
| Style | Effect 4.2 (recommended), or plain TypeScript (supported for teams that do not want Effect) | first |
| Schema | Zod 4.6 | first |
| Role | service, web app, mobile app, library, CLI | with the runtime it needs |

Another runtime or platform joins this table when a project needs it.

Open before the second slice: whether the Astro, Vue, Svelte and MDX type checkers run on TypeScript 7, the checker the toolchain below picks. The TypeScript atlas settles it before those layers are built.

### TypeScript toolchain

Decided, one tool per job. `kit check` fails when a refused tool's configuration file, dependency or lockfile is in the project, and the kit's agent file names the paved command for each job.

| Job | Pick | Refused |
| --- | --- | --- |
| Lint | oxlint, with type-aware rules on through `tsrs-lint` | ESLint, typescript-eslint, Biome, XO, TSLint, oxlint-tsgolint |
| Format | oxfmt; for Markdown, rumdl (the Markdown kit's formatter), and oxfmt leaves `.md` alone | Prettier, Biome, dprint |
| Type check | tsrs (TypeScript 7.1 in Rust); `@effect/tsgo` adds the Effect diagnostics in the Effect style | the `typescript` package as a dependency, TypeScript 6 and older |
| Packages | pnpm, with release age, trust policy and reviewed build scripts on | npm, Yarn and Bun lockfiles |
| Monorepo tasks | pnpm workspaces with Turborepo | Nx, Lerna, Rush |

Open: Tailwind class order and browser-compatibility lint, which ship today as a Prettier plugin and an ESLint plugin, both refused above. The HTML and CSS atlas settles where they run.

### TypeScript kit as one package

Next: a project installs the TypeScript kit as one package and extends it, and `kit sync` stops writing the project's TypeScript files. The installed tools allow it: oxlint 1.98 reads an `oxlint.config.ts` that extends configs imported from a package and loads plugins by package name (its `configuration_schema.json`), oxfmt 0.83 reads an `oxfmt.config.ts`, and a tsconfig extends a package path. For the HTML and CSS kit, stylelint 18.2 extends a package or a config object, and html-validate 11.29 extends shareable configs.

A project's whole lint setup:

```ts
// oxlint.config.ts
import { defineConfig } from "oxlint";
import { node, service } from "@agentic-kit/typescript/oxlint";

export default defineConfig({ extends: [node, service] });
```

The package name waits on where it is published (below). `kit check` keeps running the tools, and keeps its checks of pins, refused tools and pnpm's settings.

What moves where:

| Today in `kits/typescript` | In the package |
| --- | --- |
| `rules/*.yaml`, `picks.yaml` and the lint part of `layers/*.yaml` | One oxlint config per layer, in TypeScript: every rule on or off with its reason next to it, and the picks' bans |
| `oxlint-plugin.mjs` (3 rules) | The oxlint plugin in TypeScript: one file per rule, each with a test of code it must flag and code it must pass |
| The compiler options in `layers/*.yaml`, and `local-time.d.ts` | One tsconfig per layer to extend, and the local-time types |
| The formatter settings in `layers/*.yaml` | The oxfmt settings, for `oxfmt.config.ts` |
| `TestRulesComplete`, `TestEffectDiagnosticsComplete`, `TestSamples` (Go) | The package's own tests: a tool bump fails until each new rule is decided, and each rule's samples pass |
| `render.go` and `kit sync` for TypeScript | Removed |
| The project's exceptions in `agentic-kit.yaml` | The project's own config, through a helper of the package that requires the reason |
| `toolchain.yaml` | Stays in the kit: `kit check` holds the pins, the refused tools and pnpm's settings, and checks the package is at the kit's version |

The work, in order:

1. The plugin: port the 3 rules to TypeScript with their tests, and run the package's type check, lint and tests in CI.
2. Add rules to the plugin, each decided before it is ported, and none that fits only one project: a fetch has a deadline; no real-time waits in tests, and no test that cannot fail; secrets are compared in constant time, and read from the environment only in the configuration module; no RegExp or raw SQL built from input, and only safe redirects; logs are structured, and no secret reaches output; no module-level state; Effect's pipe style and its error channel; a Drizzle update or delete has a where clause.
3. The configs per layer, the tsconfigs, the oxfmt settings and the completeness tests in the package.
4. `kit check`: run oxlint and oxfmt with the project's own configs; check the package's version and that the configs and the tsconfig extend it; remove the TypeScript sync. Move the end-to-end tests to the new setup, the pnpm monorepo of [#93](https://github.com/WolfieLeader/agentic-kit/pull/93) included.
5. The HTML and CSS kit the same way: stylelint and html-validate configs in the package, and the oxfmt settings shared with TypeScript.
6. The TypeScript and HTML and CSS READMEs: how to install, extend and take an exception.

The decisions text files of #93 are not needed: each reason lives in the config's source.

Open:

- Publish to npm under a scope the owner owns, or install from GitHub (pnpm installs from git subdirectories; the exact syntax is still to confirm).
- A rule a project turns off without the helper: leave it to review, or flag it in `kit check`.
- Whether golangci-lint can extend a shared configuration, so the Go kit could work the same way.

## Picks

A kit is opinionated about every job a project hires a dependency or a provider for: one pick per job, and the alternatives refused. The kit tells agents the pick in its agent file and enforces it where a check can: a refused dependency, import, configuration file or lockfile fails `kit check`. A project's dependency list is the picks and nothing that duplicates one.

Two rules shape every pick:

- **The platform first.** The language's standard library or the platform's built-in when it does the job (Go `log/slog`, Web APIs on Workers). On a platform, its own SDK, binding and CLI, not a compatibility layer: the R2 binding on Cloudflare, not the AWS S3 SDK pointed at R2 (the binding "cannot generate presigned URLs", so presigning alone takes an S3 signer: [R2 docs](https://developers.cloudflare.com/r2/api/s3/presigned-urls/)); the `cf` CLI where it covers the job, not wrangler. Both CLIs send telemetry unless told not to, so the kit sets `DO_NOT_TRACK=1` for `cf` and `WRANGLER_SEND_METRICS=false` for wrangler ([cf](https://developers.cloudflare.com/cf/environment-variables/), [wrangler](https://developers.cloudflare.com/workers/wrangler/system-environment-variables/)).
- **No layer that is not needed.** OpenTelemetry only where a project needs it: one vendor with a native SDK, or the standard library writing JSON logs a backend ingests, needs no OpenTelemetry.

This holds for every kit, not only TypeScript. The Go kit's picks and bans are in [its README](kits/go/README.md) (the stack, and choices such as valkey-go or go-redis by server). Docker, Kubernetes, Terraform, SQL, CI and the rest each get a picks table from their atlas. A job with no pick is a gap to settle, not a free choice.

Decided:

Every kit, for the shell (pinned by checksum in [tools/tools.tsv](tools/tools.tsv), named in each kit's agent file):

| Job | Pick | Instead of |
| --- | --- | --- |
| Search text | `rg` (ripgrep) | `grep -r` |
| Find files | `fd` | `find` |
| Read and edit JSON | `jq` | `sed`, `awk` or `grep` on JSON |
| Read and edit YAML | `yq` | `sed`, `awk` or `grep` on YAML |
| Search and rewrite code by syntax | `ast-grep` | regular expressions over code |
| GitHub | `gh` | `curl` against the API |
| Secrets in the repository | `gitleaks` | hand-rolled patterns |
| Known-vulnerable dependencies | `osv-scanner` (and `govulncheck` for Go) | none |
| Code size | `scc` | `wc -l` |

Every kit, for the repository:

| Job | Pick | Instead of |
| --- | --- | --- |
| Dependency update pull requests | Renovate, self-hosted, run by the project's CI | Dependabot version updates (Dependabot security alerts stay on) |

Where the pick depends on the TypeScript style, the table gives both: a project is Effect or plain, and gets the picks of its style only.

| Job | Plain TypeScript | Effect style | Notes |
| --- | --- | --- | --- |
| SQL | Drizzle ORM 1.0 (`drizzle-orm` 1.0.0-rc.6; drizzle-kit writes the migrations) | same | Approved by the owner on the release candidate. Which tool applies the migrations is open (below). |
| PostgreSQL driver | Drizzle's own client, `drizzle-orm/postgres` (`connect`, `drizzle`) | same: plain Drizzle on its own driver, not Drizzle's Effect driver | Decided by the owner. Shipped in `drizzle-orm` 1.0.0-rc.6 (`postgres/index.d.ts`) from a package whose README says "Not supported for outside use"; its pool keeps idle connections and leaves TLS off unless told otherwise, so the kit sets both ([picks atlas](atlases/picks/data-and-infra.md#1-postgresql-driver)). Refused: `pg`, `postgres`, `@neondatabase/serverless`, and the `drizzle-orm/node-postgres`, `drizzle-orm/postgres-js` and `drizzle-orm/effect-postgres` adapters. |
| Schema | Zod 4.6: `zod` on the server, `zod/mini` in browser bundles where size counts | Zod, as in plain; Effect Schema is allowed too | The owner prefers Zod in both styles. Effect's HTTP API takes its endpoint schemas as Effect `Schema` values (TypeScript atlas, `layers.md`), so an Effect project may use Effect Schema there. No third validator. Floor `zod` 4.6.6: every earlier release can exhaust memory while validating oversized constrained collections ([GHSA-mrhx-c7xc-m3w5](https://github.com/advisories/GHSA-mrhx-c7xc-m3w5), high, fixed in 4.6.6). |

Open, for TypeScript and every kit after it, each settled by an atlas with evidence ([picks](atlases/picks/README.md) holds the facts), per layer and language where the answer differs. The Go kit has settled the same jobs where its stack names a pick (Valkey and Redis, Kafka, migrations, logging, IDs, JSON):

- HTTP server: Hono, or Effect's HTTP server.
- HTTP client: `fetch`, axios, or Effect's HTTP client; on React Native, Expo's `fetch` or Nitro Fetch.
- Data and infrastructure clients: Valkey and Redis clients; document (MongoDB), edge-SQL, search, analytics, vector and graph stores; brokers (Kafka, NATS, RabbitMQ, cloud queues), job queues and durable workflows; object storage. The migration runner: one per database, whatever language its services are in. Drizzle's migrator runs every pending migration in one transaction, so it cannot create an index concurrently, as squawk requires; goose runs a migration outside a transaction when the file says so.
- Service providers: hosting and cloud, managed databases, caches and brokers, secrets management, authentication, email, payments, logs, traces, metrics and errors, product analytics and feature flags, LLM APIs, object storage and CDN, DNS and container registries, backups and restore; per platform, its SDKs and CLI.
- Application libraries: logging, dates and time, IDs, configuration, password hashing, tokens, money, retries, CLIs, testing, internationalization.

## Beyond linting

- **Security in every kit**: static analysis of the project's own code (SAST), a scan of its dependencies for known vulnerabilities (SCA), and a secret scan over the repository.
- **Tools for agents**: a Brewfile for macOS and an installer for Ubuntu that set up the same command-line tools (search, JSON and YAML processing, and the linters the kits call), pinned and checked by checksum.
- **Build files**: a linter and a paved template for Makefiles, Dockerfiles, shell scripts and CI workflows.
- One check entrypoint per project, and git hooks that run it.
- An agent guard: a hook that blocks destructive or unreviewed commands before they run.
- Skills and reviewer agents.
- Kit sync: install a kit into a project with the project's own exceptions, and detect drift from it.
- Validation: rules the compiler or a linter can check, in Go and in TypeScript.
- Atlases for serverless and workers, cloud SDKs and data stores.
- Project structure: monorepo and polyrepo layouts, and a wiki.

## Order

Done:

1. Go kit: decisions for all 115 golangci-lint linters, the stack, a profile per role, fixtures and CI.
2. Tools for agents: the Brewfile and the Ubuntu installer.
3. Kit sync for Go: a project's own exceptions, and a drift check.
4. Check entrypoint and git hooks, with the dependency scan, the secret scan, the build-file linters and a spelling check over every file.

Also done: the agent guard, the Go custom analyzers, and the external skills catalog.

Now, in parallel (research only, so nothing conflicts):

5. Atlases: TypeScript (which settles the open picks), Docker, Kubernetes, Terraform, GitHub Actions, HTML and CSS, Markdown; then SQL and security (SAST and SCA).

Now, alone (every kit builds on it):

6. Shared core: one Go module and one `kit` binary (the analyzers and the guard fold in); the language-neutral steps run without a `go.mod`; `kit check` stays offline and gives the same answer every run, and `kit audit` runs what asks the network (vulnerability and licence databases, online workflow audits), so `govulncheck` moves there from `kit check`, and `osv-scanner` and zizmor's online audits join it; pinned tools are checked by version on every platform.

Then, in parallel, each after its atlas:

7. TypeScript kit, one slice at a time: base, Node, Cloudflare Workers, React and Effect first.
8. SQL kit: migrations (squawk with every rule decided, suppressions, immutability, ordering) and queries.
9. Docker, Kubernetes and Terraform kits.
10. HTML, CSS and Markdown kits.

Next:

11. TypeScript kit as one package: the oxlint plugin with the kit's own rules, a config per layer, and no `kit sync` for TypeScript ([above](#typescript-kit-as-one-package)).

Later:

12. The second TypeScript slice: Convex, Bun, the browser, Expo, Astro, Next.js, TanStack Start, Vue with Nuxt, Svelte with SvelteKit and SolidJS; then the experimental layers, NitroUI and Effect UI.
13. Skills and reviewer agents.
14. Validation rules for Go and TypeScript.
15. Atlases for serverless and workers, cloud SDKs and data stores.
16. Project structure and the wiki.
17. The next languages: Rust, Python, Swift, Kotlin.

Nothing on this page is dropped. The order only says what is built first.

## Status

| Item | State |
| --- | --- |
| [Go lint atlas](atlases/go-lint/README.md) | done |
| [Go kit](kits/go/README.md) | done |
| [Go custom analyzers (`kit-vet`)](kits/go/analyzers/README.md) | done |
| [Tools for agents](tools/README.md) | done |
| [Kit sync, check, fix, hooks and binary verification for Go](kits/go/README.md#use-the-kit-in-a-project) | done |
| [Agent guard (`agent-guard`)](guard/README.md) | done |
| [External skills catalog](SKILLS.md) | done |
| Shared core: one Go module, one [`kit`](kits/cmd/kit) that runs with or without a `go.mod`, `kit audit` for the network checks | done |
| Atlases: TypeScript, Docker, Kubernetes, Terraform, GitHub Actions, HTML and CSS, picks | done |
| [Docker kit](kits/docker/README.md) | done |
| [SQL atlas](atlases/sql/README.md), with the owner's open questions (the migration runner first) | done |
| [Kubernetes kit](kits/kubernetes/README.md) | done |
| [GitHub Actions kit](kits/github-actions/README.md) | done |
| [Terraform kit](kits/terraform/README.md) | done |
| [TypeScript kit](kits/typescript/README.md): base, Node, Workers, Effect, React and TanStack Start | done |
| [HTML and CSS kit](kits/html-css/README.md) | done |
| [SQL kit](kits/sql/README.md), for PostgreSQL 18 and 19 | done |
| [TypeScript kit as one package](#typescript-kit-as-one-package): the oxlint plugin, a config per layer, no `kit sync` for TypeScript | planned |
