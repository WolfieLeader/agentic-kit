package guard

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

var (
	// safeSuffixes mark templates such as .env.example, which hold no secrets.
	safeSuffixes = []string{".example", ".sample", ".template", ".dist"}
	// secretStems are names, such as .env, that hold secrets alone or with a
	// suffix, such as .env.local.
	secretStems = []string{".env", ".dev.vars"}
	secretExts  = []string{".pem", ".key", ".p12", ".pfx", ".p8", ".jks", ".keystore", ".tfvars", ".tfstate", ".tfstate.backup", ".ppk"}
	secretNames = []string{
		".netrc", ".git-credentials", ".pgpass", ".npmrc", ".pypirc", ".vault-token", "credentials.json", "kubeconfig",
		".envrc", "id_rsa", "id_dsa", "id_ecdsa", "id_ed25519", "id_ecdsa_sk", "id_ed25519_sk", "credentials.tfrc.json",
		"application_default_credentials.json", ".my.cnf", ".s3cfg",
	}
	// secretSuffixes are path endings that hold secrets in any directory.
	secretSuffixes = []string{
		"/.aws/credentials", "/.docker/config.json", "/.kube/config", "/.config/gh/hosts.yml", "/.cargo/credentials.toml",
		"/.cargo/credentials", "/.gem/credentials",
		// Claude Code's login on Linux and Windows, and as a macOS fallback
		// (code.claude.com/docs/en/authentication), and Codex's
		// (codex-rs/login/src/auth/storage.rs:168 at rust-v0.177.4).
		"/.claude/.credentials.json", "/.codex/auth.json",
	}
	// sshPublic are the files in an .ssh directory that hold no private key;
	// any other file there or in a folder under it may be one, whatever its
	// name, except ssh_config(5) Include files: *.conf and the files in a
	// config.d or conf.d folder.
	sshPublic = []string{"config", "known_hosts", "known_hosts.old", "authorized_keys", "authorized_keys2", "allowed_signers"}
	// homeSecrets are secret directories under the home directory.
	homeSecrets = []string{".gnupg", ".password-store", ".config/gcloud", ".aws/sso", ".aws/cli"}
	// secretSamples are names a secret file can have. A glob that matches one
	// of them and none of plainSamples targets secrets.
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
// Case does not matter.
func isSecretName(base string) bool {
	lower := strings.ToLower(base)
	if slices.ContainsFunc(safeSuffixes, func(s string) bool { return strings.HasSuffix(lower, s) }) {
		return false
	}

	switch {
	case slices.Contains(secretNames, lower):
		return true
	case slices.ContainsFunc(secretStems, func(s string) bool { return lower == s || strings.HasPrefix(lower, s+".") }):
		return true
	case strings.HasPrefix(lower, "service-account") && strings.HasSuffix(lower, ".json"):
		return true
	}

	return slices.ContainsFunc(secretExts, func(ext string) bool { return strings.HasSuffix(lower, ext) })
}

// isSecret reports whether the file at p, or the file a symlink at p points
// to, holds secrets.
func (c *checker) isSecret(p string) bool {
	if p == "" {
		return false
	}

	if c.secretPath(p) {
		return true
	}

	real := c.resolve(p)

	return real != p && c.secretPath(real)
}

// secretPath reports whether p names a secret file, by its base name or its
// ending, case-insensitively.
func (c *checker) secretPath(p string) bool {
	p = strings.ToLower(filepath.ToSlash(p))
	base := path.Base(p)

	if isSecretName(base) {
		return true
	}

	segments := strings.Split(p, "/")
	if slices.Contains(segments, ".secrets") {
		return true
	}

	if slices.Contains(segments, ".ssh") && strings.HasPrefix(base, "id_") && !strings.HasSuffix(base, ".pub") {
		return true
	}

	if i := slices.Index(segments, ".ssh"); i >= 0 && i < len(segments)-1 && sshPrivate(segments[i+1:]) {
		return true
	}

	if slices.ContainsFunc(secretSuffixes, func(s string) bool { return strings.HasSuffix("/"+p, s) }) {
		return true
	}

	if c.home == "" {
		return false
	}

	home := strings.ToLower(filepath.ToSlash(c.home))

	return slices.ContainsFunc(homeSecrets, func(s string) bool {
		full := home + "/" + s

		return p == full || strings.HasPrefix(p, full+"/")
	})
}

// sshPrivate reports whether the file at rel, the lowercase path segments
// under an .ssh folder, may hold a private key.
func sshPrivate(rel []string) bool {
	base := rel[len(rel)-1]
	if strings.HasSuffix(base, ".pub") || strings.HasSuffix(base, ".conf") || slices.Contains(sshPublic, base) {
		return false
	}

	return !slices.ContainsFunc(rel[:len(rel)-1], func(d string) bool { return d == "config.d" || d == "conf.d" })
}

func hasGlob(s string) bool { return strings.ContainsAny(s, "*?[") }

// goGlob turns a shell glob into a path.Match pattern: the shell negates a
// bracket with [! as well as [^, path.Match only with [^.
func goGlob(pattern string) string { return strings.ReplaceAll(pattern, "[!", "[^") }

// globMatch matches a shell glob against one name: a leading dot must be
// matched by a leading dot in the pattern.
func globMatch(pattern, name string) bool {
	if strings.HasPrefix(name, ".") && !strings.HasPrefix(pattern, ".") {
		return false
	}

	ok, err := path.Match(goGlob(pattern), name)

	return err == nil && ok
}

// targetsSecrets reports whether a shell glob picks out secret files by
// name, such as .env* or *.pem, rather than matching everything.
func targetsSecrets(pattern string) bool { return picksSecrets(pattern, globMatch) }

// targetsSecretsAll is targetsSecrets for a ripgrep glob or a git
// pathspec, where * also matches a leading dot.
func targetsSecretsAll(pattern string) bool {
	return picksSecrets(pattern, func(p, n string) bool {
		ok, err := path.Match(goGlob(p), n)

		return err == nil && ok
	})
}

func picksSecrets(pattern string, match func(pattern, name string) bool) bool {
	base := path.Base(pattern)
	if slices.ContainsFunc(plainSamples, func(n string) bool { return match(base, n) }) {
		return false
	}

	return slices.ContainsFunc(secretSamples, func(n string) bool { return match(base, n) })
}

// secretGlob returns a secret file a glob reaches: one it names by pattern,
// or one it matches on disk.
func (c *checker) secretGlob(dir, pattern string) (string, bool) {
	if targetsSecrets(pattern) {
		return pattern, true
	}

	p := absPath(dir, pattern)
	if p == "" {
		return "", false
	}

	matches, err := filepath.Glob(goGlob(p))
	if err != nil {
		return "", false
	}

	for _, m := range matches {
		if !globMatch(filepath.Base(pattern), filepath.Base(m)) {
			continue
		}

		if c.isSecret(m) {
			return m, true
		}
	}

	return "", false
}

// protected says why writing p would tamper with the hooks, settings, or
// binary that enforce the guard, or returns "".
func (c *checker) protected(p string) string {
	if p == "" {
		return ""
	}

	if what := c.protectedPath(p); what != "" {
		return what
	}

	if real := c.resolve(p); real != p {
		return c.protectedPath(real)
	}

	return ""
}

// resolve returns p with the symbolic links in its existing part resolved,
// as resolveExisting does, but looks up each folder once per check: a
// command names many paths in the same few folders.
func (c *checker) resolve(p string) string {
	if real, ok := c.real[p]; ok {
		return real
	}

	real := p

	parent := filepath.Dir(p)
	if target, ok := c.links[p]; ok {
		real = c.resolve(target)
	} else if info, err := os.Lstat(p); err == nil && info.Mode()&fs.ModeSymlink != 0 {
		real = resolveExisting(p)
	} else if parent != p {
		real = filepath.Join(c.resolve(parent), filepath.Base(p))
	}

	c.real[p] = real

	return real
}

func (c *checker) protectedPath(p string) string {
	f := fold(p)

	if what := c.guardPath(f); what != "" {
		return what
	}

	if what := c.hookManagerPath(p); what != "" {
		return what
	}

	if c.startupFile(p) {
		return "a shell startup file"
	}

	slash := filepath.ToSlash(f)
	segs := strings.Split(slash, "/")
	base := segs[len(segs)-1]
	parent := ""

	if len(segs) > 1 {
		parent = segs[len(segs)-2]
	}

	switch {
	case strings.Contains(slash+"/", "/.git/hooks/") || base == ".git":
		return "git hooks"
	case strings.Contains(slash, "/.git/") && (base == "config" || base == "config.worktree"):
		return "the repository's git config"
	case strings.Contains(slash, "/.git/") && (base == fold("HEAD") || base == "packed-refs") || strings.Contains(slash+"/", "/.git/refs/"):
		// The guard reads the current branch from HEAD and the refs.
		return "the repository's HEAD and branches"
	case c.home != "" && (f == fold(filepath.Join(c.home, ".gitconfig")) || f == fold(filepath.Join(c.home, ".config", "git", "config"))),
		f == "/etc/gitconfig":
		return "the global git config"
	case slices.Contains(segs, ".githooks"):
		return "git hooks"
	case base == ".claude" || (parent == ".claude" && strings.HasPrefix(base, "settings") && strings.HasSuffix(base, ".json")):
		return "Claude Code settings"
	case claudePlugin(segs):
		return "a Claude Code plugin, whose hooks run outside the guard"
	case base == "managed-settings.json":
		return "Claude Code managed settings"
	case base == ".codex" || ((parent == ".codex" || strings.HasPrefix(slash, "/etc/codex/")) && slices.Contains([]string{"hooks.json", "config.toml", "requirements.toml"}, base)):
		return "Codex hook config"
	case c.gitDirFile(p):
		return "a git directory's config, hooks, or refs"
	case c.includedConfig(p):
		return "a file the git config includes"
	case c.ghConfigFile(p):
		return "gh's config and aliases"
	}

	return ""
}

// caseFolds means the file system ignores case in names, as macOS's
// default APFS volume and Windows' NTFS do: there .GIT/HOOKS is .git/hooks.
var caseFolds = runtime.GOOS == "darwin" || runtime.GOOS == "windows"

// fold returns p as the file system compares names: in lowercase where it
// ignores case.
func fold(p string) string {
	if caseFolds {
		return strings.ToLower(p)
	}

	return p
}

// resolveExisting resolves the symlinks in the longest prefix of p that
// exists.
func resolveExisting(p string) string {
	rest := ""
	for cur := p; ; cur = filepath.Dir(cur) {
		if real, err := filepath.EvalSymlinks(cur); err == nil {
			return filepath.Join(real, rest)
		}

		parent := filepath.Dir(cur)
		if parent == cur {
			return p
		}

		rest = filepath.Join(filepath.Base(cur), rest)
	}
}

// exists reports whether a file or directory is at p.
func exists(p string) bool {
	if p == "" {
		return false
	}

	_, err := os.Lstat(p)

	return err == nil
}

// within reports whether p is dir or inside it.
func within(p, dir string) bool {
	if dir == "" || p == "" {
		return false
	}

	return p == dir || strings.HasPrefix(p, strings.TrimSuffix(dir, string(filepath.Separator))+string(filepath.Separator))
}

// repo is a git working tree.
type repo struct {
	top    string
	gitDir string
	common string
}

// findRepo finds the repository that contains dir.
func findRepo(dir string) (repo, bool) {
	for d := dir; d != ""; {
		g := filepath.Join(d, ".git")

		if fi, err := os.Stat(g); err == nil {
			if fi.IsDir() {
				return repo{top: d, gitDir: g, common: g}, true
			}

			if r, ok := linkedRepo(d, g); ok {
				return r, true
			}
		}

		parent := filepath.Dir(d)
		if parent == d {
			break
		}

		d = parent
	}

	return repo{}, false
}

// linkedRepo reads a .git file, as a linked worktree or submodule has.
func linkedRepo(top, gitFile string) (repo, bool) {
	text, ok := readSmall(gitFile)
	if !ok {
		return repo{}, false
	}

	dir, ok := strings.CutPrefix(strings.TrimSpace(text), "gitdir:")
	if !ok {
		return repo{}, false
	}

	gitDir := strings.TrimSpace(dir)
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(top, gitDir)
	}

	common := gitDir
	if rel, ok := readSmall(filepath.Join(gitDir, "commondir")); ok {
		common = strings.TrimSpace(rel)
		if !filepath.IsAbs(common) {
			common = filepath.Join(gitDir, common)
		}
	}

	return repo{top: top, gitDir: gitDir, common: common}, true
}

