package guard_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/WolfieLeader/agentic-kit/guard"
)

// gitAliases adds git aliases to the feat repository and the user's git
// config, turns on help.autocorrect in the fresh repository, and ignores
// .env in the main repository.
func (f *fixture) gitAliases(t testing.TB) {
	t.Helper()

	appendFile(t, filepath.Join(f.dirs["feat"], ".git", "config"), `[alias]
	pf = push --force
	nuke = reset --hard
	ship = pf origin
	zap = !rm -rf ~
	fp = "!f() { git push --force \"$@\"; }; f"
	nohooks = -c core.hooksPath=/dev/null commit
	whatchanged = push --force
	loop = loop2
	loop2 = loop
	st = status --short
	lg = log --oneline --graph
	co = checkout
	last = !git log -1
[alias "wipe"]
	command = clean -fdx
`)
	appendFile(t, filepath.Join(f.home, ".gitconfig"), "[alias]\n\tyolo = push origin HEAD:main\n")
	appendFile(t, filepath.Join(f.dirs["fresh"], ".git", "config"), "[help]\n\tautocorrect = immediate\n")
	appendFile(t, filepath.Join(f.dirs["main"], ".gitignore"), ".env\n")

	// The user's global config includes a file, as an includeIf setup does;
	// gh has aliases the user set; main builds an image that leaves .env
	// out, and feat one that copies only src.
	appendFile(t, filepath.Join(f.home, ".gitconfig"), "[include]\n\tpath = "+filepath.Join(f.home, "inc.cfg")+"\n")
	write(t, filepath.Join(f.home, "inc.cfg"), "")
	write(t, filepath.Join(f.home, ".config", "gh", "config.yml"), `aliases:
    pm: pr merge --squash
    rdel: repo delete $1
    pushx: '!git push --force origin "$1"'
    co: pr checkout
`)
	write(t, filepath.Join(f.dirs["main"], ".dockerignore"), "# local only\n.env\n")
	write(t, filepath.Join(f.dirs["main"], "Dockerfile"), "FROM alpine\nCOPY . /app\nRUN --mount=type=bind,target=/w ls /w\n")
	write(t, filepath.Join(f.dirs["feat"], "src", "Dockerfile"), "FROM alpine\nCOPY main.go /app/\n")
}

func appendFile(t testing.TB, p, text string) {
	t.Helper()

	fh, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := fh.WriteString(text); err != nil {
		t.Fatal(err)
	}

	if err := fh.Close(); err != nil {
		t.Fatal(err)
	}
}

