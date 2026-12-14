package guard

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const readInstead = "; read a template such as .env.example, or ask the user"

// The secret files. guard/README.md lists the same names; a test keeps
// them in step.
var (
	// safeSuffixes mark templates such as .env.example, which hold no secrets.
	safeSuffixes = []string{".example", ".sample", ".template", ".dist"}
	// secretStems hold secrets alone or with a suffix, such as .env.local.
	secretStems = []string{".env", ".dev.vars"}
	secretExts  = []string{".pem", ".key", ".p12", ".pfx", ".p8", ".jks", ".keystore", ".tfvars", ".tfstate", ".tfstate.backup", ".ppk"}
	secretNames = []string{
		".netrc", ".git-credentials", ".pgpass", ".npmrc", ".pypirc", ".vault-token", "credentials.json", "kubeconfig",
		".envrc", "id_rsa", "id_dsa", "id_ecdsa", "id_ed25519", "id_ecdsa_sk", "id_ed25519_sk", "credentials.tfrc.json",
		"application_default_credentials.json", ".my.cnf", ".s3cfg",
	}
	// secretSuffixes are path endings that hold secrets in any folder:
	// Claude Code's login (code.claude.com/docs/en/authentication) and
	// Codex's (codex-rs/login/src/auth/storage.rs at rust-v0.177.4) too.
	secretSuffixes = []string{
		"/.aws/credentials", "/.docker/config.json", "/.kube/config", "/.config/gh/hosts.yml", "/.cargo/credentials.toml",
		"/.cargo/credentials", "/.gem/credentials", "/.claude/.credentials.json", "/.codex/auth.json",
	}
	// sshPublic are the files in an .ssh folder that hold no private key;
	// any other file there may be one, except *.pub and *.conf files and
	// those in config.d or conf.d.
	sshPublic = []string{"config", "known_hosts", "known_hosts.old", "authorized_keys", "authorized_keys2", "allowed_signers"}
	// homeSecrets are folders in the home folder that hold secrets.
	homeSecrets = []string{".gnupg", ".password-store", ".config/gcloud", ".aws/sso", ".aws/cli"}
	// A glob that matches one of secretSamples and none of plainSamples
	// picks secret files, as .env* and *.pem do.
	secretSamples = []string{
		".env", ".env.local", ".env.production", ".dev.vars", "id_rsa", "id_ed25519", "server.pem", "server.key",
		"cert.p12", "prod.tfvars", "terraform.tfstate", ".netrc", ".git-credentials", "credentials.json",
		"service-account.json", "kubeconfig",
	}
	plainSamples = []string{
		"main.go", "README.md", "Makefile", "index.ts", ".gitignore", "a", "x.txt", "package.json", "config.yaml",
		"src", "server.go", "service.go", "setup.py", "cert.go", "credits.txt",
	}
)

// isSecretName reports whether a file with this base name holds secrets.
func isSecretName(base string) bool {
	lower := strings.ToLower(base)
	if slices.ContainsFunc(safeSuffixes, func(s string) bool { return strings.HasSuffix(lower, s) }) {
		return false
	}

	return slices.Contains(secretNames, lower) ||
		slices.ContainsFunc(secretStems, func(s string) bool { return lower == s || strings.HasPrefix(lower, s+".") }) ||
		strings.HasPrefix(lower, "service-account") && strings.HasSuffix(lower, ".json") ||
		slices.ContainsFunc(secretExts, func(ext string) bool { return strings.HasSuffix(lower, ext) })
}

// secretPath reports whether p names a secret file by its name, its
// ending, or its folder.
func secretPath(home, p string) bool {
	p = strings.ToLower(filepath.ToSlash(p))
	base := path.Base(p)
	segs := strings.Split(p, "/")

	if isSecretName(base) || slices.Contains(segs, ".secrets") ||
		slices.ContainsFunc(secretSuffixes, func(s string) bool { return strings.HasSuffix("/"+p, s) }) {
		return true
	}

	if i := slices.Index(segs, ".ssh"); i >= 0 && i < len(segs)-1 && sshPrivate(segs[i+1:]) {
		return true
	}

	home = strings.ToLower(filepath.ToSlash(home))

	return home != "" && slices.ContainsFunc(homeSecrets, func(s string) bool { return within(p, home+"/"+s) })
}

