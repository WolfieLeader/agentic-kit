package guard

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// repo is where a repository keeps its files: the work tree's top, the
// git directory, and the common directory a linked worktree shares.
type repo struct{ top, gitDir, common string }

// findRepo finds the repository that holds dir, following the .git file
// of a linked worktree (gitrepository-layout(5)).
func findRepo(dir string) (repo, bool) {
	for d := dir; d != "" && d != "."; d = filepath.Dir(d) {
		g := filepath.Join(d, ".git")
		if fi, err := os.Stat(g); err == nil && fi.IsDir() {
			return repo{top: d, gitDir: g, common: g}, true
		}

		if text, ok := readSmall(g); ok {
			if gd, found := strings.CutPrefix(strings.TrimSpace(text), "gitdir:"); found {
				r := repo{top: d, gitDir: abs(d, strings.TrimSpace(gd))}
				r.common = r.gitDir
				if cd, ok := readSmall(filepath.Join(r.gitDir, "commondir")); ok {
					r.common = abs(r.gitDir, strings.TrimSpace(cd))
				}

				return r, true
			}
		}

		if d == filepath.Dir(d) {
			break
		}
	}

	return repo{}, false
}

// readSmall reads the start of one of git's small files, such as HEAD.
func readSmall(p string) (string, bool) {
	f, err := os.Open(filepath.Clean(p))
	if err != nil {
		return "", false
	}

	b, err := io.ReadAll(io.LimitReader(f, 4096))
	err = errors.Join(err, f.Close())

	return string(b), err == nil
}

// branch returns the branch checked out in dir, "" when HEAD is detached,
// and false when the guard cannot tell.
func (c *checker) branch(dir string) (string, bool) {
	r, ok := findRepo(dir)
	if !ok {
		return "", false
	}

	head, ok := readSmall(filepath.Join(r.gitDir, "HEAD"))
	if !ok {
		return "", false
	}

	ref, sym := strings.CutPrefix(strings.TrimSpace(head), "ref:")
	if !sym {
		return "", true
	}

	return strings.TrimPrefix(strings.TrimSpace(ref), "refs/heads/"), true
}

// isDefault reports whether branch is main, master, or a branch a remote's
// HEAD points at, as git clone and git remote set-head record it in
// refs/remotes/<remote>/HEAD.
func isDefault(dir, branch string) bool {
	if branch == "main" || branch == "master" {
		return true
	}

	r, ok := findRepo(dir)
	if !ok {
		return false
	}

	heads, err := filepath.Glob(filepath.Join(r.common, "refs", "remotes", "*", "HEAD"))
	if err != nil {
		return false
	}

	for _, h := range heads {
		text, _ := readSmall(h)
		remote := filepath.Base(filepath.Dir(h))
		if strings.TrimSpace(text) == "ref: refs/remotes/"+remote+"/"+branch {
			return true
		}
	}

	return false
}

// gitGlobals are git's options before the subcommand whose value is the
// next word (git.c handle_options).
var gitGlobals = []string{"-C", "-c", "--git-dir", "--work-tree", "--namespace", "--config-env", "--shallow-file", "--attr-source"}

const letHooksRun = "let the hooks run and fix what they report"

// hookEnv blocks the variables that turn the repository's hooks off: husky's
// HUSKY=0 (typicode.github.io/husky/how-to.html#skipping-git-hooks),
// lefthook's LEFTHOOK=0 or false (lefthook.dev/usage/envs/LEFTHOOK.html),
// and core.hooksPath set through GIT_CONFIG_KEY_<n> or
// GIT_CONFIG_PARAMETERS (git(1) ENVIRONMENT).
func hookEnv(vars map[string]string) error {
	if vars["HUSKY"] == "0" || vars["LEFTHOOK"] == "0" || vars["LEFTHOOK"] == "false" {
		return deny(famGit, "HUSKY=0 and LEFTHOOK=0 turn the git hooks off; %s", letHooksRun)
	}

	for name, v := range vars {
		if strings.HasPrefix(name, "GIT_CONFIG_KEY_") && strings.EqualFold(v, "core.hooksPath") ||
			name == "GIT_CONFIG_PARAMETERS" && strings.Contains(strings.ToLower(v), "core.hookspath") {
			return deny(famGit, "%s sets core.hooksPath, which skips the repository's hooks; %s", name, letHooksRun)
		}
	}

	return nil
}