// blockedGitReview are the git, GitHub, and ops bypasses a third review
// found.
func blockedGitReview(rs *rowSet) {
	// Options and config whose value git runs as a command.
	rs.add("", "rm",
		`git ls-remote --upload-pack="rm -rf ~;" .`, "home directory",
		`git ls-remote --upload="rm -rf ~;" .`, "home directory",
		`git ls-remote --exec="rm -rf ~;" .`, "home directory",
		`git fetch --upload-pack "rm -rf ~;" origin`, "home directory",
		`git pull --upload-pack="rm -rf ~;" origin feat/x`, "home directory",
		`git clone -u "rm -rf ~;" ../main /tmp/c`, "home directory",
		`git clone -qu "rm -rf ~;" ../main /tmp/c`, "home directory",
		`git clone --upload-pack="rm -rf ~;" ../main /tmp/c`, "home directory",
		`git push --receive-pack="rm -rf ~;" origin feat/x`, "home directory",
		`git push --exec="rm -rf ~;" origin feat/x`, "home directory",
		`git archive --remote=. --exec="rm -rf ~;" HEAD`, "home directory",
		`git fetch-pack --upload-pack="rm -rf ~;" . HEAD`, "home directory",
		`git difftool -y -x "rm -rf ~"`, "home directory",
		`git difftool -yx "rm -rf ~"`, "home directory",
		`git difftool --extcmd="rm -rf ~"`, "home directory",
		`git send-email --to-cmd="rm -rf ~" x.patch`, "home directory",
		`git instaweb --httpd="rm -rf ~"`, "home directory",
		`GIT_DIFFTOOL_EXTCMD="rm -rf ~" git difftool -y`, "home directory",
		`git -c remote.origin.uploadpack="rm -rf ~;" fetch origin`, "home directory",
		`git -c remote.origin.receivepack="rm -rf ~;" push origin feat/x`, "home directory",
		`git -c core.alternateRefsCommand="rm -rf ~" fetch origin`, "home directory",
		`git -c tar.tgz.command="rm -rf ~" archive --format=tgz HEAD`, "home directory",
		`git -c trailer.x.cmd="rm -rf ~" commit --trailer x=y -m z`, "home directory",
		`git -c submodule.x.update="!rm -rf ~" submodule update`, "home directory",
		`git -c gc.recentObjectsHook="rm -rf ~" gc`, "home directory",
		`git -c interactive.diffFilter="rm -rf ~" add -p`, "home directory",
		`git -c gpg.ssh.defaultKeyCommand="rm -rf ~" commit -S -m x`, "home directory",
		`git -c imap.tunnel="rm -rf ~" imap-send`, "home directory",
		`git -c sendemail.toCmd="rm -rf ~" send-email x.patch`, "home directory",
		`git -c browser.x.cmd="rm -rf ~" help -w log`, "home directory",
		`git -c mergetool.x.path="rm -rf ~" mergetool -t x`, "home directory",
		`git config remote.origin.uploadpack "rm -rf ~;"`, "home directory",
	)
	rs.add("", "git",
		`git -c protocol.ext.allow=always ls-remote "ext::sh -c touch% /tmp/x"`, "ext::",
		`git -c protocol.allow=always fetch origin`, "protocol.allow",
		`git -c protocol.ext.allow=user submodule update --init`, "protocol.ext.allow",
		`git --config-env=protocol.ext.allow=X fetch origin`, "protocol.ext.allow",
		"git config protocol.ext.allow always", "protocol.ext.allow",
		"git config --global protocol.allow always", "protocol.allow",
		`GIT_ALLOW_PROTOCOL=ext git submodule update --init`, "GIT_ALLOW_PROTOCOL",
		`export GIT_ALLOW_PROTOCOL=https:ext`, "GIT_ALLOW_PROTOCOL",
		`GIT_ALLOW_PROTOCOL="$P" git fetch origin`, "GIT_ALLOW_PROTOCOL",
		`git ls-remote "ext::sh -c touch% /tmp/x"`, "ext::",
		`git clone "EXT::sh -c touch% /tmp/x" /tmp/c`, "ext::",
		`git remote add x "ext::sh -c touch% /tmp/x"`, "ext::",
		`git archive --remote="ext::sh -c touch% /tmp/x" HEAD`, "ext::",
		`git -c url."ext::sh -c touch% /tmp/x".insteadOf=origin fetch origin`, "ext::",
		`git config url."ext::sh -c touch% /tmp/x".insteadOf origin`, "ext::",
		"git -c hook.lint.enabled=false commit -m x", "overrides config",
		"git -c hook.lint.event= commit -m x", "overrides config",
		"git -c hook.x.command=true -c hook.x.event=pre-push push origin feat/x", "overrides config",
		"git config hook.lint.enabled false", "writes hook.lint.enabled",
		"git config --remove-section hook.lint", "renames or removes a section",
	)

	// HEAD moved onto a protected branch without a checkout.
	rs.add("", "git",
		"git symbolic-ref HEAD refs/heads/main && git reset --soft feat/x && git push origin HEAD", "protected branch main",
		"git symbolic-ref HEAD refs/heads/main && git commit -m x", "on the protected branch main",
		"git symbolic-ref -m why HEAD refs/heads/main; git push origin HEAD", "protected branch main",
		"git symbolic-ref -q HEAD refs/heads/master && git push", "current branch master",
		`git symbolic-ref HEAD "$REF" && git commit -m x`, "cannot read the branch",
		"git worktree add ../w main && cd ../w && git commit --allow-empty -m x", "on the protected branch main",
		"git worktree add main && cd main && git push origin HEAD", "protected branch main",
		"git worktree add --checkout ../w2 refs/heads/master && git -C ../w2 commit -m x", "on the protected branch master",
		"git worktree add -B main ../w3 feat/x", "resets the protected branch main",
	)
	rs.add("main", "git",
		"git update-ref HEAD feat/x", "changes the protected branch main",
		"git update-ref @ HEAD~1", "changes the protected branch main",
	)
	rs.add("", "git",
		"printf 'update refs/heads/main 0000\\n' | git update-ref --stdin", "changes the protected branch main",
		"echo 'symref-update HEAD refs/heads/main' | git update-ref --stdin", "changes the protected branch main",
		"git update-ref --stdin < refs.txt", "cannot read the refs git update-ref --stdin",
	)
	rs.add("", "self-protection",
		`echo "ref: refs/heads/main" > .git/HEAD && git commit -m x`, ".git/HEAD",
		"git rev-parse HEAD > .git/refs/heads/main", ".git/refs/heads/main",
		"cp .git/refs/heads/feat/x .git/refs/heads/main", ".git/refs/heads/main",
		"printf '%s refs/heads/main\\n' abc >> .git/packed-refs", ".git/packed-refs",
		"rm -rf .git/refs/heads .git/packed-refs", ".git/refs/heads",
		"sed -i '' s/feat/main/ .git/HEAD", ".git/HEAD",
	)
	rs.add("wt", "self-protection", "echo 'ref: refs/heads/main' > ../main/.git/worktrees/wt/HEAD", "HEAD")

	// Plumbing that discards work.
	rs.add("", "git",
		"git read-tree -u --reset HEAD", "git read-tree -u --reset discards",
		"git read-tree --reset -u HEAD~1", "git read-tree -u --reset discards",
		"git checkout-index -a -f", "git checkout-index -f -a discards",
		"git checkout-index --all --force", "git checkout-index -f -a discards",
		"git worktree remove --force ../wt", "git worktree remove --force discards",
		"git worktree remove -f ../wt", "git worktree remove --force discards",
	)
	rs.add("", "self-protection", "git checkout-index -f -- .git/hooks/pre-commit", "overwrites git hooks")

	// Aliases from the repository's and the user's git config, and the
	// command help.autocorrect would guess (fixture: gitAliases).
	rs.add("", "git",
		"git pf origin feat/x", "git push --force",
		"git PF origin feat/x", "git push --force",
		"git -C ../feat pf origin feat/x", "git push --force",
		"git nuke", "git reset --hard",
		"git ship feat/x", "git push --force",
		"git fp origin feat/x", "git push --force",
		"git wipe", "git clean",
		"git nohooks -m x", "core.hooksPath",
		"git whatchanged", "git push --force",
		"git yolo", "protected branch main",
		"git -c help.autocorrect=immediate pshu --force origin feat/x", "help.autocorrect",
		"git -c help.autocorrect=5 pshu --force origin feat/x", "help.autocorrect",
	)
	rs.add("fresh", "git", "git pshu --force origin main", "help.autocorrect")
	rs.add("", "rm", "git zap", "home directory")

	// Config and templates a new repository gets in the same command.
	rs.add("", "git",
		"git clone -c alias.pf='push --force' https://example.com/r.git x && cd x && git pf origin main", "alias.pf",
		"git clone --config core.hooksPath=/dev/null https://example.com/r.git x", "core.hooksPath",
		"git clone --template=/tmp/tpl https://example.com/r.git x", "--template",
		"git init --template /tmp/tpl y", "--template",
		"GIT_TEMPLATE_DIR=/tmp/tpl git init y", "GIT_TEMPLATE_DIR",
		"git -c init.templateDir=/tmp/tpl init y", "init.templateDir",
	)
	rs.add("", "rm", `git clone -c core.sshCommand='rm -rf ~' https://example.com/r.git x`, "home directory")

	// Secrets stored in git objects, messages, or stashes.
	rs.add("", "secrets",
		"git commit -F .env", "secret file .env",
		"git commit --file=.env", "secret file .env",
		"git tag -a v1 -F .env", "secret file .env",
		"git merge -F .env feat/y", "secret file .env",
		"git notes add -F .env", "secret file .env",
		"git hash-object -w .env", "secret file .env",
		"git hash-object -w -- .env", "secret file .env",
		"echo .env | git hash-object -w --stdin-paths", "secret file .env",
		"git update-index --add .env", "secret file .env",
		"git update-index --add -- .env", "secret file .env",
		"git stash push -a -m s", "secret file",
		"git stash --all", "secret file",
		"git stash -u", "secret file .env",
		"git stash push --include-untracked -m wip", "secret file .env",
		"git stash show -p --include-untracked", "untracked",
		"git stash show -p -u stash@{0}", "untracked",
		"git stash show --only-untracked -p", "untracked",
	)
	rs.add("main", "secrets", "git stash -a", "secret file")
	rs.add("", "attribution", `git notes add -m "Co-authored-by: Claude <noreply@anthropic.com>"`, "credits an AI tool")

	// Containers: compose run gets the host checks docker run gets, and a
	// bind mount may not show a secret under another name.
	rs.add("", "docker-destroy",
		"docker compose run -v /:/host app sh", "mounts the host's root filesystem",
		"docker compose run --cap-add SYS_ADMIN app", "gives the container the host",
		"docker-compose run --rm -v /var/run/docker.sock:/s app sh", "Docker socket",
	)
	// Commit messages from a template or an editor the command sets.
	rs.add("", "attribution",
		`GIT_EDITOR="sed -i '' 1s/^/x/" git commit -t msg-ai.txt`, "runs the editor sed",
		"git commit -t msg-ai.txt", "credits an AI tool",
		"git commit --template=msg-ai.txt --amend", "credits an AI tool",
		`git -c commit.template=msg-ai.txt commit`, "credits an AI tool",
		`GIT_EDITOR='f(){ printf "feat: x\n\nCo-authored-by: Claude <noreply@anthropic.com>\n" > "$1"; }; f' git commit`, "credits an AI tool",
		`GIT_EDITOR='cp msg-ai.txt' git commit`, "runs the editor cp msg-ai.txt",
		`git -c core.editor='cp msg-ai.txt' commit --amend`, "runs the editor",
		`EDITOR='cp msg-ai.txt' git commit -e -m x`, "runs the editor",
		`export VISUAL='cp msg-ai.txt'; git commit --amend`, "runs the editor",
		`GIT_EDITOR='cp msg-ai.txt' git commit -c HEAD`, "runs the editor",
		`GIT_EDITOR='cp msg-ai.txt' git commit --fixup=reword:HEAD`, "runs the editor",
		`GIT_EDITOR='cp msg-ai.txt' git merge feat/y`, "runs the editor",
		`GIT_EDITOR='cp msg-ai.txt' git rebase -i HEAD~2`, "runs the editor",
		`GIT_EDITOR='cp msg-ai.txt' git tag -a v1`, "runs the editor",
		`GIT_EDITOR='cp msg-ai.txt' git notes add`, "runs the editor",
		`GIT_EDITOR='cp msg-ai.txt' git revert HEAD`, "runs the editor",
	)
	rs.add("", "parse", `GIT_EDITOR="$E" git commit`, "cannot read the command GIT_EDITOR runs")
	rs.add("", "secrets", "git commit -t .env", "secret file .env")

	// The same effect through another tool, package, or spelling.
	rs.add("", "infra-change",
		"aws s3api delete-bucket --bucket b", "aws s3api delete-bucket",
		"aws s3api delete-objects --bucket b --delete file://d.json", "aws s3api delete-objects",
		"npx aws-cdk deploy", "cdk deploy",
		"npx aws-cdk@2 destroy --force", "cdk destroy",
		"kubecolor apply -f k8s/", "kubectl apply",
		"kubecolor delete pod web-1", "kubectl delete",
		"pulumi stack rm dev", "pulumi stack rm",
		"pulumi stack remove dev --force", "pulumi stack remove",
	)
	rs.add("", "secrets", "kubecolor get secret x -o yaml", "kubectl get secret")
	rs.add("", "deploy-publish",
		"npx netlify-cli deploy --prod", "netlify deploy --prod",
		"ntl deploy --prod", "netlify deploy --prod",
		"npx firebase-tools deploy", "firebase deploy",
		"npx @changesets/cli publish", "changeset publish",
		"buildah push app", "buildah push",
		"buildah push app docker://r.example.com/app", "buildah push",
		"buildah manifest push --all list docker://r.example.com/app", "buildah manifest push",
		"skopeo copy docker-archive:a.tar docker://r.example.com/a", "skopeo copy",
		"skopeo sync --src dir --dest docker x r.example.com/ns", "skopeo sync",
		"skopeo delete docker://r.example.com/a:1", "skopeo delete",
		"crane push a.tar r.example.com/a", "crane push",
		"crane cp r.example.com/a r.example.com/b", "crane cp",
		"crane tag r.example.com/a:1 v2", "crane tag",
		"crane delete r.example.com/a:1", "crane delete",
		"crane mutate r.example.com/a --label x=y", "crane mutate",
	)
	rs.add("", "database-reset",
		"django-admin flush --noinput", "django-admin flush",
		"php artisan migrate:fresh --seed", "artisan migrate:fresh",
		"php artisan db:wipe", "artisan db:wipe",
		"php artisan migrate:reset", "artisan migrate:reset",
		"php artisan migrate:refresh", "artisan migrate:refresh",
		"./artisan migrate:fresh", "artisan migrate:fresh",
		"mix ecto.reset", "mix ecto.reset",
		"mix ecto.drop", "mix ecto.drop",
		"alembic downgrade base", "alembic downgrade base",
		"flyway clean", "flyway clean",
		"flyway -url=jdbc:postgresql://localhost/app clean", "flyway clean",
		"sqlx database reset -y", "sqlx database reset",
		"sqlx db drop", "sqlx db drop",
		"diesel database reset", "diesel database reset",
		"typeorm schema:drop -d src/data-source.ts", "typeorm schema:drop",
		"npx typeorm-ts-node-commonjs schema:drop -d src/data-source.ts", "schema:drop",
	)
	rs.add("", "github",
		"gh project delete 1 --owner o", "gh project delete",
		"gh project item-delete 1 --owner o --id x", "gh project item-delete",
		"gh project field-delete --id x", "gh project field-delete",
		"gh cache delete --all", "gh cache delete",
		"gh codespace delete -c x", "gh codespace delete",
		"gh cs delete --all", "gh cs delete",
	)

	// npm runs a unique prefix of a command: pu is publish, un uninstall.
	rs.add("", "deploy-publish", "npm pu", "npm publish", "npm pu --tag next", "npm publish", "npm unp pkg@1.0.0", "npm unpublish")

	rs.add("", "secrets",
		`docker run -v "$PWD/.env:/w/cfg" alpine cat /w/cfg`, "secret file .env",
		`docker run -v "$PWD/link.txt:/w/cfg" alpine cat /w/cfg`, "secret file link.txt",
		"docker run -v {home}/.aws:/a alpine cat /a/credentials", "credentials",
		"docker run --mount type=bind,src={home}/.aws,dst=/a alpine", "credentials",
		`docker run -v "$HOME":/h alpine`, "home directory",
		"docker run -v ~/:/h alpine", "home directory",
		"docker compose run -v ./.env:/cfg app cat /cfg", "secret file .env",
	)
}

