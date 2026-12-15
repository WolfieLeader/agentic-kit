# Go kit

Targets Go 1.27 (`go1.27.5`) and golangci-lint v2.16.0, and nothing older.

| File | What it is |
| --- | --- |
| [LINTERS.md](LINTERS.md) | Every linter of golangci-lint, on or off, with the reason and its adoption in the atlas. Generated. |
| [STACK.md](STACK.md) | The stack: one pick per job, what it replaces, and why. Generated. |
| `profiles/` | One complete golangci-lint configuration per role: `service`, `library`, `cli`. Generated. |
| `decisions.yaml` | The source of the linter decisions. |
| `picks.yaml` | The source of the stack. |
| `checks.yaml` | Every check inside the linters that have their own (govet, staticcheck, gocritic, gosec, modernize, testifylint, revive), on or off with the reason. |
| `settings.yaml` | Linter settings shared by every profile. |
| `testdata/fixtures/` | A Go module the profiles are tested on: code that must be flagged, and code that must pass. |
| `analyzers/` | `kit-vet`: custom `go/analysis` passes and upstream `x/tools` checks omitted from `golangci-lint`. |
| `templates/` | Code a project copies, proved by its own tests. `routes`: a service's test that fails when the routes it serves differ from a list a person reviewed. |
| [`cmd/kit`](../../cmd/kit) | At the top of the repository, shared by every kit. `kit sync` renders a project's `.golangci.yml` from its `agentic-kit.yaml`. `kit check` runs every offline check of the project, `kit audit` the checks that ask the network, `kit fix` applies safe mechanical fixes, `kit hooks` writes hardened git hooks, and `kit verify-binary` checks compiled Go binaries. |

The repository is one Go module, and its own `agentic-kit.yaml` and `.golangci.yml` sit at its top: the kit's code is a project of the kit.

## What the profiles enforce

- **Every linter is on or off, with a reason.** A linter is on when its findings are bugs and nearly always right, and no other linter already reports them. Two written exceptions report no bug. One holds code to the current form of the language: modernize, staticcheck's simplifications and six of its quick fixes; nothing else that only asks for another spelling is on. The other limits how hard a function is to follow: gocognit, at its default of 30, and no other limit.
- **The stack**: the standard library first (`errors`, `slices`, `log/slog`, `uuid`, `encoding/json/v2`, `net/http` routing), then one library per job (pgx with sqlc, goose, connect, franz-go, valkey-go, testify for assertions, go.uber.org/mock for mocks, goleak for goroutine leaks). The alternatives are banned, and the message names the pick.
- **Choices**: where the pick depends on what the project runs, the project chooses. A project on a Redis server takes go-redis instead of valkey-go. It gets one of the two and the other is banned: it has both only where a written exception says so.
- **Calls**: no `panic` outside `_test.go` files, no `os.Exit` outside `main`, no root context outside `main` and tests, no process-wide logger or HTTP client, no `time.Sleep` in tests.
- **Security**: gosec for the code (SAST) and gitleaks for secrets in `kit check`; govulncheck for the dependencies (SCA) in `kit audit`.
- **Suppressions**: a `//nolint` names its linter, gives a reason and covers one line: it stands at the end of the line it is for, with nothing right under it. It may not name `depguard`, `forbidigo` or `nolintlint`: an exception to a pick is written in the project file. Linter-specific bypass comments (`//exhaustive:ignore`, `//revive:disable`), `//go:debug` directives and line directives (`//line`, `/*line`) are refused.
- **Errors nobody can act on**: errcheck is told which calls those are (`Close` on an `io.ReadCloser` such as a response body, `Rollback` after `Commit`, a write to an `http.ResponseWriter`), each with its reason in `settings.yaml`. Any other dropped error is written `_ = f()` with a `//nolint:errcheck` and the reason.
- **Go 1.27** in `go.mod`.

The roles differ in a few rules: a command may print and may use the local time zone; a library's doc comments are checked.

## Use the kit in a project

1. Add the command to the project's module as a tool. `go.mod` pins the version of the kit.

   ```sh
   go get -tool github.com/WolfieLeader/agentic-kit/cmd/kit@latest
   ```

2. Write `agentic-kit.yaml` next to `go.mod`. Only `role` is required.

   ```yaml
   go:
     role: service # service, library or cli
     choose: [redis] # a choice from STACK.md, instead of a default pick
     build-tags: [integration] # the project's own build tags; the files behind them are linted
     generated: ['^internal/pb/.*\.pb\.go$'] # the files a generator writes, and nothing else
     adopted: 3d3c42e5aac5ba805825da76410c181273ba90b1 # for code from before the kit: only lines changed after this commit are reported
     bans: # imports the project bans on top of the kit's picks
       - import: github.com/aws/aws-sdk-go-v2/service/s3
         use: internal/blob
         why: One package owns the bucket's names and its retries.
     exceptions: # where the project differs from the kit, each with its reason
       - import: google.golang.org/grpc
         path: ^internal/vendorsdk/
         why: The vendor's client takes grpc dial options.
       - pick: panic
         path: ^internal/must/
         why: Must is called with constants at start-up.
       - linter: gosec
         text: ^G501
         path: ^internal/checksum/
         why: The checksum is not a security measure.
     layout: # where packages sit, and which slices import each other
       folders: [., cmd/*, internal/store, internal/features/*]
       slices: [internal/features/*]
       edges:
         - from: internal/features/orders
           to: internal/features/users
           why: An order shows its buyer's name.
     skips: # the tests that may skip, each with its reason
       - test: ^TestOnline$
         why: It asks a service that only the nightly job reaches.
     unreachable: # the functions deadcode reports that the project keeps
       - func: ^example\.com/app/internal/plugin\.Register$
         why: The plugin host calls it by name.
     new-releases: # releases kit audit takes before they are seven days old
       - module: golang.org/x/net
         version: v0.50.1
         published: 2026-12-10T09:00:00Z # as kit audit prints it
         why: It fixes a vulnerability the service is exposed to.
     test-timeout: # in place of two minutes for each test binary
       duration: 5m
       why: The parser's tests replay every recorded file.
   ```

