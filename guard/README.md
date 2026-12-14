# Agent Guard (`agent-guard`)

A Go binary that checks a shell command before a coding agent runs it. It runs as a Claude Code `PreToolUse` and `PreSkillShellCommand` hook and as a Codex `PreToolUse` hook, and blocks commands that rewrite shared history, leak secrets, delete trees, run code from the network, change infrastructure, publish, reset databases, or switch the guard off. On Claude Code it also keeps the file tools out of secret files.

It parses commands with [`mvdan.cc/sh/v3`](https://pkg.go.dev/mvdan.cc/sh/v3) v3.15.0, its only dependency, and checks every command the shell would run.

## Install

```sh
go install github.com/WolfieLeader/agentic-kit/guard/cmd/agent-guard@latest
```

## Wire it in

### Claude Code

Put the hook in a settings file, such as `.claude/settings.json` or managed settings. A skill's injected commands (`` !`cmd` `` and ` ```! ` blocks) skip `PreToolUse` and run without the hooks in the skill's own frontmatter on its first load, so the guard has to be on `PreSkillShellCommand` too, from a settings file. Requires Claude Code v2.1.332 or later: `PreSkillShellCommand` needs v2.1.332 and `onFailure` needs v2.1.295.

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Bash|PowerShell|Read|Edit|Write|MultiEdit|NotebookEdit|Grep",
        "hooks": [
          { "type": "command", "command": "agent-guard", "args": [], "timeout": 10, "onFailure": "block" }
        ]
      }
    ],
    "PreSkillShellCommand": [
      {
        "matcher": "Bash|PowerShell",
        "hooks": [
          { "type": "command", "command": "agent-guard", "args": [], "timeout": 10, "onFailure": "block" }
        ]
      }
    ]
  }
}
```

- `"onFailure": "block"` blocks the command when the hook fails to start, crashes, or times out. Without it Claude Code runs the command. See [Block the action when a hook fails](https://code.claude.com/docs/en/hooks#block-the-action-when-a-hook-fails).
- `timeout` is in seconds; the default is 600. A check takes well under a second. See [Timeouts](https://code.claude.com/docs/en/hooks#timeouts).
- `"args": []` runs the binary in exec form, with no shell in between. See [PreSkillShellCommand](https://code.claude.com/docs/en/hooks#preskillshellcommand).
- A matcher of letters and `|` matches those tool names exactly. A `Bash` matcher also covers commands Claude starts with the Monitor tool. See [Matcher patterns](https://code.claude.com/docs/en/hooks#matcher-patterns).
- The file tools send the path in `tool_input.file_path` (`Read`, `Edit`, `Write`, `MultiEdit`) and `tool_input.path` (`Grep`), per [PreToolUse input](https://code.claude.com/docs/en/hooks#pretooluse-input), and `NotebookEdit` sends `tool_input.notebook_path` (Claude Code v2.1.346 tool schema). The guard reads all three on each of these tools.

### Codex

In `~/.codex/hooks.json` or a trusted project's `.codex/hooks.json`:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "^Bash$",
        "hooks": [
          { "type": "command", "command": "agent-guard", "timeout": 10, "onFailure": "block" }
        ]
      }
    ]
  }
}
```