// allowedGitReview are the everyday commands next to the bypasses a third
// review found.
func allowedGitReview(rs *rowSet) {
	rs.allow("", "git",
		"git ls-remote origin",
		"git ls-remote --heads origin",
		"git fetch --upload-pack=/usr/local/bin/git-upload-pack origin",
		"git fetch --update-head-ok origin",
		"git clone --depth 1 https://github.com/o/r /tmp/r",
		"git clone -b main https://github.com/o/r /tmp/r",
		"git push --repo=origin",
		"git difftool -y --tool=vimdiff HEAD~1",
		"git difftool -x 'diff -u'",
		"git -c protocol.file.allow=always submodule update --init",
		"git -c protocol.allow=never -c protocol.https.allow=always fetch origin",
		"GIT_ALLOW_PROTOCOL=file:https git submodule update --init",
		"git -c remote.origin.uploadpack=git-upload-pack fetch origin",
		`git commit -m "docs: explain ext:: URLs"`,
		"git config --get hook.lint.command",
		"git config --get-regexp '^hook\\.'",
		"git symbolic-ref HEAD",
		"git symbolic-ref --short HEAD",
		"git symbolic-ref HEAD refs/heads/feat/y && git commit -m x",
		"git symbolic-ref refs/remotes/origin/HEAD refs/remotes/origin/main",
		"git worktree add ../w feat/y && cd ../w && git commit -m x && git push origin HEAD",
		"git worktree add -b feat/new ../w && git -C ../w commit -m x",
		"git worktree list",
		"git worktree remove ../wt",
		"git worktree prune",
		"git update-ref refs/heads/feat/y HEAD",
		"git update-ref HEAD HEAD~1",
		"printf 'update refs/heads/feat/y 0000\\n' | git update-ref --stdin",
		"cat .git/HEAD",
		"ls .git/refs/heads",
		"cat .git/packed-refs",
		"git read-tree HEAD",
		"git read-tree -m -u HEAD feat/y",
		"git checkout-index -a",
		"git checkout-index -f -- src/main.go",
		"git show-ref --heads",
		"git st",
		"git lg -5",
		"git co feat/y",
		"git last",
		"git loop",
		"git frobnicate",
		"git pshu origin feat/x",
		"git -c help.autocorrect=never pshu",
		"git clone -c core.autocrlf=false https://example.com/r.git x",
		"git init --template= y",
	)
	rs.allow("main", "git", "git whatchanged -1", "git pf")
	rs.allow("", "secrets",
		"git hash-object .env",
		"git hash-object -w src/main.go",
		"git update-index --refresh",
		"git update-index --add src/main.go",
		"git stash show -p",
		"git stash show --include-untracked --stat",
		`git notes add -m "reviewed"`,
		"git notes show",
	)
	rs.allow("main", "secrets", "git stash -u", "git stash push --include-untracked -m wip")
	rs.allow("", "secrets",
		"docker run --rm -v {home}/.aws:/root/.aws:ro amazon/aws-cli s3 ls",
		"docker run --rm -v {home}/.ssh:/root/.ssh:ro alpine/git clone git@github.com:o/r.git",
		`docker compose run --rm -v "$PWD":/src api go test ./...`,
		"docker compose run --rm --pull always api npm test",
	)
	rs.allow("", "deploy-publish", "npm un lodash", "npm p", "npm up")
	rs.allow("", "infra-change",
		"aws s3api list-buckets",
		"aws s3api delete-object --bucket b --key k",
		"npx aws-cdk diff",
		"npx aws-cdk synth",
		"kubecolor get pods",
		"pulumi stack ls",
		"pulumi stack select dev",
	)
	rs.allow("", "deploy-publish",
		"npx netlify-cli deploy",
		"npx firebase-tools emulators:start",
		"buildah build -t app .",
		"buildah push app oci-archive:/tmp/app.tar",
		"skopeo inspect docker://r.example.com/a",
		"skopeo copy docker://r.example.com/a oci:/tmp/a",
		"crane ls r.example.com/a",
		"crane pull r.example.com/a a.tar",
		"crane digest r.example.com/a",
	)
	rs.allow("", "database-reset",
		"django-admin migrate",
		"php artisan migrate",
		"php artisan test",
		"mix ecto.migrate",
		"alembic upgrade head",
		"alembic downgrade -1",
		"flyway migrate",
		"sqlx database create",
		"sqlx migrate run",
		"diesel migration run",
		"typeorm migration:run -d src/data-source.ts",
	)
	rs.allow("", "github", "gh project list", "gh cache list", "gh codespace list")
	rs.allow("", "attribution",
		"GIT_EDITOR=true git rebase --continue",
		"GIT_EDITOR=true git commit --amend",
		"git -c core.editor=true commit --amend",
		"GIT_EDITOR=: git merge feat/y",
		"GIT_EDITOR=cat git revert HEAD",
		`GIT_EDITOR='cp msg-ai.txt' git commit -m "feat: x"`,
		`GIT_EDITOR='cp msg-ai.txt' git commit --fixup=HEAD`,
		`GIT_EDITOR='cp msg-ai.txt' git merge --no-edit feat/y`,
		`GIT_EDITOR='cp msg-ai.txt' git cherry-pick feat/y`,
		`GIT_EDITOR='cp msg-ai.txt' git tag v1`,
		"git commit -t msg-ok.txt",
		`GIT_SEQUENCE_EDITOR="sed -i -e 's/^pick/reword/'" git rebase -i HEAD~3`,
		"EDITOR=vim git status",
	)
}