// sharedGitPaths are the files and folders under a git directory that
// linked worktrees share in the common directory (gitrepository-layout(5):
// worktrees).
var sharedGitPaths = []string{
	"hooks", "config", "info", "objects", "refs", "packed-refs", "logs", "branches", "remotes", "rr-cache", "shallow",
	"worktrees", "common", "lost-found",
}

// gitDirOut predicts the path git rev-parse prints for --git-dir,
// --absolute-git-dir, --git-common-dir, or --git-path, so a write to it is
// checked (git-rev-parse(1)). With core.hooksPath set, --git-path hooks
// prints that folder instead, which is protected too.
func gitDirOut(dir, gitDir string, args []string) (string, bool) {
	r, ok := findRepo(dir)

	if gitDir != "" {
		p := absPath(dir, gitDir)
		r, ok = repo{top: filepath.Dir(p), gitDir: p, common: p}, p != ""
	}

	if !ok || dir == "" {
		return "", false
	}

	for i, a := range args {
		switch {
		case a == "--git-dir" || a == "--absolute-git-dir":
			return r.gitDir, true
		case a == "--git-common-dir":
			return r.common, true
		case a == "--git-path" && i+1 < len(args) && !isUnresolved(args[i+1]):
			p := args[i+1]
			first, _, _ := strings.Cut(p, "/")

			if slices.Contains(sharedGitPaths, first) {
				return filepath.Join(r.common, p), true
			}

			return filepath.Join(r.gitDir, p), true
		}
	}

	return "", false
}