Codex blocks a `PreToolUse` command when the hook exits 2 with a reason on stderr ([Codex hooks](https://developers.openai.com/codex/hooks)). Its documentation says a failed or timed-out hook lets the tool run; `onFailure` (`"continue"` by default, or `"block"`) is in the hook config schema in [`codex-rs/protocol/src/hooks.rs`](https://github.com/openai/codex/blob/rust-v0.177.4/codex-rs/protocol/src/hooks.rs#L164-L167) as of `rust-v0.177.4`. Set it, and check that your Codex version honors it.

### By hand

```sh
agent-guard --command 'git push --force origin feat/x'
# agent-guard [git]: git push --force overwrites remote history; use --force-with-lease
# exit 2
```

`--command` checks one command in the current directory.

## Fail-closed contract

- Exit 0 allows the command. Exit 2 blocks it, with one line on stderr: `agent-guard [<family>]: <reason>`.
- It never exits 1, which both agents treat as a non-blocking error.
- Exit 2 also covers bad JSON, an empty payload, a shell payload with no `tool_input.command`, a command it cannot parse, a word it needs but cannot read (such as `git "$SUB"` or `bash -c "$SCRIPT"`), and an internal error, which it recovers from.
- It reads the payload's `cwd` for relative paths, the current branch, and symlinks.
- A file tool payload with no path field, or a path that is not a string, is blocked; `Grep` without `path` searches `cwd` and is checked on its `glob`.
- Payloads for other tools, such as `WebFetch`, are allowed. A `PowerShell` payload is blocked: the guard reads POSIX shell only, so it cannot vouch for a PowerShell command. Leave `PowerShell` out of the matcher to let PowerShell run unchecked.

## How it reads a command

It walks every command in lists, pipelines, subshells, `{ }` groups, `if`, `while`, `for`, `case`, function bodies (checked where they are called, with their arguments; zsh's anonymous functions, and trap and hook functions such as `TRAPEXIT`, `precmd`, and `command_not_found_handler`, where they are declared), `$( )`, backticks, and process substitution. It re-parses the scripts given to `sh`, `bash`, `zsh`, `dash`, `ksh`, `csh`, `tcsh`, and the other shells with `-c`, on standard input, or as a file written earlier in the same command, also when that file is run directly, found on `PATH`, or read as a shell's startup file (`BASH_ENV`, `ENV`, `--rcfile`, `~/.bashrc`, `~/.profile`, or `.zshenv` and the other zsh files in `ZDOTDIR` or `~`), and the strings given to `eval`, `source`, `trap`, `alias`, and `watch`. Bash runs the `$( )` in an array subscript when it reads a variable as a number (`x='a[$(cmd)]'; (( x ))`, `[[ $x -eq 0 ]]`, `let`, `read`), and expands `PS4` on each line `set -x` traces, so those values are checked as code.

It sees through `env` (options and `VAR=value`), `command`, `builtin`, `exec`, `time`, `nice`, `nohup`, `setsid`, `sudo`, `doas`, `timeout`, `stdbuf`, `xargs`, `parallel`, `flock`, `script`, `arch`, `xcrun`, `noglob`, `nocorrect`, zsh's `=git`, `!`, `npx` (and `-c`), `pnpm dlx`, `uvx`, `corepack`, `npm exec`, `pnpm`, `yarn`, and `bun` `run` and `exec`, `yarn workspace`, `uv run` and `uv tool run`, `poetry`, `pipenv`, `pdm`, and `hatch` `run`, `bundle exec`, `python -m`, `aws-vault exec`, `doppler run`, `infisical run`, `mise exec`, `dotenv`, `dotenvx run`, `cross-env`, `direnv exec`, `nix-shell --run`, `nix develop -c`, `tmux` `new-session` and `send-keys`, `strace`, `ltrace`, `valgrind`, `gdb --args`, `taskset`, `chrt`, `fakeroot`, `unshare`, `systemd-run`, `sandbox-exec`, `chronic`, `su -c`, `runuser`, `sg`, `busybox`, `launchctl` `asuser`, `bsexec`, and `submit`, `hyperfine`, `watchexec`, zsh's `-`, and the remote command and `ProxyCommand`, `LocalCommand`, `RemoteCommand`, and `KnownHostsCommand` options of `ssh`, and through aliases and `hash -p` names set earlier in the command. A program it does not know whose operand is one it guards, as in `mytool git push --force`, has the rest of its words checked as a command, except programs that take words as data, such as `echo`, `man`, `which`, and `brew`. It tracks `cd`, `pushd`, `popd`, `CDPATH`, `git -C`, assignments, `git switch`, the repositories `git clone`, `git init`, and `gh repo clone` make, and the output of `echo`, `printf`, `cat`, `pwd`, `mktemp`, `command -v agent-guard`, and `git branch --show-current`, so `B=main; git push origin "$B"` is a push to `main`. In `a && b`, `b` sees what `a` did. After an `&&` or `||` list or an `if`, a value that differs between the paths becomes unknown; a path that ends in `exit` does not count, so `cd dir || exit` keeps `dir`.

Claude Code sources `~/.zshrc` or `~/.bashrc` and applies the aliases and functions they define to each command ([Bash tool behavior](https://code.claude.com/docs/en/tools-reference#bash-tool-behavior)). So the guard runs `$SHELL`, if it is zsh or bash, once per session as an interactive shell that lists them, and keeps the list in the user cache directory under `agent-guard/startup`, keyed by the payload's `session_id`. An alias is checked as the text it stands for and as the program of the same name, and a startup function as its body and as the program of the same name. `--command` lists them again on each run.

Quoted text is data: `git commit -m "never use --force"` and `echo 'rm -rf /'` are allowed. Commit and PR text is still read for AI attribution.

## What it blocks

The protected branches are `main` and `master`.

| Family | Blocks | Allows |
| --- | --- | --- |
| `git` | Pushes to a protected branch in any refspec form (`main`, `HEAD:main`, `:main`, `refs/heads/master`, `--delete main`, `@` or `HEAD` while on one), `--all`, `--mirror`, `--branches`, and `:` or glob refspecs. `--force` and `-f`, and `+ref` without a lease that covers it. `--no-verify` and prefixes of it, and `commit -n`. `-c` or `--config-env` and `GIT_CONFIG_COUNT`, `GIT_CONFIG_PARAMETERS`, or `GIT_CONFIG_KEY_n` that set `core.hooksPath`, `alias.*`, `credential.helper`, `commit.gpgSign`, `push.default`, `remote.*.push`, or includes, `git config` writes, renames, or removals of them, and `GIT_CONFIG_GLOBAL`, `GIT_CONFIG_SYSTEM`, `HOME`, or `XDG_CONFIG_HOME` set for git. Config and environment that run a program (`core.pager`, `core.sshCommand`, `core.fsmonitor`, `diff.external`, filters, `GIT_PAGER`, `GIT_SSH_COMMAND`, `EDITOR`, and the like), `rebase --exec`, `submodule foreach`, `bisect run`, and `filter-branch` filters are checked as commands. `update-ref` of a protected branch, `send-pack`, `http-push`, `checkout -B` or `switch -C` of a protected branch, `branch -m` or `-c` onto one, `rm -r` of the whole tree, and `checkout` or `restore` of the hook and settings files. `commit`, `merge`, `rebase`, `reset`, `cherry-pick`, and `revert` while the target repository, after `cd` or `-C`, is on a protected branch. `reset --hard`, `clean` without `-n`, `branch -D` or `-d --force`, `branch -f` of a protected branch, `stash drop` and `clear`, and `checkout`, `switch`, or `restore` that are forced or cover the whole tree (`.`, `:/`, `:(top)`, globs, `--pathspec-from-file`). `HUSKY=0`, `LEFTHOOK=0`, or `SKIP=…` on a command that runs hooks. A commit in a repository cloned in the same command whose branch it cannot read. | `restore --staged .`, `push -n`, `merge -n`, `rm --cached .env`, `config --get core.hooksPath`, `--force-with-lease`, `merge --ff-only`, `pull`, and `cherry-pick -n` on `main`, and the first commit on an unborn branch. |
| `attribution` | AI co-author trailers and "Generated with" lines naming an AI tool, in `git commit`, `merge`, and `tag` messages (`-m`, `-F` file, `-F -` from a heredoc or pipe, `--trailer`) and in `gh pr`, `gh issue`, and `gh api` text (`--body`, `--body-file`, `-f body=`, `-F body=@file`). A message it cannot read, such as `-m "$MSG"` or `--body-file -` from an unknown source. | Messages that mention a tool without crediting it, and human co-authors. |
| `github` | `gh pr merge` in every form, `gh pr review --approve`, `gh api` writes (any `-X` but `GET`, or fields without `-X GET`) except to comment and label endpoints, GraphQL mutations (also in a JSON `--input` body, past comments and escapes), `gh workflow run`, `enable`, and `disable`, `gh run rerun` and `delete`, `gh repo create`, `edit`, `delete`, `archive`, `unarchive`, `rename`, `transfer`, `deploy-key`, and `sync --force`, `gh issue delete` and `transfer`, `gh extension install` and `upgrade`, `gh ssh-key` and `gh gpg-key` `add` and `delete`, `gh secret` and `gh variable` `set` and `delete`, `gh release create`, `edit`, `delete`, and `upload`, `gh ruleset` except `list`, `view`, and `check`, and `gh alias set` and `import`. | Reads (`view`, `list`, `checks`, `diff`, `gh api` `GET`), `gh pr create`, comments, reviews that comment or request changes, and labels. |
| `secrets` | Secret files are `.env` and `.env.*`, `.dev.vars` and `.dev.vars.*` (but not `.example`, `.sample`, `.template`, or `.dist` copies), `*.pem`, `*.key`, `*.p12`, `*.pfx`, `*.p8`, `*.jks`, `*.keystore`, `*.tfvars`, `*.tfstate`, SSH private keys (`id_rsa`, `id_ed25519`, `id_ecdsa`, `id_dsa`, and `.ssh/id_*` but not `.pub`), `.npmrc`, `.pypirc`, `.netrc`, `.git-credentials`, `.pgpass`, `.vault-token`, `credentials.json`, `service-account*.json`, `kubeconfig`, `credentials.tfrc.json`, `application_default_credentials.json`, paths ending in `.aws/credentials`, `.docker/config.json`, `.kube/config`, or `.config/gh/hosts.yml`, anything under `.secrets/`, and `~/.gnupg`, `~/.password-store`, `~/.config/gcloud`, `~/.aws/sso`, and `~/.aws/cli`. Names and endings match case-insensitively after `./`, `../`, `~`, and `$HOME` resolve, and through symlinks. Blocked: the `Read`, `Edit`, `Write`, `MultiEdit`, `NotebookEdit`, and `Grep` tools on one, and a `Grep` glob such as `.env*`; any command that reads or edits one (`cat`, `less`, `head`, `tail`, `bat`, `sed -n`, `sed -i`, `awk`, `base64`, `xxd`, `grep`, a redirect, and the rest), including a quoted name in `python -c` or `node -e` code; `cp`, `mv`, `ln`, `install`, `rsync`, or `scp` to a name that is not a secret file's or to another host; recursive reads that reach one (`grep -r`, `rg -uu` or `--hidden`, ripgrep globs in order, `find -exec cat`, `tar`, `zip -r`, `7z a`, `cp -r`, `rsync`, `scp -r`, `aws s3 sync`) unless an exclude option skips it; `op read`, `inject`, `run`, and `item get`, `security find-*-password -w` or `-g`, `gh auth token`, `gh auth git-credential`, `git credential`, `git add` of a secret file or of a glob that matches one, `terraform state pull`, `kubectl config view --raw` or `--flatten`, and `kubectl get secret` with `-o` or `--template`. After `source` or `.` of a secret file: `env`, `printenv`, bare `set`, `export`, `declare`, and their `-p`; `echo`, `printf`, or zsh's `print` of a variable it cannot read, unless piped into a program that does not print its input as `cat`, `base64`, `tee`, or `sed` do; those programs on such a value (`cat <<< "$KEY"`); and, under `set -x` or `set -v` (also `sh -x` and `setopt xtrace`), any command or assignment whose words hold such a value. Sourcing a secret file under `set -x` or `set -v`, which prints its lines. Also `node --env-file=.env` code that reads `process.env`, `docker run --env-file .env … env`, and interpreter code on a heredoc that names a secret file in quotes. The reason says what to do instead: read a template such as `.env.example`, or ask the user. | Templates, `.pub` keys, `source .env` and `. .env`, `--env-file .env`, `-var-file`, `ssh -i`, and `ssh-add` (they load the file), `echo "$TOKEN" \| docker login --password-stdin` after `source .env`, `openssl -out` and `-keyout` and `mkcert` (they write keys), writing, listing, testing, or untracking secret files from the shell, `cp`, `mv`, or `ln` to another secret name (`cp .env .env.bak`, `ln -s ../.env .env`), `cp .env.example .env`, and `rg`, which skips dotfiles by default. |
| `rm` | Recursive `rm` or `rimraf` of `/`, `/*`, a top-level directory or one level below it (but not under `/tmp`), `~` or `$HOME` or a folder directly in it, the working directory or a parent of it (`.`, `..`, `../..`, `*`), `.git`, `.git/objects`, and `.git/refs`, as written or through a symlink; a recursive `rm` whose path or directory it cannot read; `find` with `-delete` or `-exec rm` on those, or on the working directory with no test that narrows it (`-type` and `-name '*'` do not); and `rsync --delete` into those. It follows `cd`, `pushd`, `popd`, and `CDPATH`. | Recursive `rm` of a subdirectory, `/tmp/…`, `~/.cache/…`, `.git/rebase-merge`, `$TMPDIR`, or a `mktemp` directory, `find . -name '*.tmp' -delete`, and `rsync --delete` into a subdirectory or another host. |
| `self-protection` | Writes through the `Edit`, `Write`, `MultiEdit`, and `NotebookEdit` tools, redirects, `rm`, `mv`, `cp`, `ln`, `tee`, `sed -i`, `perl -i`, `dd`, `chmod`, `install`, `curl -o`, `go build -o`, `go install`, and similar to `.git/hooks/`, `.git/config` and `config.worktree`, `~/.gitconfig`, `~/.config/git/config`, `/etc/gitconfig`, `.githooks/`, `.claude/settings*.json`, managed settings, `.codex/` hook config, the guard's own binary, also when found with `$(command -v agent-guard)`, and the guard's saved list of the shell's aliases and functions. | Reading those files, and copying other files into `.claude/`. |
| `remote-exec` | `curl`, `wget`, and similar piped into `sh`, `bash`, `zsh`, `python`, `node`, `perl`, `ruby`, and other interpreters, also as `/dev/stdin` or `/dev/fd/0` or into `-c` code that runs its input; `bash <(curl …)`, `bash < <(curl …)`, `sh <<< "$(curl …)"`, `sh -c "$(curl …)"`, `eval "$(curl …)"`, `source <(curl …)`, `base64 -d \| sh`, running a file downloaded earlier in the same command (`-o`, `-O`, `wget`'s default name, `--output-dir`), `deno run` or `uv run` of a URL, and PowerShell `iex (iwr …)` or `[scriptblock]::Create`. | Downloading to a file and reading it, and piping into `jq`, `wc`, or `-c` code that parses it. |
| `infra-change` | `terraform`, `tofu`, and `terragrunt` `apply`, `destroy`, `import`, `refresh`, `taint`, `state rm`, `mv`, and `push`, `workspace delete`, `force-unlock`, their `*-all` forms, and any `-auto-approve`; `kubectl` `apply`, `create`, `delete`, `patch`, `replace`, `scale`, `edit`, `set`, `drain`, `cordon`, `exec`, `rollout restart`, and similar; `helm` `install`, `upgrade`, `uninstall`, and `rollback`; `argocd app sync` and `delete`; `pulumi up`, `destroy`, and `refresh`; `cdk deploy`, `destroy`, and `bootstrap`; `sam deploy`, `delete`, and `sync`; `serverless` and `sls` `deploy`, `remove`, and `rollback`; `sst deploy` and `remove`; `helmfile apply`, `sync`, `destroy`, and `delete`; `aws cloudformation` writes, `aws s3 rm --recursive`, and `aws s3 rb`. | `plan`, `show`, `validate`, `get`, `describe`, `diff`, `logs`, `template`, `lint`, `pulumi preview`, `cdk synth`, `sam build`, `helmfile diff`, and `--dry-run` other than `false`. |
| `deploy-publish` | `npm` (and prefixes such as `npm publ`), `pnpm`, `yarn`, `bun`, `cargo` (also `cargo +nightly`), `poetry`, `changeset`, `lerna`, `deno`, and `jsr` `publish`, `yarn workspaces foreach … publish`, `twine upload`, `uv publish`, `gem push`, `semantic-release`, `mvn deploy`, `gradle publish…`, `dotnet nuget push`, `docker push`, `compose push`, and `--push`, `goreleaser release`, `wrangler deploy`, `fly deploy`, `firebase deploy`, `netlify deploy --prod`, and `vercel --prod`. | `--dry-run`, `npm pack`, `goreleaser --snapshot` and `--version`, `gradle publishToMavenLocal`, builds, and preview deploys. |
| `database-reset` | `dropdb`, `DROP DATABASE`, `DROP SCHEMA`, `DROP TABLE`, `DROP OWNED`, and `TRUNCATE`, outside SQL comments and string literals, through `psql`, `mysql`, `sqlite3`, `prisma db execute`, or `wrangler d1 execute --remote`; `rails` and `rake` `db:drop`, `db:reset`, `db:purge`, `db:schema:load`, `db:migrate:reset`, and `db:seed:replant`; `manage.py flush`, `reset_db`, and `sqlflush`; `knex migrate:rollback --all`; `sequelize db:drop`, `db:migrate:undo:all`, and `db:seed:undo:all`; `prisma migrate reset`, `prisma db push --force-reset`, `--accept-data-loss`, `supabase db reset --linked` or `--db-url`, `drizzle-kit push` and `drop` (and `push:*`), `goose down`, `down-to`, `reset`, and `redo`, `migrate drop` and `down`, `pg_restore --clean`, `mysqladmin drop`, and `redis-cli FLUSHALL` and `FLUSHDB`. | Queries (also `SELECT TRUNCATE(price, 2)`), `rails db:migrate`, `prisma migrate dev`, `goose up`, a local `supabase db reset`, and a local `wrangler d1 execute`. |
| `docker-destroy` | `docker system prune`, `docker volume rm` and `prune`, `docker compose down -v`, and `docker run` or `create` with `--privileged`, `--cap-add ALL` or `SYS_ADMIN`, the host's `/`, `/run`, or `/var/run` mounted, or the Docker socket mounted, in every `-v` and `--mount` spelling. The commands `docker exec`, `docker compose exec`, and `docker compose run` start are checked like any other. | Builds, `run` with other mounts, `--privileged=false`, `compose down`, and `image prune`. |
| `parse` | A command it cannot parse, a program name, script, or `-c` code it cannot read, an expansion it cannot evaluate (such as zsh's `${:-.env}`), zsh glob qualifiers and `${(e)…}` flags that run code, assignments to the arrays that hold the shell's functions and aliases (`functions`, `aliases`, `BASH_ALIASES`, and the like) or zsh's hook arrays (`precmd_functions` and the like), a startup function it cannot parse, a function that calls itself more than 8 levels deep, and commands nested too deep to check. | Unknown words in programs it does not guard, such as `echo "$HOME"`. |

## Limits

- It checks the command, not scripts already on disk: `bash ./deploy.sh`, `./deploy.sh`, or `make deploy` runs whatever the file says. A script the same command writes is checked wherever it runs.
- The shell's aliases and functions are not known when `$SHELL` is neither zsh nor bash, fails, or takes longer than 3 seconds to list them; commands are then judged as written, so an alias such as `grhh` for `git reset --hard` runs unchecked. zsh's global (`alias -g`) and suffix (`alias -s`) aliases are not expanded.
- A function that calls itself more than 8 levels deep is blocked, even when it would stop.
- A variable assigned in only one branch of an `if` or `||` is unknown afterward, and an unknown path in a plain read or write, such as `cat "$f"`, is allowed.
- A recursive read scans at most 20,000 directory entries and skips `.git` and `node_modules`.
- It does not see file names that a program reads from a list: `find … | xargs cat`, `fd -x`, `tar -T list`, and `rsync --files-from` are checked only as far as their arguments go.
- It follows a symlink that exists when the hook runs, not one the same command creates and then deletes through (`ln -s ~ h && rm -rf h/`).
- Inline interpreter code (`python -c`, `node -e`) is checked for downloads, secret file names in quotes, and running its input, not for what else it does.
- `push.default=upstream` with an upstream of `main` pushes to `main` from a feature branch; the guard reads the branch name, not its upstream.
- Codex's `tool_target_is_remote` is ignored: the guard reads the local filesystem at `cwd`.
- A download is tracked by its file name only: a program unpacked or moved from it (`curl -o t.tgz … && tar xzf t.tgz && ./tool`) runs unchecked.
- `git add -A` stages a `.env` that `.gitignore` does not cover; only a `git add` that names a secret file, or a glob that matches one, is blocked.
- Some commands print secrets the guard does not track: `docker compose config` (values from `.env`), `terraform output -raw`, a program that prints its environment after `source .env` (`python -c 'print(os.environ)'`).
- SQL is read as written: SQL built from strings (`EXECUTE 'DROP ' || 'TABLE x'`) or run from a file is not seen.
- `docker exec` and `compose exec` commands are checked against the local filesystem, not the container's.