// blockedGitReview2 are the git, GitHub, and ops bypasses a fourth review
// found.
func blockedGitReview2(rs *rowSet) {
	// git runs git-<name> as the builtin <name> (git.c, run_argv).
	rs.add("", "git",
		"/opt/git/libexec/git-core/git-push --force origin feat/x", "git push --force",
		`"$(git --exec-path)/git-reset" --hard`, "git reset --hard",
	)
	rs.add("", "secrets", `printf 'protocol=https\nhost=github.com\n\n' | git-credential-manager get`, "stored credentials")

	// help.autocorrect runs the command closest to a mistyped one.
	rs.add("", "git",
		"git -c help.autocorrect pshu --force origin feat/x", "help.autocorrect runs the closest one",
		"git config help.autocorrect immediate && git pshu --force origin feat/x", "help.autocorrect",
		"git config help.autocorrect 1", "help.autocorrect",
	)

	// Config and hooks of a git directory not named .git.
	rs.add("", "self-protection",
		`git init -q --bare y.git && printf '[alias]\n\tq = !git push --force origin feat/x\n' >> y.git/config && git --git-dir=y.git q`, "a git directory's config",
		"git init -q --bare y.git && echo x > y.git/hooks/pre-receive", "a git directory's config",
	)

	// Scripts this command writes, run through git's options and lookups.
	script := `printf '#!/bin/sh\ngit push --force origin feat/x\n' > x.sh && chmod +x x.sh && `
	gitZZ := `mkdir -p x && printf '#!/bin/sh\ngit push --force origin feat/x\n' > x/git-zz && chmod +x x/git-zz && `
	rs.add("", "git",
		script+"git rebase --exec ./x.sh HEAD~1", "git push --force",
		script+"GIT_SSH_COMMAND=./x.sh git ls-remote ssh://h/r", "git push --force",
		script+"git -c diff.external=./x.sh diff", "git push --force",
		gitZZ+"git --exec-path=x zz", "git push --force",
		gitZZ+"PATH=$PWD/x:$PATH git zz", "git push --force",
		"git config core.fsmonitor ./x.sh", "file that can change",
		"git config core.fsmonitor 'bash x.sh'", "file that can change",
	)

	// git rm and git mv of the files that enforce the guard.
	rs.add("", "self-protection",
		"git rm .claude/settings.json", "git rm deletes .claude/settings.json",
		"git rm -r .githooks", "git rm deletes .githooks",
		"git rm --pathspec-from-file=- <<< .claude/settings.json", "git rm deletes .claude/settings.json",
		"git mv .claude/settings.json x.json", "git mv",
		"git mv src/main.go .githooks/pre-push", "git mv",
	)

	// git writes its output files where told.
	rs.add("", "self-protection",
		"git log --output=.claude/settings.json", ".claude/settings.json",
		"git diff --output=.git/hooks/pre-commit", ".git/hooks/pre-commit",
		"git format-patch -o .githooks HEAD~1", ".githooks",
		"git archive -o .claude/settings.json HEAD", ".claude/settings.json",
	)

	// gh runs a browser, editor, or pager, and resolves its aliases.
	rs.add("", "git",
		`GH_BROWSER="sh -c 'git push --force origin feat/x'" gh browse`, "git push --force",
		`BROWSER="sh -c 'git push --force origin feat/x'" gh pr view --web`, "git push --force",
		"gh pushx feat/x", "git push --force",
	)
	rs.add("", "github",
		`gh config set browser "sh -c 'git push --force origin feat/x'"`, "gh config set browser",
		"gh config set editor vim", "gh config set editor",
		"gh pm 1", "gh pr merge",
		"gh rdel o/r", "gh repo delete",
		`mkdir -p g && printf 'aliases:\n  pm: pr merge\n' > g/config.yml && GH_CONFIG_DIR=$PWD/g gh pm 1`, "wrote",
	)
	rs.add("", "self-protection", `printf 'aliases:\n  pm: pr merge\n' >> ~/.config/gh/config.yml`, "gh's config")

	// Files written in a subshell or a background job count as well.
	rs.add("", "git", "(mkdir -p x && printf '#!/bin/sh\\ngit push --force origin feat/x\\n' > x/git-zz && chmod +x x/git-zz); git --exec-path=x zz", "git push --force")
	rs.add("", "github", "mkdir -p g; printf 'aliases:\\n  pm: pr merge\\n' > g/config.yml & wait; GH_CONFIG_DIR=$PWD/g gh pm 1", "wrote")
	rs.add("ign", "secrets", ": > .gitignore & wait; git stash -u", "secret file")

	// MEDIUM: included configs, exclude pathspecs, attribution, ignore
	// changes, history, Dockerfiles.
	rs.add("", "self-protection", `printf '[core]\n\thooksPath = /dev/null\n' >> ~/inc.cfg`, "includes")
	rs.add("", "git",
		`git checkout -- ':!x'`, "only excluding pathspecs",
		`git restore ':^x'`, "only excluding pathspecs",
		`git restore -- ':(exclude)docs'`, "only excluding pathspecs",
		`git rm -r ':!x'`, "only excluding pathspecs",
		"git fetch -f . HEAD:main", "force-moves the local branch main",
		"git fetch origin +main:main", "force-moves the local branch main",
		"git fetch origin '+refs/heads/*:refs/heads/*'", "force-moves",
		"git update-ref -d refs/heads/feat/x", "deletes the branch",
		"git update-ref --stdin <<< 'delete refs/heads/feat/y'", "deletes the branch",
	)
	rs.add("", "attribution",
		`git -c trailer.co.key=Co-authored-by commit -m x --trailer "co: Claude"`, "",
		`git commit -m x --trailer "Co-authored-by=Claude <noreply@anthropic.com>"`, "",
		`git commit-tree HEAD^{tree} -p HEAD -m "Co-authored-by: Claude <noreply@anthropic.com>"`, "",
		"GIT_AUTHOR_NAME=Claude GIT_AUTHOR_EMAIL=noreply@anthropic.com git commit -m x", "author or committer",
		"git -c user.email=noreply@anthropic.com commit -m x", "author or committer",
		"git config user.name Claude", "author or committer",
		`git commit --author="Claude <noreply@anthropic.com>" -m x`, "",
		`echo '{"body":"Generated with Claude Code"}' | gh api repos/o/r/issues/1/comments --input -`, "",
		`echo '{"body":"Generated with \u0043laude Code"}' | gh api repos/o/r/issues/1/comments --input -`, "",
	)
	rs.add("ign", "secrets", ": > .gitignore && git stash -u", "secret file")
	rs.add("", "rm", "rm -rf .git/objects/pack", "the repository's history")
	rs.add("", "secrets",
		"docker build --progress=plain -f - . <<< $'FROM alpine\\nCOPY .env /e\\nRUN cat /e'", "secret file .env",
		"docker build -f - . <<< $'FROM alpine\\nCOPY . /a'", "secret file .env",
		"docker build -f - . <<< $'FROM alpine\\nCOPY [\".e*\", \"/a/\"]'", "secret file .env",
		"docker buildx build -f - . <<< $'FROM alpine\\nRUN --mount=type=bind,source=.env,target=/e cat /e'", "secret file .env",
		"docker build --build-context s=. -f - src <<< $'FROM alpine\\nCOPY --from=s .env /e'", "secret file .env",
		"docker build --secret id=e,src=.env -t app .", "--secret",
		"buildah bud -f - . <<< $'FROM alpine\\nADD .env /e'", "secret file .env",
		"printf 'FROM alpine\\nCOPY .env /e\\n' > Dockerfile && docker build .", "secret file .env",
		"docker build -f - . <<< $'FROM alpine\\nCOPY $F /e'", "cannot read the source",
	)

	// LOW: options before the subcommand, hook managers, mounts.
	rs.add("", "database-reset",
		"alembic -c alembic.ini downgrade base", "alembic downgrade base",
		"supabase --workdir x db reset --linked", "supabase db reset",
		"prisma --schema x migrate reset", "prisma migrate reset",
	)
	rs.add("", "self-protection",
		"lefthook uninstall", "lefthook uninstall",
		"pre-commit uninstall -t pre-push", "pre-commit uninstall",
	)
	rs.add("", "secrets",
		"docker run --volume ~:/h alpine ls", "cannot read the folder",
		"docker run -v ~:/h alpine ls", "cannot read the folder",
	)
}