// head returns the branch checked out, "" when HEAD is detached, and
// whether the branch has a commit yet.
func (r repo) head() (string, bool) {
	text, ok := readSmall(filepath.Join(r.gitDir, "HEAD"))
	if !ok {
		return "", true
	}

	ref, ok := strings.CutPrefix(strings.TrimSpace(text), "ref:")
	if !ok {
		return "", true
	}

	ref = strings.TrimSpace(ref)
	branch := strings.TrimPrefix(ref, "refs/heads/")

	return branch, r.born(ref)
}

func (r repo) born(ref string) bool {
	if _, err := os.Stat(filepath.Join(r.common, filepath.FromSlash(ref))); err == nil {
		return true
	}

	if _, err := os.Stat(filepath.Join(r.common, "reftable")); err == nil {
		return true
	}

	packed, ok := readSmall(filepath.Join(r.common, "packed-refs"))

	return ok && strings.Contains(packed, " "+ref+"\n")
}

// treeScan describes a recursive read: where it starts and which files it
// skips.
type treeScan struct {
	verb       string
	roots      []string
	exclude    []string
	excludeDir []string
	include    []string
	// globs are ripgrep's --glob rules in order: the last one that matches
	// a path decides.
	globs []scanGlob
	// types are ripgrep's -t and -T selections in order: the last one that
	// matches a file's name decides.
	types []typeSel
	// noHidden means files and directories whose names start with a dot are
	// skipped, as ripgrep does by default.
	noHidden bool
	// follow means symlinks found while walking are read, not skipped.
	follow bool
	// ignores says which ignore files the reader honours, or nil.
	ignores *ignoreSpec
	// none means the command reads no file contents.
	none bool
	// cwd is where the reader runs: ripgrep matches its --glob rules
	// against the paths it walks as they are relative to it.
	cwd string
}