// hooksPathKey reports whether a -c value, known or not, sets
// core.hooksPath.
func hooksPathKey(s string) bool {
	key, _, _ := strings.Cut(s, "=")

	return strings.Contains(strings.ToLower(key), "core.hookspath")
}

// gitCmd checks a git command.
func (c *checker) gitCmd(k *call) error {
	a, dir := k.args(), k.dir

	i := 0
	for ; i < len(a) && strings.HasPrefix(a[i].s, "-"); i++ {
		s := a[i].s
		if v, ok := strings.CutPrefix(s, "--config-env="); ok && hooksPathKey(v) {
			return deny(famGit, "git --config-env core.hooksPath skips the repository's hooks; %s", letHooksRun)
		}

		if !slices.Contains(gitGlobals, s) || i+1 >= len(a) {
			continue
		}

		i++

		switch v := a[i]; {
		case s == "-C" && v.known:
			dir = abs(dir, v.s)
		case s == "-C":
			dir = ""
		case (s == "-c" || s == "--config-env") && hooksPathKey(v.s):
			return deny(famGit, "git %s core.hooksPath=… skips the repository's hooks; %s", s, letHooksRun)
		}
	}

	if i >= len(a) || !a[i].known {
		return nil
	}

	sub, rest := a[i].s, a[i+1:]
	if hasWord(rest, "--no-verify") {
		return deny(famGit, "git %s --no-verify skips the hooks; %s", sub, letHooksRun)
	}

	return c.gitSub(dir, sub, rest)
}

func (c *checker) gitSub(dir, sub string, a []word) error {
	ops := operands(a, "")

	switch {
	case sub == "push":
		return c.push(dir, a)
	case sub == "commit" && flag(a, "n", "mFCctSu"):
		// -n is --no-verify for git commit, but --dry-run for push and
		// --no-stat for merge (git-commit(1), git-push(1), git-merge(1)).
		return deny(famGit, "git commit -n is --no-verify, which skips the hooks; %s", letHooksRun)
	case sub == "reset" && hasWord(a, "--hard"):
		return deny(famGit, "git reset --hard discards uncommitted work; commit or stash it first, or use git reset --soft")
	case sub == "clean" && flag(a, "f", "e", "--force"):
		return deny(famGit, "git clean -f deletes untracked files; run git clean -n and delete the files you mean by name")
	case sub == "branch" && (flag(a, "D", "u") || flag(a, "d", "u", "--delete") && flag(a, "f", "u", "--force")):
		return deny(famGit, "git branch -D deletes a branch even with unmerged work; merge it first, or use git branch -d")
	case sub == "stash" && len(ops) > 0 && (ops[0].s == "drop" || ops[0].s == "clear"):
		return deny(famGit, "git stash %s deletes stashed work; apply it first, or ask the user", ops[0].s)
	case sub == "restore" && (!flag(a, "S", "s", "--staged") || flag(a, "W", "s", "--worktree")):
		// Without --staged, restore overwrites the working tree (git-restore(1)).
		return deny(famGit, "git restore discards uncommitted changes in the working tree; commit or stash them first, or unstage with git restore --staged")
	case sub == "checkout":
		return checkout(dir, a)
	case sub == "config":
		return gitConfig(a)
	case sub == "add":
		return c.gitAdd(dir, a)
	}

	return nil
}

// checkout blocks git checkout of paths, which overwrites their uncommitted
// changes: anything after --, ".", or a file that exists.
func checkout(dir string, a []word) error {
	if i := slices.IndexFunc(a, func(w word) bool { return w.s == "--" }); i >= 0 && i+1 < len(a) {
		return deny(famGit, "git checkout -- <path> discards uncommitted changes to %s; commit or stash them first", a[i+1].s)
	}

	for _, w := range operands(a, "-b -B --orphan --conflict") {
		if fi, err := os.Stat(abs(dir, w.s)); w.known && (w.s == "." || err == nil && !fi.IsDir()) {
			return deny(famGit, "git checkout %s discards uncommitted changes to it; commit or stash them first", w.s)
		}
	}

	return nil
}