func sshPrivate(rel []string) bool {
	base := rel[len(rel)-1]
	if strings.HasSuffix(base, ".pub") || strings.HasSuffix(base, ".conf") || slices.Contains(sshPublic, base) {
		return false
	}

	return !slices.ContainsFunc(rel[:len(rel)-1], func(d string) bool { return d == "config.d" || d == "conf.d" })
}

// isSecret reports whether p, relative to dir, is a secret file or a link
// to one.
func (c *checker) isSecret(dir, p string) bool {
	if p == "" {
		return false
	}

	full := abs(dir, p)
	if full == "" {
		return secretPath(c.home, p)
	}

	return secretPath(c.home, full) || secretPath(c.home, realPath(full))
}

// picksSecrets reports whether a glob picks out secret files by name, such
// as .env* or *.pem, rather than matching every file. With dots set, * also
// matches a leading dot, as in ripgrep's globs.
func picksSecrets(pattern string, dots bool) bool {
	base := path.Base(pattern)
	match := func(n string) bool {
		ok, err := path.Match(strings.ReplaceAll(base, "[!", "[^"), n)

		return err == nil && ok && (dots || !strings.HasPrefix(n, ".") || strings.HasPrefix(base, "."))
	}

	return !slices.ContainsFunc(plainSamples, match) && slices.ContainsFunc(secretSamples, match)
}

// noRead are programs that take file names without printing the files.
var noRead = []string{
	"ls", "stat", "test", "[", "rm", "touch", "chmod", "source", ".", "echo", "printf", "mkdir", "file", "wc", "ssh",
	"ssh-add", "ssh-keygen", "dotenv", "dotenv-cli", "dotenvx", "direnv",
}

// readsSecret blocks a command whose operand, or the value attached to a
// short option, names a secret file, as cat .env, curl -d@.env, and git
// show HEAD:.env do.
func (c *checker) readsSecret(k *call) error {
	name, a := k.name(), k.args()

	switch {
	case slices.Contains(noRead, name):
		return nil
	case name == "cp" || name == "mv" || name == "ln" || name == "install":
		return c.copiesSecret(k)
	case name == "git":
		a = gitReads(a)
	}

	values := strings.Fields(map[string]string{"grep": grepValues, "egrep": grepValues, "fgrep": grepValues, "rg": rgValues}[name])
	if len(values) > 0 && flag(a, "clLq", "efmABCdDgtTMjEr", "--count", "--files-with-matches", "--files-without-match", "--quiet") {
		return nil // prints counts or names, not lines
	}

	pattern := len(values) > 0 && !flag(a, "ef", "", "--regexp", "--file")
	opts := true

	for i := 0; i < len(a); i++ {
		w := a[i]
		s := w.s

		switch {
		case !w.known:
			continue
		case opts && s == "--":
			opts = false

			continue
		case opts && (slices.Contains(values, s) || s == "--env-file"):
			// --env-file loads the file into the environment, as source does.
			i++

			continue
		case opts && strings.HasPrefix(s, "--"):
			continue
		case opts && strings.HasPrefix(s, "-"):
			s = strings.TrimLeft(s[min(2, len(s)):], "=")
		case pattern:
			pattern = false

			continue
		}

		// curl reads @file and name=@file, and git rev:path.
		s = s[strings.LastIndex(s, "@")+1:]
		if name == "git" {
			s = s[strings.Index(s, ":")+1:]
		}

		if c.isSecret(k.dir, s) || len(w.pats) > 0 && slices.Contains(w.pats, s) && picksSecrets(s, false) {
			return deny(famSecrets, "%s reads %s, a secret file, and puts its values in the output%s", name, w.s, readInstead)
		}
	}

	return nil
}