// scanGlob is one --glob rule, read as a .gitignore line is (rg --help:
// -g); not means it excludes, and fold that it ignores case, as --iglob
// does.
type scanGlob struct {
	rule ignoreRule
	not  bool
	fold bool
	ok   bool
}

func newScanGlob(pattern string, not, fold bool) scanGlob {
	if fold {
		pattern = strings.ToLower(pattern)
	}

	r, ok := parseRule(pattern)

	return scanGlob{rule: r, not: not, fold: fold, ok: ok}
}

// matches reports whether the glob matches ov, a slash-separated path as
// the reader sees it. A glob the guard cannot read matches when it
// excludes and not when it includes, so it never makes a read look
// skipped.
func (g scanGlob) matches(ov string, isDir bool) bool {
	if !g.ok || g.rule.dirOnly && !isDir {
		return false
	}

	if g.fold {
		ov = strings.ToLower(ov)
	}

	ok, err := g.rule.matches(strings.Split(ov, "/"))
	if err != nil {
		return !g.not
	}

	return ok
}

// typeSel is one -t or -T selection: the globs of the file type, matched
// against base names; not means -T.
type typeSel struct {
	globs []string
	not   bool
}

// override says how ripgrep's --glob rules decide a path before any
// ignore file, type, or hidden rule: 1 searched, -1 skipped, 0 undecided.
// The last glob that matches decides, and with any glob that is not
// negated, a file no glob matches is skipped (ignore crate: overrides have
// the highest precedence).
func (s *treeScan) override(ov string, isDir bool) int {
	for _, g := range slices.Backward(s.globs) {
		if g.matches(ov, isDir) {
			if g.not {
				return -1
			}

			return 1
		}
	}

	if !isDir && slices.ContainsFunc(s.globs, func(g scanGlob) bool { return !g.not }) {
		return -1
	}

	return 0
}