3. Run `go tool kit sync`. It writes `.golangci.yml`, which golangci-lint finds on its own. Commit both files.
4. Run `go tool kit hooks` once in each clone. It writes three git hooks: `pre-commit` (`kit check -fast`), `commit-msg` (refuses commits on `main`/`master`, enforces Conventional Commits and accepts `fixup!`, `squash!` and `amend!` subjects on top of one, ignores the diff `git commit -v` adds, blocks AI attribution trailers, and checks each `Finding:` trailer against the list of finding classes), and `pre-push` (refuses pushes to `main`/`master` and pushes of commits `HEAD` does not hold, requires a clean tracked tree, refuses [private names](../../harness/README.md#private-names-before-a-push), runs `kit check`).
5. Run `go tool kit verify-binary <path>` in release workflows to verify Go `1.27.x`, `CGO_ENABLED=0`, `-trimpath`, no `-race`, and clean VCS state via `debug/buildinfo`.
6. Run `go tool kit check` in CI, in the folder of `go.mod`, with the [tools](../../tools/README.md) installed and the whole history fetched (`fetch-depth: 0` in `actions/checkout`), which the secret scan reads.

### Learning from findings

A commit that fixes a review finding names the kind of mistake in a trailer, in the last paragraph of its message:

```text
fix(api): bound the export query

The export read every row of the table.

Finding: unbounded-scan
```

The class comes from a closed list, so a count means something: `go tool kit findings -classes` prints the 43 shared classes with their meanings, and a project adds its own under `findings:` in `agentic-kit.yaml` (`layout-shift: The page moves while it loads.`). The `commit-msg` hook refuses a class that is not on the list, and a trailer outside the last paragraph, where git would not read it.

`go tool kit findings` counts the classes in the history, most repeated first. A class named twice is a mistake the checks let through twice: add a check that stops it, or extend the one that missed it, on the strongest layer that holds it (a type, a lint rule, a test).

### One command for every check

`kit check` runs the steps below one after the other and reports every one, so whoever fixes one failure sees the others too. A step with nothing to read is skipped and says so. Pass `-quiet` to print only the steps that fail (a passing run prints nothing). The fast run (`-fast`) is the steps that only read files: none of the project's code runs, and no service is asked. `kit fix` syncs `.golangci.yml` and runs safe offline formatters and auto-fixers (`golangci-lint run --fix` and `shfmt -w`).

| Step | What fails it | Fast |
| --- | --- | --- |
| `kit sync` | What `kit sync -check` catches, listed further down. | yes |
| `modules` | A `go.mod` in the repository, other than the project's, with no `agentic-kit.yaml` next to it and no `testdata` folder above it. `./...` stops at a folder with a `go.mod` of its own, so no Go step reads that module: it is a project with its own `kit check`, or test data. | yes |
| `golangci-lint` | A finding, or a golangci-lint that is not the release the kit pins. It waits for another golangci-lint that is running, such as an editor's. | yes |
| `kit-vet` | A finding from the custom Go analyzers and upstream `x/tools` passes (`scannererr`, `sqlrowserr`, `timeequal`, `txscope`, `boundedio`, `httpclienttimeout`, `jsonduration`, `jsonv2omitempty`, `mainrootctx`, `pgxrowsaffected`, `secretequal`, `shutdown`, `slogsafe`, `testclock`, `connstream`, `franzgo`, `protojson`, `telemetrykeys`, `unfailabletest`, `wirealloc`). It runs the project's `go.mod` tool, or else the `kit-vet` on `PATH`, and fails when there is neither (`go get -tool github.com/WolfieLeader/agentic-kit/kits/go/analyzers/cmd/kit-vet`). It reads the files behind the project's `build-tags`, as golangci-lint does. | yes |
| `test files` | A test file behind the `integration` or `e2e` tag that is not named `*_integration_test.go` or `*_e2e_test.go`, a file named so without the tag, or a build line that is true with neither tag set (`integration \|\| linux`), so the unit lane builds it too: kit-vet's `testclock` reads the lane from the tag or the name, so the two agree. A package that starts a goroutine (a `go` statement, or a `Go` method that takes one function, as `sync.WaitGroup` and `errgroup.Group` have) with no `goleak.VerifyTestMain` in a test file the unit lane builds. A testcontainers image that is not a string pinned by digest (`name:tag@sha256:…`), in a `ContainerRequest`'s `Image`, `testcontainers.WithImage`, or the `Run` of `testcontainers` or a module, read with the project's `build-tags`. A file of the repository, outside `testdata`, that turns Ryuk off: `TESTCONTAINERS_RYUK_DISABLED` set to `true`, or `ryuk.disabled` set to `1`, `true`, `yes` or `on`, the values testcontainers-go v0.45.0 obeys. | yes |
| `architecture` | When `agentic-kit.yaml` declares a `layout`: a package in no folder of `folders`, a package with code and no `doc.go`, a package of one slice that imports another slice with no edge in `edges`, and an edge no import uses. It reads the packages and imports `go list` reports with the project's `build-tags`, tests included. | yes |
| `deadcode` | A function no main package and no test reaches, as `deadcode -test` reports it with the project's `build-tags` (generated files left out), unless `unreachable` keeps it with the reason; or an `unreachable` entry that keeps nothing. Skipped for a library, whose exported functions are for other modules. It runs the project's `go.mod` tool, or else the `deadcode` on `PATH`, and fails when there is neither (`go get -tool golang.org/x/tools/cmd/deadcode@v0.54.0`). | |
| `gitleaks` | A secret: in what is staged (fast), or in any commit `HEAD` holds, a removed one and a merge's own lines included. `.gitattributes` cannot hide a file from it, and a scan that git stopped early fails. Other branches are left to their own runs, so the answer does not depend on which branches a clone has; the `pre-push` hook refuses to push them from here. | yes |
| `typos` | A misspelled word, in any file, the ones whose name begins with a dot included. Its settings come from the top of the repository alone (`typos.toml`, `_typos.toml`, `.typos.toml`, or a `Cargo.toml` or `pyproject.toml` with a typos section): one in a folder below or above is not read. | yes |
| `lychee` | A broken local Markdown link or heading anchor (runs offline), in any Markdown file, one with `[`, `]`, `*` or `?` in its path included. Its settings come from `lychee.toml` at the top of the repository alone, not from `package.json`, `pyproject.toml` or `Cargo.toml`. | yes |
| `rumdl` | A Markdown lint issue, or a warning about its settings such as an unknown rule (runs when the repository has `.rumdl.toml` or `rumdl.toml`). | yes |
| `skills` | A `SKILL.md` under a `skills/` folder that breaks the [Agent Skills specification](https://agentskills.io/specification) (name and folder, a description of at most 1,024 characters without `<` or `>`, compatibility of at most 500, the six fields and their types), a duplicate skill name, or an empty body. Under `.claude/skills/` or in a plugin, where a `SKILL.md` at the plugin's root is the plugin's skill, Claude Code's fields are read too, each with its type (a boolean is `true` or `false`, or `yes`, `no`, `on`, `off`, `1` or `0` in any letter case); a misspelled field fails, since Claude Code ignores it silently, as does a description and `when_to_use` past the 1,536 characters the skill listing keeps. A skill fails on what runs out of sight: a command Claude Code runs as it loads the skill (`` !`cmd` `` after any white space JavaScript knows, no-break and ideographic spaces included, or a ` ```! ` block anywhere in a line, anywhere in the file, frontmatter included), which runs with no permission prompt when the permission rules or the skill's `allowed-tools` allow it, and which `PreToolUse` hooks do not see, only `PreSkillShellCommand` hooks; `hooks` in its frontmatter; and an `allowed-tools` grant that lets it run, without a prompt, anything but code the repository holds and a reviewer read, plus a few reviewed commands. A `Bash` or `Monitor` grant passes only as one of four kinds, as written: a script the skill holds, with any arguments, named through `${CLAUDE_SKILL_DIR}` or, in a plugin, `${CLAUDE_PLUGIN_ROOT}`, which Claude Code fills in in the rule (`Bash("${CLAUDE_SKILL_DIR}/scripts/render.sh" *)`), by a path with no `.` or `..` part that leads, through every link on the way as the shell follows them, to a text file the repository lists, outside `node_modules`, `.venv`, `vendor` and the like; an exact repository task with no option or variable: `npm run <script>`, `pnpm run <script>`, `npm test`, `pnpm test`, `bun test`, `make <target>…`, `just <recipe>…`, `go test`, `go build` or `go vet` on packages under `.`, or `cargo test`, `build`, `check` or `clippy`; a read-only command, `find` or an exec wrapper by its name, then `*` (`Bash(ls *)`, `Bash(find *)`), since by its path a command skips Claude Code's checks of the paths it reads, and an exact rule approves what a wrapper runs; or `git status`, `git ls-files`, `git add` or `git commit`, past `--no-pager` or `-P`, then an optional `*`. Everything else fails, with the way out: put the command in a script in the skill's folder and grant `Bash(${CLAUDE_SKILL_DIR}/scripts/<name>.sh *)`. That includes `Bash`, `Monitor` (which runs commands under Bash's rules), `Bash(*)`, every interpreter, runner, wrapper and writer, exact or not (`Bash(python3)`, since Claude Code matches a command without its here-document, and `Bash(npx eslint .)`), a variable before the command (`Bash(NODE_OPTIONS=* npm run lint)`), `Bash(npm run lint *)` (`--node-options` runs code), `Bash(git log *)` (`--output` writes a file), `Bash(yarn run lint)` and `Bash(bun run build)` (with no script of the name they run a dependency's program or a system command), `Bash(./scripts/check.sh *)` (a `cd` before it makes it name another file), and `${CLAUDE_PROJECT_DIR}`, the folder the session started in. A `PowerShell` grant fails whatever it names, since Claude Code fills in a skill's folder in Bash rules only. A command file (`.claude/commands/`, or a plugin's `commands/`) fails on the same three, and so do the files and inline commands a plugin's `.claude-plugin/plugin.json` points at; a skill folder in `.claude/skills/` that is also a plugin fails on its hooks and language servers, which start commands with no approval of their own. A subagent in `.claude/agents/` fails on `hooks`, a `permissionMode` other than `default`, `manual` and `dontAsk`, which grants it more than the session it runs in, and an MCP server defined in it, which starts its command with no approval of its own; a file there without frontmatter is documentation, which Claude Code does not load. Frontmatter is read as Claude Code reads it: only when `---` starts the file, after a byte order mark at most, and up to the next `---`, even one inside a line; a `---` in a frontmatter value fails, since Claude Code takes what follows it for the body. Names match in any letter case, as macOS and Windows open them: `.Claude/Skills/x/skill.md` is a skill. A link, or a file in a linked folder, is checked under the names agents load it by, and fails if it points outside the repository or at a folder that holds it. A name agents read that goes into a submodule or a repository of its own fails, checked out or not, and so does a link that points at a file git ignores or a folder none of whose files git lists, since no check reads what agents read there; ignored files in a folder git lists other files of, and a worktree of the repository itself, as `claude --worktree` makes in `.claude/worktrees/`, are left alone. | yes |
| `skill mirror` | A skill in `.claude/skills` and not in `.agents/skills`, or the other way round, a copy that differs, or a link to nothing, in a folder that has both ([harness](../../harness/README.md#codex-skills)). | yes |
| `eval results` | An eval result under `evals/results/` that is malformed, misses an arm or a trial, carries a verdict its arms do not give, cites an answer its `.answers.json` does not hold or that does not hash to its name, or whose positive control did not separate the arms. The date and the case-set digest are left to `kit eval verify`, so the step gives the same answer every day. [evals/README.md](../../evals/README.md) explains the evals. | yes |
| `hidden text` | An invisible character in a file agents read as instructions: a control or format character (zero-width, bidirectional and tag characters among them), a line or paragraph separator, a variation selector, a private-use character, a character Unicode draws as nothing (such as a Hangul filler), a carriage return inside a line, a NUL, or a byte that is not UTF-8. The files are `AGENTS.md`, `CLAUDE.md`, `CLAUDE.local.md`, `GEMINI.md`, `.cursorrules` and `.github/copilot-instructions.md` in any folder, `.github/instructions/**/*.instructions.md`, everything under `.claude/`, `.agents/` and `.cursor/`, every file of a skill, a plugin's manifest, commands, subagents, root `SKILL.md` and the files its manifest points at, the scripts a skill's `allowed-tools` lets it run, and what `CLAUDE.md`, `CLAUDE.local.md`, `AGENTS.md` and `GEMINI.md` import with `@path` outside code spans and fenced blocks, from the folder of each name the file is read by, with the imports' imports, four hops deep for Claude Code and five for Gemini CLI. Names match in any letter case. The strings of a plugin manifest are read decoded too, since JSON escapes spell invisible characters in ASCII. A link there, or a file in a linked folder, is read where it points, once, and fails if that is outside the repository; submodules, repositories of their own and ignored files fail as in the `skills` step, and so does an import into a submodule. What text needs passes: a byte order mark at the start, a joiner between letters of a script other than Latin, marks, or the symbols, modifiers and selectors of an emoji, one emoji or text selector after a visible character other than ASCII or in a keycap (`0`–`9`, `#`, `*`), the Arabic and Syriac signs that span the digits after them, and the flags of England, Scotland and Wales. Pictures, fonts, sound, video and archives, by their extension, are not read unless a skill runs one; every other file is, a NUL in it too, since an agent told to read a file reads its text whatever git takes it for. | yes |
| `actionlint`, `zizmor`, `github actions` | A finding of the [GitHub Actions kit](../github-actions/README.md) in a workflow, a composite action (`.github/actions/**/action.y*ml`) or `.github/dependabot.y*ml`: every zizmor audit and actionlint check is decided there, with the kit's own checks (a timeout on every job, Renovate in place of Dependabot, no settings file of either tool). An inline `# zizmor: ignore` fails; exceptions go in the `github-actions` section of `agentic-kit.yaml`. actionlint checks the scripts of the workflows with shellcheck, and fails when shellcheck is not installed. | yes |
| `shellcheck`, `shfmt` | A bug or the wrong layout in a shell script: a file with a shell extension (`.sh`, `.bash`, `.dash`, `.ksh`, `.mksh`, `.bats`, `.zsh`, `.envrc`), or with no other extension and a first line that names a shell at any path or through `env`, names that begin with a dot included. shellcheck also reads the `bash` and `sh` `run:` scripts of composite actions the way actionlint reads a workflow's, and reports each finding at its line of `action.yml`. It runs with `--norc`, so no `.shellcheckrc` or `.editorconfig` turns it off: accept a finding where it is, in a script or a run step, with a `# shellcheck disable=` comment that names the codes and why. shellcheck reads no zsh, so a zsh script gets shfmt alone. | yes |
| `hadolint` | A `Dockerfile`, `Containerfile`, `Dockerfile.<name>`, `Dockerfile-<name>` or `<name>.Dockerfile` (in any letter case) that breaks a rule of any level, style included. Its settings come from `.hadolint.yaml` or `.hadolint.yml` at the top of the repository alone, never the user's; they may not set `no-fail` or a format, and settings hadolint cannot parse fail the step. | yes |
| `checkmake` | A `Makefile`, `makefile`, `GNUmakefile`, `.mk` or `.make` file that breaks a rule. Its settings come from `checkmake.ini` at the top of the repository alone, never the user's. | yes |
| `squawk` | An unsafe PostgreSQL migration in `migrations/*.sql` or `drizzle/*.sql`: a lock or rewrite, a missing timeout, or a change that breaks running code (a drop, a rename, a type change, a required column). It reads the migration as goose runs it: the Up section alone, inside a transaction unless the file says `-- +goose NO TRANSACTION`. Every squawk rule is decided: the 51 on by default, plus 19 that are off by default and change what existing clients see or may do (dropping an index, trigger or policy; disabling a trigger; changing policies, row-level security, grants, role, database, system, function, view, sequence or extension options; replica identity; generated expressions; composite types; detaching inheritance). Each needs a `squawk-ignore` comment with a reason, or an exclusion in `.squawk.toml`. squawk lints for the newest PostgreSQL, 19.0 (by itself it assumes 15.0, which leaves out the rules of newer releases); a project whose server is older names its release in `.squawk.toml` (`pg_version = "18.0"`). | yes |
| `migration history` | A change to a migration the default branch already has: one edited or removed (a database that ran it never sees the change), or a new one that sorts before the default branch's last in the same folder (goose refuses it). The default branch is `origin/HEAD`, or in a pull request's GitHub Actions run the branch `GITHUB_BASE_REF` names (`actions/checkout` sets no `origin/HEAD`); the comparison starts where this branch left it, by git blob hash. Without either the step is skipped (`git remote set-head origin --auto`); in CI, check out the whole history (`fetch-depth: 0`), or the step fails. | yes |
| `sqlc` | A query or rule error found offline by `sqlc vet --no-remote` when `sqlc.yaml`, `sqlc.yml` or `sqlc.json` exists. | yes |
| `buf` | A Protocol Buffers lint or formatting issue (`buf lint`, `buf format -d --exit-code`) when `buf.yaml` exists, or a `.proto` file in no module of a `buf.yaml`, which buf does not read. | yes |
| `go mod tidy` | `go mod tidy -diff` shows a change to `go.mod` or `go.sum`. | |
| `go generate` | Running the `//go:generate` lines changes a file that git does not ignore: what is committed is stale. The step runs the generators and leaves the new files in place. | |
| `go test` | A failing test, or a data race: the tests run with `-race -count=1 -shuffle=on -timeout=2m` (or the `test-timeout` the project names, with its reason), in the `Pacific/Chatham` time zone (12:45 or 13:45 ahead of UTC), so a test that takes local time for UTC fails on every machine, and a test that hangs fails after two minutes with what it was doing, not after go test's ten. Then every benchmark runs once (`-run=^$ -bench=. -benchtime=1x`), so a broken one fails. A package whose tests did not run also fails: its `TestMain` returned before calling `m.Run`, or it has test files and no test, example, fuzz target or benchmark ran, which `go test` reports as ok. So does a test that skipped, unless `skips` names it with the reason: a run that tested less still passes. Fuzz targets run their seed corpus, as `go test` runs them; new inputs come from a scheduled job, since `-fuzz` takes one target of one package and runs until `-fuzztime` ends, and `kit check` gives the same answer every run. | |

`kit audit` runs the checks that ask the network. Their answer changes when a database does, so they stay out of `kit check`, which gives the same answer on every run. Run it on a schedule and when a lockfile changes.

| Step | What fails it |
| --- | --- |
| `govulncheck` | A known vulnerability in code the project can reach, the files behind its `build-tags` included. It asks the Go vulnerability database. |
| `osv-scanner` | A known vulnerability in a dependency of a lockfile other than `go.mod` (`pnpm-lock.yaml`, `Cargo.lock`, `uv.lock` and the others osv-scanner reads), outside `testdata` folders. govulncheck owns Go. It asks the OSV database. |
| `zizmor online` | An impostor commit, a known-vulnerable action, a confusable ref or a version comment that names another release ([GitHub Actions kit](../github-actions/README.md)). It asks the GitHub API with `GH_TOKEN`, `GITHUB_TOKEN` or `gh auth token`, and fails without one. |
| `release age` | A module `go.mod` requires directly, or one that provides a `tool` of `go.mod`, whose version the Go module proxy says was published less than seven days ago; or a binary `tools/tools.tsv` pins whose GitHub release was (a HashiCorp, Helm or Node.js download is read as its GitHub release, a Go toolchain as its `golang.org/toolchain` module, and any other download fails). `new-releases` takes a young release with the reason. An entry whose `published` time is not the release's fails, and so does one that names no release `go.mod` requires or `tools.tsv` pins. An entry whose release has turned seven days old is a note, not a failure, so the daily audit does not turn red the day an exception ends; `kit sync` removes it. It asks the GitHub API with `GH_TOKEN`, `GITHUB_TOKEN` or `gh auth token`. A compromised release is usually found and pulled within days, and agents move to the newest version by default. Seven days is zizmor's default for a Dependabot cooldown, and the choice of 44 of the 53 surveyed repositories that set one ([recurring checks](../../atlases/github-actions/recurring-checks.md)). A module replaced with a folder is skipped; one replaced with another module is read as that module. |

The Go steps read the module, and are skipped in a folder with no `go.mod`. The others read every file of the git repository the module is in that git does not ignore, so a project in a folder of a larger repository checks that repository's workflows and scripts too.

No tool gets the environment variables that turn its checks off or narrow them: `GOFLAGS` (`-run=^$` runs no test), `SHELLCHECK_OPTS`, and every `GOLANGCI_*` (but `GOLANGCI_LINT_CACHE`, which only says where the cache is), `HADOLINT_*` and `ZIZMOR_*` variable. In a Go project the run does not start when `go env GOFLAGS` is not empty: the go command reads what `go env -w` wrote whenever the variable is empty, so remove it with `go env -u GOFLAGS`.

Each tool keeps its own way to accept a finding, in a file that is reviewed: `agentic-kit.yaml` for the linters, `.gitleaksignore` for a string that is not a secret, `typos.toml` for a word, `checkmake.ini`, `.hadolint.yaml`, the `github-actions` section of `agentic-kit.yaml`, `per-file-ignores` in `.rumdl.toml`, `lint.ignore_only` in `buf.yaml`. A real secret is revoked, not ignored.

A comment that turns a finding off inside a file is not accepted where the tool's configuration can hold the exception: gitleaks runs with `--ignore-gitleaks-allow` and hadolint with `--disable-ignore-pragma`, and an inline `# zizmor: ignore`, `<!-- rumdl-disable -->`, `<!-- markdownlint-disable -->`, `<!-- prettier-ignore -->` (rumdl reads it too) or `// buf:lint:ignore` fails its step, as does a Markdown comment that starts its directive on a later line or after any Unicode space, the way rumdl reads it. Every `# hadolint` comment fails: `--disable-ignore-pragma` still leaves `# hadolint shell=`, which turns every ShellCheck rule off. Where the configuration can only turn a rule off everywhere, the comment stays, but it names what it turns off and why: `# shellcheck disable=SC2086 # why` and `-- squawk-ignore ban-drop-column -- why`; every `disable=` in a shellcheck directive counts. A `squawk-ignore-file` comment, one without rules or a reason, or `squawk-disable-assume-in-transaction` fails: goose's `-- +goose NO TRANSACTION` says how a migration runs.

`kit hooks` replaces only a hook it wrote for this project. Any other one stays, and the message says what to add to it: a hook somebody else wrote, one that was changed by hand, or the hook of another project in the same repository (a hook serves one project). It writes into the folder git names, so worktrees and a `core.hooksPath` inside the repository work; a folder outside the repository is refused, because other repositories use it too.

The hooks check the files in the folder, not the commit. With changes that are not staged, or not committed before a push, what is checked is not exactly what leaves; only the secret scan reads the staged changes and the commits. CI checks the commit itself. The push hook runs the project's tests and generators, as CI does.

### A project with code of its own

Code written before the kit has findings, and fixing all of them first is not always possible. Set `adopted` to the commit at which the project took the kit, as the 40 characters `git rev-parse HEAD` prints: a branch or a short hash does not name one commit for good. golangci-lint then reports findings only in lines changed after that commit (its `new-from-rev`). Fix the rest in steps, and remove the key when `golangci-lint run --new-from-rev=` reports nothing.

Only golangci-lint's findings are held back. The other steps check the whole project from the first day.

Run golangci-lint by hand in the folder of `go.mod`. Run from a folder above, it reads a configuration there before the module's; `kit sync -check` does not look above the module.

### Bans, build tags and generated files

A project adds to the kit; it takes nothing away except by a written exception.

- **`bans`** are imports the project bans for itself. Each has an `import` (the package and everything under it, or with `$` that package only), a `use` and a `why`, and is reported with the message "use <use>. <why>", like a pick. A ban may not contradict the kit: one that names a path a pick already bans (with or without `$`), a path under or above one, or a path a pick keeps is refused. An `import` exception lifts a ban the same way it lifts a pick, which is how a package gets one owner, or a test-only library stays out of production code:

  ```yaml
  bans:
    - import: net/http/httptest
      use: a real server in a test file
      why: A test server does not belong in production code.
  exceptions:
    - import: net/http/httptest
      path: _test\.go$
      why: Tests start the test server.
  ```

- **`build-tags`** are the project's own tags, such as `integration`. golangci-lint runs with all of them set, so the files behind them are linted. `kit sync -check` reads every `//go:build` line (and `// +build` lines in a file without one) and fails when no run lints the file: the listed tags are set, a tag of the toolchain (a platform, `cgo`, a Go release, an architecture feature, an experiment) may be either, and any other tag is one nobody sets. So `integration || e2e` passes with one of the two listed, and `!integration` fails once `integration` is listed. Two tags are refused under `build-tags`: `ignore`, whose program goes in a package of its own, and `tools`, whose imports become `tool` directives in `go.mod`.
- **`generated`** are patterns over the paths of the files a generator writes. golangci-lint does not lint a file with the `// Code generated ... DO NOT EDIT.` line, so `kit sync -check` fails for a file that carries the line and matches no pattern, for a pattern that matches no such file, and for a pattern that also matches a file without the line.

### Exceptions

An exception names one thing, and lifts that and nothing else.

| Key | What it lifts |
| --- | --- |
| `import` | One banned import path, written the way [STACK.md](STACK.md) bans it: the package and everything under it, or with `$` that package only. The other paths of the same pick stay banned. |
| `pick` | A call ban, by its id in [STACK.md](STACK.md#calls). |
| `linter` | Findings of one linter, narrowed by a `text`, a `path` or both. |

`path` is a pattern over the file's path, relative to `go.mod`; without it the exception holds in every file. `text` is a pattern over the linter's message. `why` is required.

Refused:

- an exception that names nothing the kit reports: an import no pick bans, a pick that is not in the role's profile, a linter that is off;
- a `linter` exception without a `text` or a `path`, or with patterns that match everything, such as `.`;
- a `linter` exception for `depguard`, `forbidigo` or `nolintlint`.

The kit cannot tell a narrow pattern from one that happens to cover the whole project, such as `^(cmd|internal)/`. Whoever reviews `agentic-kit.yaml` reads the pattern and the reason.

The steps outside golangci-lint take their exceptions under keys of their own, each with a `why`: `skips` (a pattern over a test's name, such as `^TestStore/postgres$`), `unreachable` (a pattern over a function's package path, a dot and its name), `new-releases` (a module, or the GitHub repository of a tool, its exact version or tag, and `published`, so the exception ends when the version changes or the release turns seven days old, and `kit sync` and `kit fix` remove it then) and `test-timeout`. A pattern that matches everything is refused, and so is an entry that keeps nothing: an `unreachable` that matches no dead function, a `new-releases` version that is not required or pinned. A test listed under `skips` that runs is fine: `KIT_ONLINE` and the like decide at run time.

### What `kit sync -check` catches

- `.golangci.yml` was edited by hand.
- `agentic-kit.yaml` changed and `kit sync` was not run.
- The kit's version in `go.mod` changed and it renders something else. Run `kit sync` and review the difference.
- Another golangci-lint configuration is in the module. golangci-lint v2.16.0 reads `.golangci.json`, `.golangci.toml` and `.golangci.yaml` before `.golangci.yml` in the same folder, and a configuration in a folder below when it runs there. A folder with its own `go.mod` is another project and is left alone; the `modules` step of `kit check` makes sure it is one.
- A godoclint file (`.godoclint.yaml`, `.godoc-lint.yaml`, or either as `.yml` or `.json`) is in the module. godoclint v0.11.4 reads it in place of the settings golangci-lint hands it: next to `go.mod` for the whole module, in a folder below for that folder. golangci-lint's cache does not see the file, so a change to it shows only after `golangci-lint cache clean`.
- A file is not linted and `agentic-kit.yaml` does not say why: it carries the `Code generated` line and is not under `generated`, it sits behind a build tag that is not under `build-tags`, or built code imports a local package under a `_`, `.` or `testdata` folder that golangci-lint skips in `./...`.
- A `//nolint` comment goes around `agentic-kit.yaml`: it names `depguard`, `forbidigo` or `nolintlint`, every linter, or none. nolintlint accepts `//nolint:depguard // reason`, and golangci-lint has no setting that refuses it, so the check reads the code.
- A `//nolint` comment covers more than its line. golangci-lint v2.16.0 stretches a suppression over everything that begins on the line below the comment, in the comment's column: a function, an `if` or a `for` with its body, and above `package` the whole file. That also happens at the end of a line, when a closure begins right under the comment, or when gofmt aligns the comment of the next import, constant or field under it. The check reads the file the same way and refuses exactly those; put a blank line or a line without a comment between the two.
- A linter-specific bypass comment (`//exhaustive:ignore`, `//revive:disable` or `/*revive:disable*/`) that skips nolintlint, a `//go:debug` directive in code (which changes runtime defaults that `go.mod` forbids), or a line directive (`//line` or `/*line`) outside a generated file: golangci-lint v2.16.0 drops every finding that the directive places outside a `.go` file.

The check reports every problem it finds in one run. It reads what the go command builds: no `testdata` folder, and no file or folder whose name begins with `_` or a dot. It reads no suppression from a generated file or from a file that does not parse: golangci-lint takes none from them.

A finding on a comment line (godoclint, gocheckcompilerdirectives) has no `//nolint` form that covers that line only: a suppression inside the comment covers the declaration below it. Fix the comment, or write a `linter` exception with a `text` and a `path`.

`kit sync` does not overwrite a `.golangci.yml` it did not write.

### Without the command

golangci-lint reads one configuration file and has no `extends`, so a profile is complete. Run one against a module:

```sh
golangci-lint run --config <path to>/kits/go/profiles/service.golangci.yml ./...
golangci-lint fmt --config <path to>/kits/go/profiles/service.golangci.yml ./...
```

A profile holds the default picks and no exceptions. A profile and a synced configuration set `run.relative-path-mode: gomod`: the paths in findings and in exceptions are relative to the project's `go.mod`, wherever the configuration file is.

## Change the kit

1. Edit `decisions.yaml`, `checks.yaml`, `picks.yaml` or `settings.yaml`.
2. Run `go run ./cmd/render` in this folder. It writes the profiles, the two pages and the generated part of the fixtures.
3. Add a line to `testdata/fixtures/flagged/` that the change must report, ending in `// want <linter>`, and code to `testdata/fixtures/clean/` that it must accept.
4. Run `go test ./...`. Run `KIT_ONLINE=1 go test ./...` after changing a path in `picks.yaml`.

The tests prove that:

- every linter of the installed golangci-lint is decided, and the pinned versions are the installed ones;
- every check inside govet, staticcheck, gocritic, gosec, modernize, testifylint and revive is decided, and a profile runs the ones that are on and no other (for modernize, see Known limits);
- the generated files match their sources;
- each profile reports exactly the lines the fixtures mark, and nothing in `testdata/fixtures/clean/`;
- every linter that is on reports at least once, apart from the few listed in the test with the reason;
- every pick is broken by a fixture, every banned path is reported, and every path a pick keeps is accepted;
- a defect that two checks know is reported by one linter (`testdata/fixtures/flagged/owners.go`);
- a source file with a mistake does not load: a path banned twice or under another banned path, two picks with one message, settings for a linter that is off;
- every project a pick cites bans the same thing in the atlas;
- a `go.mod` on an older Go release is rejected, and so is one with an `exclude`, `godebug` or `ignore` directive;
- a choice and the pick it replaces each ban what the other keeps, or the kit does not load;
- a profile that takes a choice reports what the choice bans and accepts what it keeps, including the package the default bans, and reports everything else the default profile reports;
- an exception lifts exactly the findings it names: no other finding goes, and none is added;
- a project's own ban is reported with its message, an exception lifts it where the project says, and the kit's picks stay in force next to it;
- a file behind a build tag is linted once the project lists the tag, and not before;
- `kit sync -check` fails for a generated file the project does not list, a listed pattern that matches none or that matches a file without the line, a build tag nobody sets (in a `//go:build` or a `// +build` line, and one that only looks like a tag of the toolchain, such as `go1.99`), and a line that is false with the project's tags set; it reports all of these, the drift and the `//nolint` comments in one run;
- the kit's lists of platforms, experiments and release tags are those of the installed Go;
- a project file with a mistake is refused: an unknown key or role, a second YAML document, an exception without a reason, one that names nothing the kit reports, an import exception wider than its ban, a linter turned off, a ban that contradicts a pick, a build tag the toolchain sets, `ignore` or `tools` as a build tag, a pattern that names every file as generated;
- `kit sync -check` fails after a hand edit and after a change of the project file, and `kit sync` refuses a configuration it did not write, one that golangci-lint would read instead, whatever the case of its name, and a file godoclint would read instead;
- godoclint does read its own file, next to `go.mod` and in a folder below;
- `kit sync -check` fails for a `//nolint` comment that names a guarded linter, every linter or none, and for one that golangci-lint stretches past its line: above a function, a statement or the package clause, inside a doc comment, and at the end of a line when a closure or an aligned comment begins right under it;
- the installed golangci-lint does stretch a `//nolint` on a line of its own over the function below it, above `package` over the file, and one at the end of an import line over the next import when that has a comment too;
- the installed golangci-lint does read those other configurations first, and does let `//nolint:depguard` hide an import ban;
- the kit's own code passes the configuration synced from its `agentic-kit.yaml`;
- online: every path in `picks.yaml` is a module the Go module proxy knows, or a folder in the newest version of one.

## Import bans are exact

depguard matches a pattern as a string prefix: a ban on `github.com/pkg/errors` also bans `github.com/pkg/errorsx`, and a ban on `log` bans `log/slog`. The kit renders every banned path as two rules: the package itself (`path$`) and everything under it (`path/`). `testdata/fixtures/clean/imports.go` holds the paths that a prefix match would catch by accident.

depguard also tests an import against one rule only, the nearest before it in sorted order. With rules for both `a/b` and `a/b/c`, an import of `a/b/d` is tested against `a/b/c` and passes. A banned path under another banned path therefore does not load.

## One owner per finding

staticcheck, govet, gocritic, gosec and revive know some of the same defects. The profiles were run over the test data of golangci-lint, staticcheck, go-critic, the go vet analyzers and revive, and every pair of checks that reported the same line was compared. Where one check reported every line of the other, for the same defect, the other is off: `checks.yaml` names each one and its owner. Where two checks overlap only in part, both stay on, and `settings.yaml` lists the pairs.

Inside those linters every check is decided by name in `checks.yaml`, and a profile lists the checks that run: gocritic's `enabled-tags`, govet's `enable-all` and staticcheck's `all` would each bring in whatever the next release adds. A test asks the installed golangci-lint for the checks it has (its debug output, and the names `config verify` accepts) and fails when one is not decided.

## Known limits

- modernize takes only a list of the checks that do not run. A check a new release adds would run until the test above fails for it; for every other linter the profile lists what runs.
- The test reads the checks of gosec, modernize and testifylint from the list golangci-lint validates a configuration against, which its authors keep by hand. A check they leave out of it is not seen: for gosec and testifylint it cannot run, because the profile names what runs, and for modernize it would.
- Every listed build tag is set in the one run. Two files that are alternatives, one behind a tag and one behind its negation (`purego` and `!purego`) or behind two tags that exclude each other, cannot both be linted that way: the check refuses the first pair, and golangci-lint stops on the second with a type error. Such a project needs a run per set of tags, which the kit does not render yet.
- golangci-lint lints for the platform it runs on. A file for another one (`//go:build windows`, `name_windows.go`, `!cgo`) is linted only by a run with that `GOOS`, `GOARCH` or `CGO_ENABLED`; the check does not know which platforms a project's CI covers.
- A call ban sees names, not arguments: `time.LoadLocation("Local")` passes the ban on the local zone. So does a method reached through an embedded type, such as `Local` on a struct that embeds `time.Time`.
- musttag reports a struct without tags even when the type marshals itself (`MarshalJSON`, `MarshalJSONTo`, `MarshalText`, `MarshalYAML`). It skips such types only for the functions it knows by itself; for the ones a configuration names, here those of `encoding/json/v2` and `go.yaml.in/yaml/v4`, golangci-lint has no setting to say which interfaces excuse a type. Add the tags.
- gocheckcompilerdirectives v1.4.0 reports an unknown `//go:` directive only when something follows it: `//go:noinlin` alone passes.
- errcheck reports `defer f.Close()` on a file that was only read: it cannot tell that file from one that was written, where the error means lost data. Write `_ = f.Close()` with a `//nolint:errcheck` and the reason.
- musttag does not know `sigs.k8s.io/yaml`, the choice for types with JSON tags.
- rowserrcheck reports rows from pgx only in a package that imports `github.com/jackc/pgx/v5` itself. A package that reaches pgx through `pgxpool` alone is not checked.
- `a != b` on two `time.Time` values is not reported by `golangci-lint` alone (`staticcheck QF1009` knows `==` only, and `revive`'s `time-equal` is off for flaky type loading). [`kit-vet`](analyzers/README.md)'s `timeequal` reports it, and `kit check` fails without `kit-vet`.
- musttag v0.14.0 stops the whole run with an error on `json.Unmarshal(f())`, where `f` returns both arguments. The error names musttag; pass the two values as two arguments.
- A repository task a grant allows, such as `Bash(npm test)`, runs the `package.json`, `Makefile` or `justfile` of the folder the shell is in, which a `cd` before it moves, into a dependency's folder too.
- `Bash(git add *)` and `Bash(git commit *)` rely on the Bash tool opening no editor: Claude Code sets `GIT_EDITOR=true` for it, which its docs do not state. Were that to change, `git commit -e` or `git add -e` could open an editor that reads a here-document as its commands.

## Moving to a new golangci-lint or Go

Change the version in `decisions.yaml` and in the workflow, then run the tests. They fail on every linter that is new or gone until it is decided, and on every check inside a linter that is new or gone.