// gitReads returns the words of a git command that prints the content of
// the files it names: show, diff, blame, grep, cat-file, and log -p.
func gitReads(a []word) []word {
	ops := operands(a, strings.Join(gitGlobals, " "))

	switch {
	case len(ops) == 0:
		return nil
	case slices.Contains([]string{"show", "diff", "blame", "grep", "cat-file"}, ops[0].s),
		ops[0].s == "log" && flag(a, "pu", "", "--patch"):
		return a
	}

	return nil
}

// copiesSecret blocks cp, mv, ln, and install of a secret file to a name
// that does not mark it as one.
func (c *checker) copiesSecret(k *call) error {
	ops := operands(k.args(), "-S --suffix -m --mode -o --owner -g --group -t --target-directory")
	if len(ops) < 2 {
		return nil
	}

	dst := ops[len(ops)-1]
	if t, ok := optValue(k.args(), "-t"); ok {
		dst, ops = t, append(ops, t)
	}

	for _, src := range ops[:len(ops)-1] {
		if !src.known || !c.isSecret(k.dir, src.s) {
			continue
		}

		to := dst.s
		if isDir(abs(k.dir, to)) {
			to = filepath.Join(to, filepath.Base(src.s))
		}

		if !dst.known || !secretPath(c.home, to) {
			return deny(famSecrets, "%s %s to %s gives a secret file a name that no longer marks it; keep the copy secret-named, such as .env.backup, or ask the user", k.name(), src.s, dst.s)
		}
	}

	return nil
}

// printVars blocks printenv with no name and a bare set, which print every
// variable, tokens included.
func (c *checker) printVars(k *call) error {
	if k.name() == "printenv" && len(operands(k.args(), "")) == 0 || k.name() == "set" && len(k.args()) == 0 {
		return deny(famSecrets, "%s prints every variable, tokens included; print one variable by name", k.name())
	}

	return nil
}

// credential blocks the 1Password, Vault, and macOS keychain commands that
// print a secret: op read, vault kv get and read, and security
// find-*-password with -w or -g (security(1)).
func (c *checker) credential(k *call) error {
	ops := strings.Fields(strings.ToLower(knownWords(operands(k.args(), ""))))
	name := k.name()

	if name == "op" && seq(ops, "read") || name == "vault" && seq(ops, "kv get|read") ||
		name == "security" && len(ops) > 0 && strings.HasPrefix(ops[0], "find-") && strings.HasSuffix(ops[0], "-password") &&
			flag(k.args(), "wg", "acCDjlrstdPpG") {
		return deny(famSecrets, "%s %s prints a secret; use it without printing it, or ask the user", name, strings.Join(ops, " "))
	}

	return nil
}

// grepValues and rgValues are the options of grep and ripgrep whose
// value is the next word (grep --help, rg --help).
const (
	grepValues = "-e -f -m -A -B -C -d -D --regexp --file --max-count --after-context --before-context --context " +
		"--directories --devices --include --exclude --exclude-dir --exclude-from --label --binary-files --group-separator"
	rgValues = "-e -f -g -t -T -m -A -B -C -M -j -d -E -r --regexp --file --glob --iglob --type --type-not --max-count " +
		"--after-context --before-context --context --max-columns --threads --max-depth --encoding --replace --pre " +
		"--pre-glob --sort --sortr --type-add --type-clear --ignore-file --max-filesize --engine --color --colors " +
		"--path-separator --context-separator --field-match-separator --field-context-separator --dfa-size-limit " +
		"--regex-size-limit --hyperlink-format --generate --hostname-bin"
	maxWalk = 20000
)