// typed says how ripgrep's -t and -T selections decide a file: 1 searched
// even when hidden, -1 skipped, 0 undecided. With any -t, a file of no
// selected type is skipped (ignore crate, types.rs, Types::matched).
func (s *treeScan) typed(base string) int {
	for _, t := range slices.Backward(s.types) {
		if slices.ContainsFunc(t.globs, func(g string) bool { ok, err := path.Match(goGlob(g), base); return err == nil && ok }) {
			if t.not {
				return -1
			}

			return 1
		}
	}

	if slices.ContainsFunc(s.types, func(t typeSel) bool { return !t.not }) {
		return -1
	}

	return 0
}

// admits reports whether the read opens the file, or enters the directory,
// at full: ov is the path as the reader sees it, rel as it is under the
// search root, and files the ignore files that apply. The order is
// ripgrep's: globs, then ignore files, then types, then hidden names.
func (s *treeScan) admits(full, ov, rel, base string, isDir bool, files []ignoreFile) bool {
	o := s.override(ov, isDir)
	if o < 0 {
		return false
	}

	whitelisted := o > 0
	if !whitelisted {
		ignore, wl := ignored(files, full, isDir)
		if ignore {
			return false
		}

		whitelisted = wl

		if !isDir {
			switch s.typed(base) {
			case -1:
				return false
			case 1:
				whitelisted = true
			}
		}
	}

	if s.noHidden && strings.HasPrefix(base, ".") && !whitelisted {
		return false
	}

	if isDir {
		return !slices.ContainsFunc(s.excludeDir, func(p string) bool { return matchAny(p, base, base) })
	}

	return !s.skips(rel, base)
}

// skips reports whether grep's --exclude and --include, or find's -name
// tests, leave a file out.
func (s *treeScan) skips(rel, base string) bool {
	if slices.ContainsFunc(s.exclude, func(p string) bool { return matchAny(p, rel, base) }) {
		return true
	}

	return len(s.include) > 0 && !slices.ContainsFunc(s.include, func(p string) bool { return matchAny(p, rel, base) })
}

func matchAny(pattern, rel, base string) bool {
	pattern = goGlob(strings.TrimPrefix(pattern, "./"))
	if ok, err := path.Match(pattern, base); err == nil && ok {
		return true
	}

	ok, err := path.Match(pattern, rel)

	return err == nil && ok
}