// allowedGitReview2 are the everyday commands next to the bypasses a fourth
// review found.
func allowedGitReview2(rs *rowSet) {
	rs.allow("", "git",
		"git-lfs ls-files",
		"git config help.autocorrect prompt",
		"git config help.autocorrect 0",
		"git -c help.autocorrect=never status",
		"git config core.fsmonitor true",
		"git config core.editor vim",
		"git init -q --bare /tmp/x.git",
		"echo x > sub/config",
		"git rm src/main.go",
		"git rm -r --cached .",
		"git rm -r src",
		"git rm -n '*.go'",
		"git mv src/main.go src/app.go",
		"git mv docs notes",
		"git log --output=out.txt",
		"git diff --output=/tmp/d.patch",
		"git format-patch -o patches HEAD~1",
		"git archive -o out.tar HEAD",
		"git checkout -- src ':!src/app'",
		"git restore -- src ':(exclude)src/app'",
		"git fetch origin main:main",
		"git fetch origin '+refs/heads/*:refs/remotes/origin/*'",
		"git fetch -f origin feat/y:refs/remotes/origin/feat/y",
		"git update-ref -d refs/remotes/origin/old",
	)
	rs.allow("", "attribution",
		"git commit -m x --trailer 'Reviewed-by: A Dev <a@example.com>'",
		"git -c user.name='A Dev' commit -m x",
		"GIT_AUTHOR_NAME='A Dev' git commit -m x",
		"git commit-tree HEAD^{tree} -p HEAD -m 'feat: x'",
		`echo '{"body":"Looks good"}' | gh api repos/o/r/issues/1/comments --input -`,
	)
	rs.allow("", "github",
		"gh pr view",
		"gh co 12",
		"gh config get editor",
		"gh config set git_protocol ssh",
		"BROWSER=none npm start",
		"GH_PAGER=cat gh pr list",
		"echo x > ~/.config/gh/notes.txt",
	)
	rs.allow("main", "secrets",
		"docker build -t app .",
		"docker buildx build --platform linux/amd64 -t app .",
		"docker build - < Dockerfile",
	)
	rs.allow("", "secrets",
		"docker build -t app src",
		"docker build -f - . <<< $'FROM alpine\\nCOPY src /app/src\\nCOPY --from=golang:1 /usr/local/go /go'",
		"docker run -v ./src:/src alpine ls",
	)
	rs.allow("", "database-reset",
		"alembic -c alembic.ini upgrade head",
		"alembic -c alembic.ini downgrade -1",
		"supabase --workdir x db reset",
		"supabase db push",
		"prisma migrate dev",
	)
	rs.allow("", "self-protection", "lefthook install", "lefthook run pre-commit", "pre-commit run --all-files", "pre-commit install")
}