// gitConfig blocks git config that sets or unsets core.hooksPath, and lets
// it be read.
func gitConfig(a []word) error {
	i := slices.IndexFunc(a, func(w word) bool { return strings.EqualFold(w.s, "core.hooksPath") })
	if i < 0 {
		return nil
	}

	if i+1 < len(a) || hasWord(a, "--unset", "--unset-all", "unset", "set", "--add", "--replace-all") {
		return deny(famGit, "git config core.hooksPath changes which hooks run; %s", letHooksRun)
	}

	return nil
}

// push checks git push: no force, no push or delete of the default
// branch, and no push of every branch (git-push(1)).
func (c *checker) push(dir string, a []word) error {
	if hasWord(a, "--all", "--mirror", "--branches") {
		return deny(famGit, "git push --all and --mirror push the default branch too; push one branch by name")
	}

	ops := operands(a, "--repo --receive-pack --exec -o --push-option --recurse-submodules")

	var refs []word
	if len(ops) > 1 {
		refs = ops[1:]
	}

	if flag(a, "n", "o", "--dry-run") {
		return nil
	}

	if flag(a, "f", "o", "--force") || slices.ContainsFunc(refs, func(w word) bool { return strings.HasPrefix(w.s, "+") }) {
		return deny(famGit, "git push --force can overwrite others' commits; use --force-with-lease")
	}

	del := flag(a, "d", "o", "--delete")

	switch {
	case len(refs) == 0 && hasWord(a, "--tags"):
		// --tags is the refspec refs/tags/*, so no branch is pushed
		// (builtin/push.c, cmd_push).
		return nil
	case len(refs) == 0:
		refs = []word{{s: "HEAD", known: true}}
	}

	for _, r := range refs {
		if err := c.pushRef(dir, r, del); err != nil {
			return err
		}
	}

	return nil
}

// pushRef blocks a refspec that pushes to or deletes the default branch.
func (c *checker) pushRef(dir string, r word, del bool) error {
	if !r.known {
		return deny(famGit, "cannot read the branch git push %s pushes to; name the branch", r.s)
	}

	src, dst, colon := strings.Cut(r.s, ":")
	if !colon || del {
		dst = r.s
	}

	dst = strings.TrimPrefix(dst, "refs/heads/")
	if dst == "HEAD" || dst == "@" {
		b, ok := c.branch(dir)
		if !ok {
			return deny(famGit, "cannot tell which branch git push pushes; name it, as in git push origin <branch>")
		}

		dst = b
	}

	if dst == "" || !isDefault(dir, dst) {
		return nil
	}

	verb := "pushes to"
	if del || colon && src == "" {
		verb = "deletes"
	}

	return deny(famGit, "git push %s %s, the default branch; push a feature branch and open a pull request", verb, dst)
}

// gitAdd blocks staging a secret file: one named, or one git add -A, ".",
// or a folder would pick up because .gitignore does not list it.
func (c *checker) gitAdd(dir string, a []word) error {
	ops := operands(a, "--chmod --pathspec-from-file")
	for _, w := range ops {
		if w.known && c.isSecret(dir, w.s) {
			return deny(famSecrets, "git add stages %s, a secret file; list it in .gitignore and stage other files by name", w.s)
		}
	}

	r, ok := findRepo(dir)
	if !ok || flag(a, "u", "", "--update") {
		return nil
	}

	var roots []string

	for _, w := range ops {
		if p := abs(dir, w.s); w.known && p != "" && isDir(p) {
			roots = append(roots, p)
		}
	}

	if len(ops) == 0 && flag(a, "A", "", "--all") {
		roots = append(roots, r.top)
	}

	if len(roots) == 0 {
		return nil
	}

	for f := range strings.SplitSeq(string(c.git(r.top, "", false)), "\x00") {
		p := filepath.Join(r.top, f)
		if f == "" || !secretPath(c.home, p) {
			continue
		}

		if slices.ContainsFunc(roots, func(root string) bool { return within(p, root) }) {
			return deny(famSecrets, "git add would stage %s, a secret file that .gitignore does not list; add it to .gitignore first", f)
		}
	}

	return nil
}

func isDir(p string) bool {
	fi, err := os.Stat(p)

	return err == nil && fi.IsDir()
}

// within reports whether p is root or under it.
func within(p, root string) bool {
	return p == root || root == "/" || strings.HasPrefix(p, root+string(filepath.Separator))
}