// reach returns a secret file a recursive read starting at root would read.
// A root named on the command line is read even when an ignore file covers
// it; the files found under it are not. It returns "" and true when the
// walk runs out of the scan budget first: the read may reach a secret file
// the guard did not see.
func (c *checker) reach(root string, s *treeScan) (string, bool) {
	read := root
	if !exists(root) {
		// A link this command makes.
		read = c.resolve(root)
	}

	fi, err := os.Stat(read)
	if err != nil {
		return "", false
	}

	prefix := root
	if rel, err := filepath.Rel(s.cwd, root); err == nil && s.cwd != "" && !strings.HasPrefix(rel, "..") {
		prefix = filepath.ToSlash(rel)
	}

	if !fi.IsDir() {
		base := filepath.Base(root)

		return root, !s.skips(base, base) && s.override(prefix, false) >= 0 && c.isSecret(root)
	}

	queue := []scanDir{{path: root, read: read, level: rootIgnores(read, s.ignores)}}
	seen := map[string]bool{}

	for len(queue) > 0 {
		if c.budget <= 0 {
			return "", true
		}

		dir := queue[0]
		queue = queue[1:]

		if hit, ok := c.reachDir(root, prefix, dir, s, &queue, seen); ok {
			return hit, true
		}
	}

	return "", false
}

// scanDir is a directory a recursive read visits: its path as the reader
// sees it, where the guard lists it, and the ignore files above it.
type scanDir struct {
	path  string
	read  string
	level ignoreLevel
}

// walkEntry is one name in a directory the read visits; link means a
// symlink, on disk or made by this command.
type walkEntry struct {
	name      string
	dir, link bool
}

// entries lists dir with the links this command makes in it.
func (c *checker) entries(dir scanDir) ([]walkEntry, bool) {
	des, err := os.ReadDir(dir.read)
	if err != nil {
		return nil, false
	}

	out := make([]walkEntry, 0, len(des))
	for _, e := range des {
		out = append(out, walkEntry{name: e.Name(), dir: e.IsDir(), link: e.Type()&fs.ModeSymlink != 0})
	}

	for p := range c.links {
		if filepath.Dir(p) == dir.path && !slices.ContainsFunc(out, func(e walkEntry) bool { return e.name == filepath.Base(p) }) {
			out = append(out, walkEntry{name: filepath.Base(p), link: true})
		}
	}

	return out, true
}

// reachDir checks the files in dir and queues its subdirectories, and the
// directories symlinks lead to when the read follows them.
func (c *checker) reachDir(root, prefix string, dir scanDir, s *treeScan, queue *[]scanDir, seen map[string]bool) (string, bool) {
	ents, ok := c.entries(dir)
	if !ok {
		return "", false
	}

	names := make([]string, len(ents))
	for i, e := range ents {
		names[i] = e.name
	}

	level := dir.level.enter(dir.read, names, s.ignores)

	for _, e := range ents {
		c.budget--
		full := filepath.Join(dir.path, e.name)
		read := filepath.Join(dir.read, e.name)

		if e.link {
			var ok bool
			if read, e.dir, ok = c.follow(full, s); !ok {
				continue
			}
		}

		rel := slashRel(root, full, e.name)
		if !s.admits(full, path.Join(prefix, rel), rel, e.name, e.dir, level.files) {
			continue
		}

		switch {
		case !e.dir:
			if c.isSecret(full) {
				return full, true
			}
		case e.name == ".git" || e.name == "node_modules":
		case e.link && seen[read]:
		default:
			if e.link {
				seen[read] = true
			}

			*queue = append(*queue, scanDir{path: full, read: read, level: level})
		}
	}

	return "", false
}

// slashRel returns full relative to root with forward slashes, or name.
func slashRel(root, full, name string) string {
	rel, err := filepath.Rel(root, full)
	if err != nil {
		return name
	}

	return filepath.ToSlash(rel)
}

