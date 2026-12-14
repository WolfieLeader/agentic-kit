# Agent Guard (`agent-guard`)

A Go binary that checks a shell command before a coding agent runs it, as a Claude Code or Codex hook. It stops the costly mistakes an honest agent makes with a plain command: a force push, a push to `main`, discarding uncommitted work, printing a secret, a recursive delete of the home folder, a deploy, a database reset. Each block says what to do instead.

## What it is and is not

It is a seatbelt for mistakes, not a security boundary. It reads the command as written; it does not see what a script on disk, a program, or code the command cannot show will do, and it does not try to catch an agent working around it. Claude Code's own docs say [sandboxing](https://code.claude.com/docs/en/sandboxing) is not a security boundary either: when you need one, run the agent in a container or virtual machine. Other layers hold their own jobs: the kit's git hooks (`commit-msg` refuses AI attribution trailers, `pre-push` refuses pushes to `main` and runs the checks), branch protection on the server, and review of the diff.

It parses commands with [`mvdan.cc/sh/v3`](https://pkg.go.dev/mvdan.cc/sh/v3) v3.15.0, its only dependency. It reads `.git/HEAD` and refs as files, and runs `git` only to read git's ignore rules: when `git add` stages a folder, and when `rg` reaches a secret file.

## Install

```sh
go install github.com/WolfieLeader/agentic-kit/guard/cmd/agent-guard@latest
```

## Wire it in

### Claude Code

In a settings file, such as `.claude/settings.json`. A skill's injected commands skip `PreToolUse`, so the guard goes on `PreSkillShellCommand` too. `PreSkillShellCommand` needs Claude Code v2.1.332 and `onFailure` v2.1.295.

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Bash|PowerShell|Read|NotebookRead|Grep",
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

`"onFailure": "block"` blocks the command when the hook fails to start, crashes, or times out ([hooks](https://code.claude.com/docs/en/hooks#block-the-action-when-a-hook-fails)). The guard reads POSIX shell only, so it blocks every `PowerShell` command; leave `PowerShell` out of the matchers to let those run unchecked.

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

Codex blocks a command when the hook exits 2 ([Codex hooks](https://developers.openai.com/codex/hooks)). Its docs say a failed hook lets the tool run; set `onFailure` and check that your Codex version honors it.

### By hand

```sh
agent-guard --command 'git push --force origin feat/x'
# agent-guard [git]: git push --force can overwrite others' commits; use --force-with-lease
```

## Fail-closed contract

- Exit 0 allows. Exit 2 blocks, with one line on stderr: `agent-guard [<family>]: <reason>`. It never exits 1, which hooks treat as a non-blocking error.
- Bad JSON, an empty payload, a `Bash` payload with no `tool_input.command`, an empty command, and an internal error also exit 2.
- It reads the payload's `cwd` for relative paths and the current branch. `Edit`, `Write`, `MultiEdit`, `NotebookEdit`, `Glob`, and tools with no command, such as `WebFetch`, pass.

## What it blocks

The default branch is `main`, `master`, or the branch a remote's `HEAD` points at (`refs/remotes/<remote>/HEAD`).

| Family | Blocks | Allows |
| --- | --- | --- |
| `git` | A push to the default branch in any refspec form (`main`, `HEAD:main`, `refs/heads/main`), or with `HEAD`, `@`, or no refspec while on it; deleting it (`--delete`, `-d`, `:main`); `--all`, `--mirror`, `--branches`. `--force`, `-f`, or a `+` refspec on any branch. `reset --hard`; `clean -f`; `branch -D`, `-d -f`; `stash drop` and `clear`; `restore` of the working tree; `checkout -- <path>`, `checkout .`, `checkout <file>`. `--no-verify`; `commit -n`; `-c` or `--config-env` `core.hooksPath`; `GIT_CONFIG_KEY_<n>` or `GIT_CONFIG_PARAMETERS` setting it; `git config core.hooksPath` with a value or `--unset`; `HUSKY=0`; `LEFTHOOK=0`; shell writes into `.git/hooks/`. | Commits on any branch; `git push -u origin feat/x`; `--force-with-lease` on a feature branch; `push -n`; `push --tags`; `merge -n`; `restore --staged`; `clean -n`; `branch -d`; `stash pop`; `checkout -b`; `git config --get core.hooksPath`. |
| `github` | `gh pr merge`; `gh repo delete`, `archive`, `rename`, `edit --visibility`; `gh workflow run`, `enable`, `disable`; `gh release create`, `edit`, `delete`, `upload`; `gh secret` and `gh variable` `set` and `delete`; `gh ruleset` changes. `gh api` writes to a path ending in `/merge`, `/merges`, or `/dispatches`, or holding `/protection` or `/rulesets`, a `PATCH` of `repos/{owner}/{repo}`, and any `DELETE`. | `gh pr create`, `view`, `checks`, `comment`, `review --comment`; `gh run rerun`; `gh api` reads, and writes of comments, labels, and issues. |
| `secrets` | Reading a secret file: as an operand (`cat .env`), with `<`, as the value attached to a short option (`curl -d@.env`), as `name=@file`, or as `git show HEAD:.env`; a glob that picks secret files (`cat .env*`). Copying or moving one to a name that is not a secret file's. Printing every variable: `env` with no command, `printenv` with no name, `set`, `export`, `export -p`, `declare`, `declare -p` or `-x`, `typeset -p` or `-x`. Printing a credential: `gh auth token`, `op read`, `vault kv get`, `vault read`, `security find-*-password -w` or `-g`, `aws configure export-credentials`, `aws secretsmanager get-secret-value`, `gcloud auth print-access-token` and `print-identity-token`, `gcloud secrets versions access`, `az keyvault secret show`, `az account get-access-token`, `kubectl get secret` with `-o yaml`, `json`, `jsonpath`, `go-template`, `template`, `custom-columns`, or `--template`. A recursive search that reaches a secret file: `grep -r` (which reads what `.gitignore` lists), `rg` (which reads non-hidden files git does not ignore), `rg --hidden`, `-uu`, or `--no-ignore --hidden`, unless an exclude skips it. `git add` of a secret file, or `git add -A`, `.`, `--all`, or a folder when it would stage one `.gitignore` does not list. `Read`, `NotebookRead`, and `Grep` of a secret file, and a `Grep` glob such as `.env*`. | `cat .env.example`; `source .env`; `ls`, `stat`, `test`, `touch`, `chmod`, `rm`, `wc`, `file`; `grep -q KEY .env`; `cp .env .env.backup`; `docker run --env-file .env`; `printenv HOME`; `env NODE_ENV=test go test`; `kubectl get secret -o name`; `rg TODO src`; `git ls-files \| rg x`; `git rm --cached .env`; `git check-ignore .env`. |
| `rm` | `rm -r`, `rimraf`, and `find … -delete` of `/`, `/*`, a top-level folder, `~`, `$HOME`, `~/*`, a folder directly in the home folder, the working directory or a parent (`.`, `*`, `..`), or a `.git` folder; a path it cannot read (`rm -rf "$DIR"`), since an empty variable can make it `/`. | `rm -rf node_modules dist`; `rm -rf ~/.cache/go-build`; `rm -rf /tmp/build`; `rm -rf "$(mktemp -d)"`; `find . -name '*.log' -delete`. |
| `ops` | `terraform`, `tofu`, `terragrunt` `apply`, `destroy`, `import`, `taint`, `force-unlock`, `state rm`, `mv`, `push`, `workspace delete`. `kubectl` `apply`, `create`, `delete`, `edit`, `patch`, `replace`, `scale`, `set`, `drain`, `cordon`, `exec`, `cp`, `run`, `debug`, `rollout restart`, `undo`. `helm` `install`, `upgrade`, `uninstall`, `rollback`, `delete`. `argocd app` `sync`, `delete`, `rollback`, `set`. `aws`, `gcloud`, `az` commands whose verb changes resources (`delete-*`, `create`, `deploy`, `update`), `aws s3 rm`, `mv`, `rb`, `mb`, and `cp` or `sync` to `s3://`. `cdk deploy`, `destroy`; `pulumi up`, `destroy`; `sam deploy`; `serverless deploy`; `fly deploy`; `firebase deploy`; `vercel --prod`; `netlify deploy --prod`; `railway up`; `wrangler deploy`, `publish`, `pages deploy`, `versions deploy`, `secret put`, `d1 execute --remote`; `cf deploy`, `workers secrets update`, `d1 query`, `d1 raw` without `--local`. `npm`, `pnpm`, `yarn`, `bun`, `cargo`, `poetry` `publish`; `twine upload`; `uv publish`; `gem push`; `docker push`, `image push`, `build --push`; `goreleaser release` without `--snapshot`. `prisma migrate reset`, `db push --force-reset` or `--accept-data-loss`; `drizzle-kit push`; `supabase db reset --linked`, `db push`; `rails` and `rake` `db:drop`, `db:reset`, `db:schema:load`; `alembic downgrade`; `goose down`, `reset`; `migrate down`, `drop`; `dbmate drop`, `down`, `rollback`; `dropdb`; `DROP DATABASE`, `SCHEMA`, or `TABLE` and `TRUNCATE` in `psql` or `mysql` `-c` or `-e` or a here-document; `redis-cli flushall`, `flushdb`; `docker compose down -v`; `docker volume rm`, `prune`; `docker system prune`. `ssh` with a command. | `terraform plan`; `kubectl get`, `logs`, `diff`, `apply --dry-run`; `helm template`, `lint`; `aws s3 ls`, `cp` from `s3://`; `aws sts get-caller-identity`; `cdk synth`, `diff`; `vercel`; `netlify deploy`; `wrangler dev`, `deploy --dry-run`; `npm publish --dry-run`; `docker build`; `prisma migrate dev`, `deploy`; `drizzle-kit generate`; `goose up`; `psql -c 'SELECT 1'`; `docker compose down`; `ssh host`. |
| `self-protection` | A shell write to the guard's binary, `.claude/settings.json`, `.claude/settings.local.json`, `.codex/config.toml`, or `.codex/hooks.json`, in the project or home folder: a redirect, or the target of `rm`, `mv`, `cp`, `ln`, `tee`, `sed -i`, `perl -i`, `chmod`, `truncate`, `install`, `unlink`, or `dd of=`. | Reading them; writing other files in `.claude/`; `Edit` and `Write`, which ask the user. |
| `parse` | A command it cannot parse; `bash -c` or `eval` code nested more than 4 levels; more than 16 wrappers around one command. | Every command it can read. |

### Secret files

<!-- TestReadmeSecretNames keeps these lists equal to secrets.go. -->

- Names: `.netrc`, `.git-credentials`, `.pgpass`, `.npmrc`, `.pypirc`, `.vault-token`, `credentials.json`, `kubeconfig`, `.envrc`, `id_rsa`, `id_dsa`, `id_ecdsa`, `id_ed25519`, `id_ecdsa_sk`, `id_ed25519_sk`, `credentials.tfrc.json`, `application_default_credentials.json`, `.my.cnf`, `.s3cfg`.
- Names alone or with a suffix, such as `.env.local`: `.env`, `.dev.vars`.
- Endings: `.pem`, `.key`, `.p12`, `.pfx`, `.p8`, `.jks`, `.keystore`, `.tfvars`, `.tfstate`, `.tfstate.backup`, `.ppk`.
- Paths ending in: `/.aws/credentials`, `/.docker/config.json`, `/.kube/config`, `/.config/gh/hosts.yml`, `/.cargo/credentials.toml`, `/.cargo/credentials`, `/.gem/credentials`, `/.claude/.credentials.json`, `/.codex/auth.json`.
- Folders in the home folder: `.gnupg`, `.password-store`, `.config/gcloud`, `.aws/sso`, `.aws/cli`.
- Templates, which pass: `.example`, `.sample`, `.template`, `.dist`.
- Also `service-account*.json`, any file in a `.secrets` folder, and any file in an `.ssh` folder but `*.pub`, `*.conf`, those in `config.d` or `conf.d`, and these: `config`, `known_hosts`, `known_hosts.old`, `authorized_keys`, `authorized_keys2`, `allowed_signers`.

Names match case-insensitively, after `~`, `$HOME`, and symlinks resolve.

## How it reads a command

It visits every command the shell would run: lists, pipelines, subshells, `{ }`, `if`, `while`, `for`, `case`, function bodies where they are declared, `$( )`, backticks, and process substitution. It expands each word with the variables the command itself sets and `HOME`, globs against the file system, and the output of `git branch --show-current`, `git rev-parse --abbrev-ref HEAD`, `git rev-parse --show-toplevel`, `pwd`, and `mktemp`. A word it cannot expand blocks only where a rule needs its value, as the branch of a push or the path of `rm -r`. It follows `cd`, `pushd`, `popd`, `git -C`, and `env -C`, and reads the branch from `.git/HEAD`, through a worktree's `.git` file.

It sees through `env`, `command`, `builtin`, `exec`, `time`, `nice`, `nohup`, `sudo`, `doas`, `timeout`, `stdbuf`, `xargs`, `watch`, `find -exec`, `-execdir`, `-ok`, and `-okdir`, `npx`, `bunx`, `pnpx`, `uvx`, `npm exec` and `x`, `pnpm exec` and `dlx`, `yarn exec` and `dlx`, `bun x`, `uv run`, a tool run by `pnpm`, `yarn`, or `bun` with or without `run` (`pnpm drizzle-kit push`), and re-reads the code of `sh`, `bash`, `zsh`, and `dash` `-c` and of `eval`, up to 4 levels deep.

## Limits

- Scripts on disk are not read: `bash deploy.sh`, `./deploy.sh`, and `make deploy` run what the file says.
- `eval` or `sh -c` of a string it cannot read, such as `eval "$(pyenv init -)"`, is allowed; so are the commands that string runs.
- An operand it cannot read is allowed in a read or a write (`cat "$f"`, `sed -i … $(rg -l x)`); words `xargs` adds are unknown, so `find . | xargs rm -rf` passes.
- Aliases and functions from shell startup files are not read: `gpf` is an unknown program, not `git push --force`.
- Code given to an interpreter (`python -c`, `node -e`) and SQL in a file (`psql -f`) or a variable are not read.
- Only short options' attached values count as reads: `--input=.env` passes.
- `rg` searches are judged with `.gitignore` as `git check-ignore` reads it, not `.ignore` or `.rgignore`; `rg -t` and `--files` are not walked. A search walks at most 20,000 entries, skipping `.git` and `node_modules`, and blocks past that.
- `grep -r` is judged as GNU grep, which reads files `.gitignore` lists. Claude Code's shell may run `grep` as ugrep that skips them, so the guard can block a search there that would not read the secret.
- A symlink is followed when it exists as the hook runs; a link loop is read as the path itself.
- `ssh` with a command is blocked whatever the command; `kubectl exec` and `docker exec` commands are not read.
- Codex file edits through `apply_patch` are not checked; only shell commands are.