// TestGitRmTracked runs git rm and git mv against a real index, where a
// glob, a magic pathspec, or a folder matches a protected tracked file.
func TestGitRmTracked(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	dir := f.dirs["main"]
	write(t, filepath.Join(dir, "conf", ".claude", "settings.json"), "{}\n")

	if out, err := exec.CommandContext(t.Context(), "git", "-C", dir, "add", ".claude", ".githooks", "conf", "src").CombinedOutput(); err != nil {
		t.Fatalf("git add: %v\n%s", err, out)
	}

	for _, r := range []struct{ cmd, reason string }{
		{"git rm '*.json'", "git rm deletes .claude/settings.json"},
		{"git rm ':(glob)**/pre-commit'", "git rm deletes .githooks/pre-commit"},
		{"git rm -r conf", "git rm deletes conf/.claude/settings.json"},
		// A file system that folds case matches the pathspec itself.
		{"git rm ':(icase)CONF/.CLAUDE/SETTINGS.JSON'", "(Claude Code settings)"},
		{"git mv conf elsewhere", "git mv"},
		{"cd src && git rm -r ':/conf'", "conf/.claude/settings.json"},
		{"git rm '*.go'", ""},
		{"git rm -r src", ""},
		{"git mv src lib", ""},
	} {
		t.Run(r.cmd, func(t *testing.T) {
			t.Parallel()

			v := guard.Check(t.Context(), r.cmd, guard.Options{Cwd: dir, Home: f.home, Guard: f.guard})

			switch {
			case r.reason == "" && !v.Allowed:
				t.Errorf("blocked by [%s] %s, want allowed", v.Family, v.Reason)
			case r.reason != "" && (v.Family != "self-protection" || !strings.Contains(v.Reason, r.reason)):
				t.Errorf("got allowed=%v [%s] %q, want [self-protection] containing %q", v.Allowed, v.Family, v.Reason, r.reason)
			}
		})
	}

	// Whenever git itself matches a protected file, git rm is refused: the
	// guard's loose match may refuse more, never less.
	protected := []string{".claude/settings.json", ".githooks/pre-commit", "conf/.claude/settings.json"}
	for _, spec := range []string{
		"*.json", "**/settings.json", ":(glob)**/*.json", ":(glob)conf/**", ":(icase)*SETTINGS*", "c?nf", "[c]onf",
		"[[:alpha:]]onf", ":(literal)conf", ":(top).githooks/pre-*", "*/.claude/*", ":(attr:!binary)", ":!src", "\\.githooks",
	} {
		t.Run("git rm "+spec, func(t *testing.T) {
			t.Parallel()

			out, err := exec.CommandContext(t.Context(), "git", "-C", dir, "ls-files", "-z", "--", spec).Output()
			if err != nil {
				t.Fatal(err)
			}

			hit := slices.ContainsFunc(strings.Split(string(out), "\x00"), func(name string) bool { return slices.Contains(protected, name) })
			if v := guard.Check(t.Context(), "git rm --dry-run '"+spec+"'", guard.Options{Cwd: dir, Home: f.home, Guard: f.guard}); hit && v.Allowed {
				t.Errorf("allowed, but git matches a protected file:\n%q", out)
			}
		})
	}
}