// follow returns where the symlink full leads and whether that is a
// folder, or false when the read does not follow links or the link is
// broken.
func (c *checker) follow(full string, s *treeScan) (string, bool, bool) {
	if !s.follow {
		return "", false, false
	}

	read := c.resolve(full)

	fi, err := os.Stat(read)
	if err != nil {
		return "", false, false
	}

	return read, fi.IsDir(), true
}

// hookManagerPath says which hook files p is besides .git/hooks: the
// folder core.hooksPath names (git-config(1)), husky's .husky folder, and
// the config files of lefthook (lefthook.dev, Config file name) and
// pre-commit (pre-commit.com), or returns "".
func (c *checker) hookManagerPath(p string) string {
	f := fold(p)
	segs := strings.Split(filepath.ToSlash(f), "/")
	base := segs[len(segs)-1]

	switch {
	case slices.Contains(segs, ".husky"):
		return "husky git hooks"
	case lefthookConfig(base):
		return "lefthook git hooks config"
	case base == ".pre-commit-config.yaml":
		return "pre-commit git hooks config"
	case slices.ContainsFunc(c.hooksPathDirs(filepath.Dir(p)), func(d string) bool { return within(f, fold(d)) }):
		return "the git hooks folder core.hooksPath names"
	}

	return ""
}

// guardPath says which of the guard's own files the folded path f is: its
// binary, or its saved alias table, or a folder above the table named
// agent-guard. It returns "" for any other path.
func (c *checker) guardPath(f string) string {
	if root := fold(c.startup.cacheRoot()); root != "" && (within(f, root) || within(root, f) && filepath.Base(f) == "agent-guard") {
		return "the guard's copy of the shell's aliases"
	}

	if slices.ContainsFunc(c.guard, func(g string) bool { return fold(g) == f }) || filepath.Base(f) == "agent-guard" {
		return "the guard binary"
	}

	return ""
}

// claudePlugin reports whether segs are in the plugins Claude Code installs
// under .claude/plugins, or in the manifest or hooks of a skill folder that
// is a plugin (Claude Code docs: skills, Skill folder as a plugin).
func claudePlugin(segs []string) bool {
	i := slices.Index(segs, ".claude")
	if i < 0 || i == len(segs)-1 {
		return false
	}

	rest := segs[i+1:]

	return rest[0] == "plugins" || slices.Contains(rest, ".claude-plugin") ||
		slices.Contains(rest, "skills") && rest[len(rest)-1] == "hooks.json"
}

// lefthookConfig reports whether base is a name lefthook reads its main or
// -local config from, with or without a leading dot.
func lefthookConfig(base string) bool {
	stem, ext, ok := strings.Cut(strings.TrimPrefix(base, "."), ".")

	return ok && (stem == "lefthook" || stem == "lefthook-local") && slices.Contains([]string{"yml", "yaml", "toml", "json", "jsonc"}, ext)
}

// hooksPathDirs returns the folders core.hooksPath names in the config of
// the repository that holds dir and in the global and system config. A
// relative path is taken from the top of the working tree, where hooks
// run (githooks(5)).
func (c *checker) hooksPathDirs(dir string) []string {
	if dirs, ok := c.hookDirs[dir]; ok {
		return dirs
	}

	r, inRepo := findRepo(dir)

	var files []string
	if inRepo {
		files = append(files, filepath.Join(r.common, "config"))
	}

	if c.home != "" {
		files = append(files, filepath.Join(c.home, ".gitconfig"), filepath.Join(c.home, ".config", "git", "config"))
	}

	// git takes a relative XDG_CONFIG_HOME from where it runs.
	if xdg := c.getenv("XDG_CONFIG_HOME"); xdg != "" {
		files = append(files, filepath.Join(absPath(c.cwd, xdg), "git", "config"))
	}

	files = append(files, "/etc/gitconfig")
	configs, depth := len(files), map[string]int{}

	var dirs []string

	for i := 0; i < len(files); i++ {
		text, ok := readSmall(files[i])
		if !ok {
			continue
		}

		for _, inc := range c.includePaths(files[i], text, depth[files[i]]) {
			if !slices.Contains(files, inc) {
				files, depth[inc] = append(files, inc), depth[files[i]]+1
			}
		}

		// git reads config.worktree only when the repository's config turns
		// on extensions.worktreeConfig (git-config(1), FILES).
		if inRepo && i == 0 && slices.ContainsFunc(gitConfigValues(text, "extensions", "worktreeconfig"), maybeTrue) {
			files = slices.Insert(files, 1, filepath.Join(r.gitDir, "config.worktree"))
			configs++
		}

		dirs = append(dirs, c.hooksPathValues(text, r, inRepo)...)
	}

	c.hookDirs[dir] = dirs
	c.includes[dir] = files[configs:]

	return dirs
}