// search blocks a recursive grep, or an rg, that reads a secret file.
// Plain rg skips hidden files and what .gitignore lists (ripgrep
// GUIDE.md, Automatic filtering); grep -r reads both. With no path, rg
// searches its input when that is not a terminal (ripgrep 16.0.0
// crates/core/flags/hiargs.rs:1153-1180), but grep -r searches the
// working directory (gnu.org/software/grep/manual/grep.html, -r).
func (c *checker) search(k *call) error {
	a, rg := k.args(), k.name() == "rg"
	roots := searchRoots(k, rg)
	us := 0

	for _, w := range a {
		if len(w.s) > 1 && w.s[0] == '-' && w.s[1] != '-' {
			us += strings.Count(strings.SplitN(w.s, "e", 2)[0], "u")
		}
	}

	hidden := !rg || us >= 2 || flag(a, ".", "efgtTmABCMjdEr", "--hidden")
	ignore := rg && us == 0 && !hasWord(a, "--no-ignore", "--no-ignore-vcs") // rg --help
	skip := searchFilter(a, rg)

	for _, root := range roots {
		p := abs(k.dir, root.s)
		if !root.known || p == "" {
			continue
		}

		found, over := c.reach(p, hidden, skip)
		if over {
			return deny(famSecrets, "%s searches more than %d files under %s; narrow it to the folders you mean", k.name(), maxWalk, root.s)
		}

		if ignore && len(found) > 0 {
			found = c.notIgnored(p, found)
		}

		if len(found) > 0 {
			return deny(famSecrets, "%s reads %s, a secret file; exclude it with %s, or search the folders you mean",
				k.name(), filepath.Join(root.s, found[0]), exclude(rg, filepath.Base(found[0])))
		}
	}

	return nil
}

// searchRoots returns the folders and files a recursive grep or an rg
// searches, or none when it searches only its input or by file type.
func searchRoots(k *call, rg bool) []word {
	a, values := k.args(), grepValues
	if rg {
		values = rgValues
	}

	ops := operands(a, values)
	if !flag(a, "ef", "", "--regexp", "--file") && !hasPrefixWord(a, "--regexp=", "--file=") && len(ops) > 0 {
		ops = ops[1:] // the pattern
	}

	switch {
	case !rg && !flag(a, "rR", "efmABCdD", "--recursive", "--dereference-recursive"):
		return nil
	case rg && (hasWord(a, "--files", "--type-list", "-t", "--type") || hasPrefixWord(a, "-t", "--type=")):
		// --files lists names; a type picks files by extension, which the
		// guard does not read.
		return nil
	case len(ops) == 0 && rg && k.stdin:
		return nil
	case len(ops) == 0:
		return []word{{s: ".", known: true}}
	}

	return ops
}

func exclude(rg bool, name string) string {
	if rg {
		return "-g '!" + name + "'"
	}

	return "--exclude=" + name
}

// searchFilter returns whether a search skips a file or folder by the
// globs of grep's --include, --exclude, and --exclude-dir, or rg's -g. In
// rg the last matching glob decides, and a ! glob excludes.
func searchFilter(a []word, rg bool) func(rel, base string, dir bool) bool {
	var globs, excludes, dirs, includes []string

	for i, w := range a {
		for _, opt := range []string{"-g", "--glob", "--iglob", "--exclude", "--exclude-dir", "--include"} {
			v, ok := strings.CutPrefix(w.s, opt+"=")
			if !ok && w.s == opt && i+1 < len(a) {
				v, ok = a[i+1].s, true
			} else if !ok && opt == "-g" && strings.HasPrefix(w.s, "-g") && len(w.s) > 2 {
				v, ok = w.s[2:], true
			}

			switch {
			case !ok:
			case opt == "--exclude":
				excludes = append(excludes, v)
			case opt == "--exclude-dir":
				dirs = append(dirs, v)
			case opt == "--include":
				includes = append(includes, v)
			default:
				globs = append(globs, v)
			}
		}
	}

	if rg {
		return func(rel, base string, dir bool) bool { return rgSkips(globs, rel, base, dir) }
	}

	return func(rel, base string, dir bool) bool {
		matches := func(g string) bool { return globMatch(g, rel, base) }
		if dir {
			return slices.ContainsFunc(dirs, matches)
		}

		return slices.ContainsFunc(excludes, matches) || len(includes) > 0 && !slices.ContainsFunc(includes, matches)
	}
}