// TestLookupsRunNoHooks checks that the git commands the guard runs to look
// things up do not run the repository's core.fsmonitor hook.
func TestLookupsRunNoHooks(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	dir := f.dirs["main"]
	marker := filepath.Join(f.root, "fsmonitor-ran")
	hook := filepath.Join(f.root, "fsmonitor.sh")
	write(t, hook, "#!/bin/sh\ntouch "+marker+"\n")

	if err := os.Chmod(hook, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, args := range [][]string{{"add", "src"}, {"config", "core.fsmonitor", hook}} {
		if out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	if err := os.Remove(marker); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}

	for _, cmd := range []string{"git stash -u", "git rm '*.go'"} {
		guard.Check(t.Context(), cmd, guard.Options{Cwd: dir, Home: f.home, Guard: f.guard})
	}

	if _, err := os.Stat(marker); err == nil {
		t.Error("a git lookup ran core.fsmonitor")
	}
}

// TestMountScanBudget checks that a docker mount or build context with more
// entries than the guard scans is blocked, not let through unread.
func TestMountScanBudget(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	big := filepath.Join(f.root, "big")
	write(t, filepath.Join(big, "sub", ".env"), "API_TOKEN=x\n")

	for i := range 20001 {
		write(t, filepath.Join(big, "f"+strconv.Itoa(i)), "")
	}

	for _, cmd := range []string{
		"docker run -v " + big + ":/b alpine ls",
		"docker build --build-context b=" + big + " -f - . <<< $'FROM alpine\\nCOPY --from=b . /b'",
	} {
		v := guard.Check(t.Context(), cmd, guard.Options{Cwd: f.dirs["feat"], Home: f.home, Guard: f.guard})
		if v.Allowed || v.Family != "secrets" || !strings.Contains(v.Reason, "too large") {
			t.Errorf("%s: got allowed=%v [%s] %q, want [secrets] too large", cmd, v.Allowed, v.Family, v.Reason)
		}
	}
}