// hooksPathValues returns the folders core.hooksPath names in the text of
// a git config file. A relative path is taken from the top of the working
// tree, where hooks run (githooks(5)), and means nothing outside one.
func (c *checker) hooksPathValues(text string, r repo, inRepo bool) []string {
	var dirs []string

	for _, v := range gitConfigValues(text, "core", "hookspath") {
		v = c.homePath(v)

		switch {
		case v == "" || strings.HasPrefix(v, "/dev/"):
		case filepath.IsAbs(v):
			dirs = append(dirs, filepath.Clean(v))
		case inRepo:
			dirs = append(dirs, filepath.Join(r.top, v))
		}
	}

	return dirs
}

// maybeTrue reports whether a git boolean may be true: any value but the
// false spellings of git-config(1), Values, boolean.
func maybeTrue(v string) bool {
	return !slices.Contains([]string{"false", "no", "off", "0"}, strings.ToLower(v))
}

// gitConfigValues returns the values of section.key in the text of a git
// config file. Section and key names are case-insensitive; a value may be
// quoted and end in a # or ; comment.
func gitConfigValues(text, section, key string) []string {
	var out []string

	current := ""

	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			end := strings.IndexByte(line, ']')
			if end < 0 {
				continue
			}

			current = strings.ToLower(strings.TrimSpace(line[1:end]))
			line = strings.TrimSpace(line[end+1:])
		}

		name, value, _ := strings.Cut(line, "=")
		if current != section || strings.ToLower(strings.TrimSpace(name)) != key {
			continue
		}

		out = append(out, configValue(value))
	}

	return out
}

// configValue unquotes a git config value and drops its comment.
func configValue(raw string) string {
	var b strings.Builder

	quoted := false

	for i := 0; i < len(raw); i++ {
		switch ch := raw[i]; {
		case ch == '"':
			quoted = !quoted
		case ch == '\\' && i+1 < len(raw):
			i++
			b.WriteByte(raw[i])
		case (ch == '#' || ch == ';') && !quoted:
			return strings.TrimSpace(b.String())
		default:
			b.WriteByte(ch)
		}
	}

	return strings.TrimSpace(b.String())
}

// startupNames are the files bash and zsh run when a session starts or
// ends, in the home directory or zsh's $ZDOTDIR, and startupSystem their
// system-wide ones (bash(1): INVOCATION; zsh(1): STARTUP/SHUTDOWN FILES).
// Code planted there runs outside the guard.
var (
	startupNames = []string{
		".bash_profile", ".bash_login", ".profile", ".bashrc", ".bash_logout",
		".zshenv", ".zprofile", ".zshrc", ".zlogin", ".zlogout",
	}
	startupSystem = []string{"/etc/profile", "/etc/zshenv", "/etc/zprofile", "/etc/zshrc", "/etc/zlogin", "/etc/zlogout"}
)

// startupFile reports whether p is a shell startup file.
func (c *checker) startupFile(p string) bool {
	f := fold(p)

	// macOS keeps /etc in /private/etc.
	if slices.Contains(startupSystem, strings.TrimPrefix(f, "/private")) {
		return true
	}

	if !slices.Contains(startupNames, filepath.Base(f)) {
		return false
	}

	dir := filepath.Dir(f)
	zdot := c.getenv("ZDOTDIR")

	return c.home != "" && dir == fold(c.home) || zdot != "" && dir == fold(absPath(c.cwd, zdot))
}