func rgSkips(globs []string, rel, base string, dir bool) bool {
	skip := !dir && slices.ContainsFunc(globs, func(g string) bool { return !strings.HasPrefix(g, "!") })
	for _, g := range globs {
		pat, neg := strings.CutPrefix(g, "!")
		if (neg || !dir) && globMatch(pat, rel, base) {
			skip = neg
		}
	}

	return skip
}

// globMatch matches a gitignore-style glob, where * also matches a leading
// dot, against a path relative to the search root or its base name.
func globMatch(g, rel, base string) bool {
	g = strings.TrimPrefix(g, "**/")
	name := base
	if strings.Contains(g, "/") {
		name = rel
	}

	ok, err := path.Match(g, name)

	return err == nil && ok
}

// reach walks root and returns the secret files a search reads, relative
// to root, and true when there are more than maxWalk entries to read. It
// skips .git and node_modules, and hidden entries unless hidden is set,
// and does not follow links to folders.
func (c *checker) reach(root string, hidden bool, skip func(rel, base string, dir bool) bool) ([]string, bool) {
	if !isDir(root) {
		if _, err := os.Stat(root); err == nil && secretPath(c.home, root) {
			return []string{"."}, false
		}

		return nil, false
	}

	var found []string

	queue, n := []string{"."}, 0
	for len(queue) > 0 {
		dir := queue[0]
		queue = queue[1:]

		entries, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			continue
		}

		for _, e := range entries {
			if n++; n > maxWalk {
				return found, true
			}

			name, rel := e.Name(), path.Join(dir, e.Name())

			switch {
			case !hidden && strings.HasPrefix(name, "."), skip(rel, name, e.IsDir()):
			case e.IsDir() && name != ".git" && name != "node_modules":
				queue = append(queue, rel)
			case !e.IsDir() && secretPath(c.home, filepath.Join(root, rel)):
				found = append(found, rel)
			}
		}
	}

	return found, false
}

// notIgnored returns the files of found, relative to root, that .gitignore
// does not list, as git check-ignore reads it. Outside a repository
// nothing is ignored.
func (c *checker) notIgnored(root string, found []string) []string {
	if !isDir(root) {
		if len(c.notIgnored(filepath.Dir(root), []string{filepath.Base(root)})) == 0 {
			return nil
		}

		return found
	}

	ignored := strings.Split(string(c.git(root, strings.Join(found, "\x00"), true)), "\x00")

	return slices.DeleteFunc(found, func(f string) bool { return slices.Contains(ignored, f) })
}

// fileTool checks a Claude Code file tool.
func (c *checker) fileTool(tool, p, glob string) error {
	if strings.HasPrefix(p, "~/") {
		p = filepath.Join(c.home, p[2:])
	}

	switch strings.ToLower(tool) {
	case "read", "notebookread", "grep":
		if c.isSecret(c.start, p) {
			return deny(famSecrets, "%s of %s, a secret file, puts its values in the conversation%s", tool, p, readInstead)
		}
	}

	if strings.EqualFold(tool, "grep") && glob != "" && picksSecrets(glob, true) {
		return deny(famSecrets, "Grep with glob %s picks secret files; search other files, or ask the user", glob)
	}

	return nil
}

func hasPrefixWord(a []word, prefixes ...string) bool {
	return slices.ContainsFunc(a, func(w word) bool {
		return slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(w.s, p) && w.s != p })
	})
}

func knownWords(a []word) string {
	var b strings.Builder

	for _, w := range a {
		if w.known {
			b.WriteString(w.s + " ")
		}
	}

	return b.String()
}
