package guard_test

import (
	"os"
	"path/filepath"
	"testing"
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
