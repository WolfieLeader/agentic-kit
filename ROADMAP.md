# Roadmap

agentic-kit gives coding agents what they need to build a project to a high standard, and gives people a reason to trust the result. This page says what the kit will hold and in what order it gets built.

## How it is built

- **Atlas first.** An [atlas](atlases/README.md) records what public projects and companies do, with sources. A kit makes decisions and cites the atlas for each one. No kit is written before its atlas.
- **Every kit has the same six parts.**
  1. An atlas.
  2. A decisions table: every rule of every linter, on or off, with a reason.
  3. Layers: small sets of rules and settings that a project combines.
  4. Picks: the preferred package or tool for a job, with the reason, and the ban that enforces it. The ban's message names the replacement.
  5. Fixtures: code that must be flagged and code that must pass, for every custom rule and every ban.
  6. The same check commands in every language: fast, full and fix.
- **Layers, not presets.** A project picks one layer per axis (for example a runtime, a UI library and a role). A later layer may tighten an earlier one. It may loosen one only with a written reason.
- **Upgrades are decided.** When a linter gains a rule, the kit's tests fail until that rule is on or off with a reason.
- **Experimental layers.** A layer for a framework that is still in preview is marked experimental until the framework has a stable release.

## Kits

| Kit | Axes and layers | Atlas |
| --- | --- | --- |
| Go | Role: service, library, CLI. Topics: SQL, deterministic code. | [go-lint](atlases/go-lint/README.md) |
| TypeScript | Runtime: Node, Bun, Workers, browser, Expo (React Native), NitroUI (experimental). UI: React, Vue, Svelte, Effect UI (experimental). Site framework: Astro. Role: service, web app, mobile app, library, CLI. Style: Effect. | not started |
| SQL | Dialect: PostgreSQL, MySQL, SQLite. Kind: migrations, queries. | not started |
| Rust, Python, Swift, Kotlin | Set by each atlas. | not started |

SQL appears twice: as its own kit for migration and query files, and as a topic layer inside each language kit for how code uses a database.

## Beyond linting

- One check entrypoint per project, and git hooks that run it.
- An agent guard: a hook that blocks destructive or unreviewed commands before they run.
- Skills and reviewer agents.
- CI workflows, and checks on the workflows themselves.
- Kit sync: install a kit into a project and detect drift from it.
- Validation: rules the compiler or a linter can check, in Go and in TypeScript.
- Atlases and kits for containers, Kubernetes, serverless and workers, cloud SDKs and data stores.
- Command-line tools worth installing, for macOS and Ubuntu.
- Project structure: monorepo and polyrepo layouts, and a wiki.

## Order

1. Go kit: decisions for all 115 golangci-lint linters, the layers base, service, library and CLI, rendered configurations, fixtures and CI.
2. Check entrypoint and git hooks.
3. Agent guard.
4. Go custom analyzers and the SQL topic layer.
5. TypeScript atlas.
6. TypeScript kit: base, Node, Workers, React and Effect first; then Expo, Astro, Vue and Svelte; then the experimental layers.
7. SQL atlas and kit.
8. Kit sync.
9. The next languages.

## Status

| Item | State |
| --- | --- |
| [Go lint atlas](atlases/go-lint/README.md) | done |
| Go kit | next |
