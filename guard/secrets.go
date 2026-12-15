package guard

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const readInstead = "; read a template such as .env.example, or ask the user"

// The secret files. guard/README.md lists the same names; a test keeps
// them in step.
var (
	// safeSuffixes mark templates such as .env.example, which hold no secrets.
	safeSuffixes = []string{".example", ".sample", ".template", ".dist", ".tpl"}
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

// unshared reports whether p, relative to dir, is a secret file that not
// everyone who has its repository already has: see shared. A file it
// lets by is noted, so that run can block the read when the command can
// change the file first.
func (c *checker) unshared(k *call, by, p string) bool {
	if !c.isSecret(k.dir, p) {
		return false
	}

	if !c.shared(k.dir, p) {
		return true
	}

	c.sharedReads = append(c.sharedReads, sharedRead{k: k, by: by, p: p, path: abs(k.dir, p)})

	return false
}

// sharedRead is a read of a secret file that its repository shares, by
// the call k: by is its program, or "" for a redirect.
type sharedRead struct {
	k           *call
	by, p, path string
}

// shared reports whether the file at p, relative to dir, holds after links
// the bytes its repository's HEAD commits, which everyone who has the
// repository already has. A change since the commit, a file that is only
// staged, untracked, or ignored, and one a clean filter changes on its way
// in, as git-crypt's does, fail; so does any path git cannot answer for.
// hash-object --no-filters hashes the bytes on disk as they are
// (git-hash-object(1)), and HEAD:./name names the committed file in the
// folder git runs in (gitrevisions(7)). Only the kinds a project commits
// on purpose pass, and none in a repository whose top is the home folder,
// which holds the user's own keys.
func (c *checker) shared(dir, p string) bool {
	full := abs(dir, p)
	if full == "" {
		return false
	}

	real := realPath(full)
	r, ok := findRepo(filepath.Dir(real))

	if !ok || r.top == c.home || r.top == realPath(c.home) || !c.shareable(full) || !c.shareable(real) {
		return false
	}

	d, name := filepath.Split(real)
	head, committed := c.git(d, "rev-parse", "--verify", "--quiet", "--end-of-options", "HEAD:./"+name)
	disk, read := c.git(d, "hash-object", "--no-filters", "--", name)

	return committed && read && head == disk
}

// shareable reports whether p is a kind of secret file that projects
// commit on purpose, as fixtures and settings: .env files, .npmrc,
// .envrc, and .pem, .key, and .tfvars files, outside a folder, such as
// .ssh or .secrets, that marks every file in it secret.
func (c *checker) shareable(p string) bool {
	base := strings.ToLower(filepath.Base(p))
	kind := base == ".npmrc" || base == ".envrc" || base == ".env" || strings.HasPrefix(base, ".env.") ||
		slices.ContainsFunc([]string{".pem", ".key", ".tfvars"}, func(ext string) bool { return strings.HasSuffix(base, ext) })

	return kind && !secretPath(c.home, filepath.Join(filepath.Dir(p), "plain.txt"))
}

// headBlob reports whether git's rev:path names the bytes HEAD commits at
// path, as HEAD:.env does, and main:.env when main's .env is HEAD's. An
// older commit, the index (:path) when it differs, and a stash may hold
// others.
func (c *checker) headBlob(dir, spec, path string) bool {
	if !strings.Contains(spec, ":") || dir == "" {
		return false
	}

	blob, ok := c.git(dir, "rev-parse", "--verify", "--quiet", "--end-of-options", spec)
	head, committed := c.git(dir, "rev-parse", "--verify", "--quiet", "--end-of-options", "HEAD:"+path)

	return ok && committed && blob == head
}

// gitElsewhere reports whether git may read another repository, index,
// or object store than the one the folder holds, or run a textconv or
// smudge filter, which turns a git-crypt file's blob into its plaintext
// (git-cat-file(1) --textconv, --filters): a global option before the
// subcommand, or a variable that moves the repository (git(1)
// ENVIRONMENT).
func gitElsewhere(k *call) bool {
	a := k.args()
	if hasWord(a, "--textconv", "--filters") {
		return true
	}

	for _, w := range a {
		if !w.known {
			return true
		}

		if !strings.HasPrefix(w.s, "-") {
			break // the subcommand
		}

		if slices.ContainsFunc(gitGlobals, func(g string) bool { return w.s == g || strings.HasPrefix(w.s, g+"=") }) {
			return true
		}
	}

	return slices.ContainsFunc(gitPlaces, func(v string) bool { _, set := k.vars[v]; return set })
}

// gitPlaces are the variables that point git at another repository, index,
// or object store (git(1) ENVIRONMENT).
var gitPlaces = []string{
	"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_COMMON_DIR",
	"GIT_NAMESPACE", "GIT_CONFIG", "GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT",
}

// changedFirst blocks a read of a shared secret file when another part of
// the command can change the file before the read, since shared judged it
// as it is before the command runs: a program other than readOnly's, a
// word the guard cannot read as a program, or a redirect that writes the
// file or a file the guard cannot name.
func (c *checker) changedFirst() error {
	for _, r := range c.sharedReads {
		other := slices.ContainsFunc(c.changers, func(k *call) bool { return k == nil || k != r.k })
		if !other && !slices.ContainsFunc(c.written, func(p string) bool { return p == r.path || realPath(p) == realPath(r.path) }) {
			continue
		}

		what := r.by + " reads " + r.p
		if r.by == "" {
			what = "reading " + r.p
		}

		return deny(famSecrets, "%s, a secret file, in a command that can change it first; read it in a command of its own", what)
	}

	return nil
}

// readOnly are the programs that neither write files nor run others, so a
// committed secret file the command reads is still the committed one.
var readOnly = strings.Fields("cat bat batcat head tail tac nl rev grep egrep fgrep jq gojq od hexdump strings diff colordiff " +
	"cut paste column fold fmt pr expand wc ls stat file echo printf true false test [ : pwd cd pushd popd basename dirname")

// gitReadOnly are the git subcommands that change no file but the index
// when they run with no global option and no --output.
var gitReadOnly = strings.Fields("status show log diff blame cat-file ls-files rev-parse")

// readsOnly reports whether k is one of readOnly's programs, a git
// command of gitReadOnly's, or openssl with no file to write.
func readsOnly(k *call) bool {
	a := k.args()

	switch k.name() {
	case "git":
		return len(a) > 0 && slices.Contains(gitReadOnly, a[0].s) && !hasWord(a, "--output") && !hasPrefixWord(a, "--output=")
	case "openssl":
		return !hasWord(a, "-out", "-keyout", "-writerand") // openssl(1)
	}

	return slices.Contains(readOnly, k.name())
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

// printers are the programs that print the files they name. readsSecret
// also judges curl, openssl, git, cp, mv, ln, and install.
var printers = strings.Fields("cat bat batcat less more head tail tac nl rev sed awk gawk mawk grep egrep fgrep rg ugrep ag " +
	"ack jq yq gojq base64 xxd od hexdump strings diff colordiff sdiff sort uniq cut paste column fold fmt pr expand iconv")

// readsSecret blocks a command that prints a secret file it names, or
// sends one: cat .env, curl -d@.env, git show HEAD:.env. An operand, or
// the value attached to a short option, counts.
func (c *checker) readsSecret(k *call) error {
	name, a := k.name(), k.args()

	switch {
	case name == "cp" || name == "mv" || name == "ln" || name == "install":
		return c.copiesSecret(k)
	case name == "git":
		a = gitReads(a)
	case name == "curl":
		a = curlFiles(a)
	case name == "openssl":
		a = opensslFiles(a)
	case name == "sed" && sedInPlace(a), !slices.Contains(printers, name):
		return nil
	}

	values := strings.Fields(map[string]string{"grep": grepValues, "egrep": grepValues, "fgrep": grepValues, "ugrep": grepValues, "rg": rgValues}[name])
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
		case opts && slices.Contains(values, s):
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
		spec := s
		s = s[strings.LastIndex(s, "@")+1:]
		if name == "git" {
			s = gitPath(s)
		}

		if c.printsSecret(k, spec, s) || len(w.pats) > 0 && slices.Contains(w.pats, s) && picksSecrets(s, false) {
			return deny(famSecrets, "%s reads %s, a secret file, and puts its values in the output%s", name, w.s, readInstead)
		}
	}

	return nil
}

// printsSecret reports whether k puts the secret file s, relative to its
// folder, in the output; spec is the word as written, as git's rev:path.
// curl sends the file elsewhere, and git can print versions other than
// the one on disk, so only cat and the like may read a shared file.
func (c *checker) printsSecret(k *call, spec, s string) bool {
	name := k.name()

	switch {
	case !c.isSecret(k.dir, s):
		return false
	case name == "curl":
		return true
	case name != "git":
		return c.unshared(k, name, s)
	case gitElsewhere(k) || !c.headBlob(k.dir, spec, s):
		return true
	}

	c.sharedReads = append(c.sharedReads, sharedRead{k: k, by: name, p: spec, path: abs(k.dir, s)})

	return false
}

// gitPath returns the path of git's rev:path, :path, or :<stage>:path, or
// the word when it holds no colon (gitrevisions(7)).
func gitPath(s string) string {
	i := strings.Index(s, ":")
	if i < 0 {
		return s
	}

	p := s[i+1:]
	if i == 0 && len(p) > 1 && p[0] >= '0' && p[0] <= '3' && p[1] == ':' {
		return p[2:]
	}

	return p
}

// curlFiles returns the words of a curl command that send a file: @file
// in any word, as in -d @.env and -F f=@.env, and -T's value (curl(1)).
func curlFiles(a []word) []word {
	out := slices.DeleteFunc(slices.Clone(a), func(w word) bool { return !strings.Contains(w.s, "@") && !strings.HasPrefix(w.s, "-T") })
	for _, opt := range []string{"-T", "--upload-file"} {
		if v, ok := optValue(a, opt); ok {
			out = append(out, v)
		}
	}

	return out
}

// opensslFiles returns the key file that openssl rsa, pkey, ec, dsa,
// pkcs8, or pkcs12 prints: -in's value, unless -noout (openssl(1)).
func opensslFiles(a []word) []word {
	ops := operands(a, "")
	if in, ok := optValue(a, "-in"); ok && len(ops) > 0 && !hasWord(a, "-noout") &&
		slices.Contains([]string{"rsa", "pkey", "ec", "dsa", "pkcs8", "pkcs12"}, ops[0].s) {
		return []word{in}
	}

	return nil
}

func sedInPlace(a []word) bool {
	return flag(a, "i", "efl", "--in-place") || hasPrefixWord(a, "--in-place=")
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
	srcs, dsts := copies(k)
	for i, src := range srcs {
		if src.known && c.isSecret(k.dir, src.s) && (!dsts[i].known || !secretPath(c.home, dsts[i].s)) {
			return deny(famSecrets, "%s %s to %s gives a secret file a name that no longer marks it; keep the copy secret-named, such as .env.backup, or ask the user", k.name(), src.s, dsts[i].s)
		}
	}

	return nil
}

// copies returns the sources of cp, mv, ln, or install, and for each the
// file it writes: the destination, or the file of that name in it when
// it is a folder.
func copies(k *call) (srcs, dsts []word) {
	srcs = operands(k.args(), "-S --suffix -m --mode -o --owner -g --group -t --target-directory")

	dst, ok := optValue(k.args(), "-t")
	if !ok {
		if len(srcs) < 2 {
			return nil, nil
		}

		dst, srcs = srcs[len(srcs)-1], srcs[:len(srcs)-1]
	}

	into := dst.known && isDir(abs(k.dir, dst.s))
	for _, src := range srcs {
		if into {
			dsts = append(dsts, word{s: filepath.Join(dst.s, filepath.Base(src.s)), known: src.known})
		} else {
			dsts = append(dsts, dst)
		}
	}

	return srcs, dsts
}

// everyVar ends the denial of a command that prints every variable.
const everyVar = "prints every variable, tokens included; print a variable that holds no secret by name, as in printenv HOME"

var (
	// secretVar matches the names of variables that hold secrets: a word
	// that ends the name or comes before an _, so not MAX_TOKENS.
	secretVar = regexp.MustCompile(`(?i)(TOKEN|SECRET|PASSWORD|PASSWD|API_?KEY|PRIVATE_KEY|CREDENTIALS?|DATABASE_URL)(_|$)`)
	// paramRef finds $NAME and ${NAME…} in a word's source. ${NAME:+x}
	// and ${NAME+x} print x, and ${#NAME} a length.
	paramRef = regexp.MustCompile(`\$(?:(\w+)|\{(\w+)(:?\+)?)`)
)

// printVars blocks printenv with no name and a bare set, which print every
// variable, and printenv, echo, or printf of a secret variable, unless
// the output goes to a pipe or a file or the command set the variable.
func (c *checker) printVars(k *call) error {
	name, a := k.name(), k.args()

	switch {
	case name == "printenv" && len(operands(a, "")) == 0, name == "set" && len(a) == 0:
		return deny(famSecrets, "%s "+everyVar, name)
	case k.quiet, name == "set", name == "printf" && hasWord(a, "-v"):
		return nil
	}

	var names []string // printenv takes names
	for _, w := range a {
		for _, m := range paramRef.FindAllStringSubmatch(w.s, -1) {
			if !w.known && m[3] == "" {
				names = append(names, m[1]+m[2])
			}
		}

		if name == "printenv" {
			names = append(names, w.s)
		}
	}

	for _, v := range names {
		if _, set := k.vars[v]; !set && secretVar.MatchString(v) {
			return deny(famSecrets, "%s prints $%s, a secret; use it without printing it, or print its length with ${#%s}", name, v, v)
		}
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
	maxWalk  = 20000
	maxRepos = 16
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
	ignore := rg && us == 0 && !hasWord(a, "--no-ignore", "--no-ignore-vcs") || !rg && c.grepSkips // rg --help
	skip := searchFilter(a, rg)

	keep := func(rel, base string, dir bool) bool {
		return (hidden || !strings.HasPrefix(base, ".")) && !skip(rel, base, dir)
	}

	for _, root := range roots {
		p := abs(k.dir, root.s)
		if !root.known || p == "" {
			continue
		}

		found, over := c.reach(p, ignore, keep)

		switch {
		case over:
			return deny(famSecrets, "%s searches too much under %s to check it for secret files; narrow it to the folders you mean", k.name(), root.s)
		case len(found) > 0:
			return deny(famSecrets, "%s reads %s, a secret file git does not track; %s", k.name(), filepath.Join(root.s, found[0]),
				exclude(rg, ignore, filepath.Base(found[0])))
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

// exclude says how to search without reading the secret file name.
func exclude(rg, ignore bool, name string) string {
	switch {
	case rg:
		return "exclude it with -g '!" + name + "', or search the folders you mean"
	case ignore:
		return "exclude it with --exclude=" + name + ", or search the folders you mean"
	}

	return "search with rg, which skips what .gitignore lists, or exclude it with --exclude=" + name
}

// searchFilter returns whether a search skips a file or folder by the
// globs of grep's --include, --exclude, and --exclude-dir, or rg's -g. In
// rg the last matching glob decides, and a ! glob excludes.
func searchFilter(a []word, rg bool) keepFunc {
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

// keepFunc says whether a search enters a folder or reads a file, by its
// path relative to the search's root and its base name.
type keepFunc = func(rel, base string, dir bool) bool

// reach returns the secret files git does not track that a search of
// root reads, relative to root, and true when there is too much to tell.
// A tracked file is already shared with everyone who has the repository;
// a committed secret is for a secret scanner such as gitleaks.
func (c *checker) reach(root string, ignore bool, keep keepFunc) ([]string, bool) {
	found, over := c.walkTree(root, ignore, keep)
	if over || ignore || len(found) == 0 {
		return found, over
	}

	if tracked, ok := c.ls(root, true); ok {
		found = slices.DeleteFunc(found, func(f string) bool { return slices.Contains(tracked, f) })
	}

	return found, false
}

// walkTree returns the secret files under root that keep lets a search
// read, and true past maxWalk entries or maxRepos repositories. It skips
// .git and node_modules and does not follow links to folders. With ignore
// set, as for rg, it asks git for a repository's untracked files that
// .gitignore does not list instead of walking it.
func (c *checker) walkTree(root string, ignore bool, keep keepFunc) ([]string, bool) {
	_, inRepo := findRepo(root)
	queue, n, repos := []string{"."}, 0, 0

	var found []string

	for len(queue) > 0 {
		dir := queue[0]
		queue = queue[1:]

		entries, err := os.ReadDir(filepath.Join(root, dir))
		if n += len(entries); n > maxWalk {
			return found, true
		}

		if err != nil {
			continue // a file, or a folder it cannot read
		}

		dirs, files := split(dir, entries, keep)
		if ignore && (dir == "." && inRepo || slices.ContainsFunc(entries, func(e os.DirEntry) bool { return e.Name() == ".git" })) {
			if repos++; repos > maxRepos {
				return found, true
			}

			if listed, ok := c.ls(filepath.Join(root, dir), false); ok {
				dirs, files = nil, listed
			}
		}

		queue = append(queue, dirs...)
		found = append(found, c.secretFiles(root, dir, files, keep)...)
	}

	return found, false
}

// secretFiles returns the files of dir, relative to it, that are secret
// files a search of root reads, relative to root.
func (c *checker) secretFiles(root, dir string, files []string, keep keepFunc) []string {
	var found []string

	for _, f := range files {
		if rel := path.Join(dir, f); f != "" && secretPath(c.home, filepath.Join(root, rel)) && reads(rel, keep) {
			found = append(found, rel)
		}
	}

	return found
}

// split returns the folders among the entries of dir that a search
// enters, relative to the root, and the files, relative to dir.
func split(dir string, entries []os.DirEntry, keep keepFunc) (dirs, files []string) {
	for _, e := range entries {
		switch rel := path.Join(dir, e.Name()); {
		case !e.IsDir():
			files = append(files, e.Name())
		case e.Name() != ".git" && e.Name() != "node_modules" && keep(rel, e.Name(), true):
			dirs = append(dirs, rel)
		}
	}

	return dirs, files
}

// reads reports whether a search enters each folder of rel, a path from
// its root, and reads the file.
func reads(rel string, keep keepFunc) bool {
	segs := strings.Split(rel, "/")
	for i, s := range segs {
		if !keep(strings.Join(segs[:i+1], "/"), s, i < len(segs)-1) {
			return false
		}
	}

	return true
}

// fileTool checks a Claude Code file tool.
func (c *checker) fileTool(tool, p, glob string) error {
	if strings.HasPrefix(p, "~/") {
		p = filepath.Join(c.home, p[2:])
	}

	if c.unshared(&call{dir: c.start}, tool, p) {
		return deny(famSecrets, "%s of %s, a secret file, puts its values in the conversation%s", tool, p, readInstead)
	}

	if glob != "" && picksSecrets(glob, true) {
		return deny(famSecrets, "%s with glob %s picks secret files; search other files, or ask the user", tool, glob)
	}

	return nil
}

func hasPrefixWord(a []word, prefixes ...string) bool {
	return slices.ContainsFunc(a, func(w word) bool {
		return slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(w.s, p) && w.s != p })
	})
}
