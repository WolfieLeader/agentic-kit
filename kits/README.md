# Kits

A kit is what an agent needs to write one language well, and what a person needs to trust the result: the rules, the stack, and the proof that both hold. An [atlas](../atlases/README.md) records what public projects do. A kit decides, and cites the atlas.

| Kit | State |
| --- | --- |
| [Go](go/README.md) | linters, stack, profiles, fixtures, sync, check (test lanes, leaks, layout, dead code), audit (release age), fix, hooks and a route template |
| [Docker](docker/README.md) | hadolint, ShellCheck and BuildKit decisions, own Dockerfile and Compose checks, fixtures, templates, check and audit (image scan) |
| [Kubernetes](kubernetes/README.md) | kubeconform, kube-linter, Pod Security Standards, own checks, fixtures and check |
| [GitHub Actions](github-actions/README.md) | every zizmor audit and actionlint check decided, picks, fixtures, check and audit |
| [Terraform](terraform/README.md) | every TFLint rule decided (4 rulesets), the kit's own checks, fixtures, sync, check (fmt, TFLint, validate) and audit (init) |
| [TypeScript](typescript/README.md) | base, Node, Workers, Effect, React and TanStack Start layers; plain, service, library, CLI and web app; rules, picks, sync, check and fix |
| [HTML and CSS](html-css/README.md) | stylelint, use-baseline and html-validate decided; base, Tailwind 4 and logical layers; Baseline target; fixtures, sync, check and fix |
| [SQL](sql/README.md) | squawk decisions, goose and Drizzle checks, derived goose files, database test templates |

## Where the code is

Each kit's folder holds its decisions and the Go code of its steps. [`cmd/kit`](cmd/kit) is the one command that runs them: it reads `agentic-kit.yaml`, runs the steps of each kit the project uses, and holds the git hooks and the steps that read the whole repository (secrets, spelling, links, Markdown, shell, Makefiles, Protocol Buffers, sqlc, lockfiles). [`internal/step`](internal/step) holds what the steps share.

## What every kit holds

1. **An atlas.** No kit is written before its atlas.
2. **Decisions.** Every rule of every linter is on or off, with a one-sentence reason. Nothing is left at a default.
3. **A stack.** One pick per job. What the pick replaces is banned, and the ban's message names the pick.
4. **Layers.** Small sets of rules that a project combines, such as a role or a runtime.
5. **Fixtures.** Code that must be flagged and code that must pass, for every rule that is on and every pick.
6. **Security checks.** Static analysis of the project's own code (SAST) and a scan of its dependencies for known vulnerabilities (SCA).
7. **The same commands** in every language: check, check everything, fix.

## How a kit decides

- **Newest release only.** A kit targets the newest stable release of its language and tools, and uses everything that release has. It does not support older ones.
- **A rule is on when it is nearly always right.** What it reports is a bug, a security hole, a leak, unfinished work, or a break of something the kit's tools rely on. A rule that is often wrong teaches people and agents to suppress it, and suppressions get copied. A kit may also hold code to the current form of its language and limit how hard a function is to follow; it names the rules that do, and no other rule of either kind is on.
- **The fix a message names is right wherever the rule fires.** An agent applies the message literally. Before a rule goes on, apply its fix to real findings in public code: if the fix breaks a contract, fails a test, truncates data or hides a file, the rule is off or its message names the case. A rule that fires on what the types or the code already guarantee, or on a documented contract, is off.
- **Limits at the tool's default or looser.** A limit on how hard a function is to follow runs at the tool's default, outside tests, and a kit keeps one such limit. A limit set at "readable" turns linear code into fragments.
- **Scope to what the project owns.** A rule about enums or types covers the project's own: nobody can add a member to another package's enum. A rule whose risk ends with the test, such as a context or a response body, is off in tests. Spelling is checked in prose, never in code or test data.
- **A tool runs a decided set.** A tool the project has not configured runs with the kit's settings, never with every rule at every level.
- **The same bar both ways.** Projects' configurations are a fact a reason can cite. A rule that more surveyed configurations turn off than run needs a measured catch to stay on.
- **Formatting belongs to the formatter.** Layout and naming taste are not lint rules.
- **One owner per finding.** When two rules report the same findings, one is on. Two rules that overlap only in part both stay, each reporting what the other misses, unless most of one's findings are also the other's: then one is on.
- **One library per job.** An agent with two ways to do something uses both. The kit picks one, bans the rest, and says what to use in the message.
- **A choice where the project decides.** When the pick depends on what a project runs, such as its database server, the kit offers a choice. The project takes one, and what the other uses is banned: it has both only where a written exception says so.
- **Every message says what to do instead.**
- **A reason is a fact.** It names what goes wrong, what was observed with the pinned tool, or what surveyed projects say. The reasons are written down next to the rule, and a rule without one does not load.
- **An upgrade is decided.** When a linter gains a rule, the kit's tests fail until that rule is on or off with a reason.
- **A project differs in one reviewed place.** Its role, its choices, its own bans and its exceptions are in one file, and every exception names what it lifts and why. A project adds rules freely; it takes one away only by an exception. The same file names what is not linted (generated files) and what must be (the project's build tags), and a check fails for a file that is left out of the linter's run and not named there. The linter configuration is rendered from that file and never edited, and a check fails when the two disagree, or when a comment in the code suppresses what only that file may lift. An exception that lifts a whole rule is refused.

## When a rule is wrong or missing

- A rule fires on correct code: add the code to the fixtures that must pass, and change the rule until the tests pass. Do not suppress it.
- A mistake gets past the kit twice: add a check, on the strongest layer that can hold it: a type, then a linter setting or a ban, then a custom rule, then a test, then prose.
- A check costs more than the mistakes it stops: turn it off, with the reason.
