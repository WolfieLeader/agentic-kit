package guard

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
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
	}
	// sshPublic are the files in an .ssh directory that hold no private key;
	// any other file there may be one, whatever its name.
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

	if len(segments) > 1 && segments[len(segments)-2] == ".ssh" && !strings.HasSuffix(base, ".pub") && !slices.Contains(sshPublic, base) {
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
	if info, err := os.Lstat(p); err == nil && info.Mode()&fs.ModeSymlink != 0 {
		real = resolveExisting(p)
	} else if parent != p {
		real = filepath.Join(c.resolve(parent), filepath.Base(p))
	}

	c.real[p] = real

	return real
}

func (c *checker) protectedPath(p string) string {
	if slices.Contains(c.guard, p) || filepath.Base(p) == "agent-guard" {
		return "the guard binary"
	}

	if root := c.startup.cacheRoot(); root != "" && (p == root || strings.HasPrefix(p, root+string(filepath.Separator))) {
		return "the guard's copy of the shell's aliases"
	}

	if what := c.hookManagerPath(p); what != "" {
		return what
	}

	if c.startupFile(p) {
		return "a shell startup file"
	}

	slash := filepath.ToSlash(p)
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
	case strings.Contains(slash, "/.git/") && (base == "HEAD" || base == "packed-refs") || strings.Contains(slash+"/", "/.git/refs/"):
		// The guard reads the current branch from HEAD and the refs.
		return "the repository's HEAD and branches"
	case c.home != "" && (p == filepath.Join(c.home, ".gitconfig") || p == filepath.Join(c.home, ".config", "git", "config")),
		p == "/etc/gitconfig":
		return "the global git config"
	case slices.Contains(segs, ".githooks"):
		return "git hooks"
	case base == ".claude" || (parent == ".claude" && strings.HasPrefix(base, "settings") && strings.HasSuffix(base, ".json")):
		return "Claude Code settings"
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
	// a file decides.
	globs []scanGlob
	// noHidden means files and directories whose names start with a dot are
	// skipped, as ripgrep does by default.
	noHidden bool
	// follow means symlinks found while walking are read, not skipped.
	follow bool
	// ignores says which .gitignore files the reader honours, or nil.
	ignores *ignoreSpec
	// none means the command reads no file contents.
	none bool
}

// scanGlob is one --glob rule; not means it starts with ! and excludes,
// and fold that it ignores case, as --iglob does.
type scanGlob struct {
	pattern string
	not     bool
	fold    bool
}

func (g scanGlob) matches(rel, base string) bool {
	if g.fold {
		return matchAny(strings.ToLower(g.pattern), strings.ToLower(rel), strings.ToLower(base))
	}

	return matchAny(g.pattern, rel, base)
}

// override says how ripgrep's --glob rules decide a path before any
// ignore file, type, or hidden rule: 1 searched, -1 skipped, 0 undecided.
// The last glob that matches decides, and with any glob that is not
// negated, a file no glob matches is skipped (ignore crate: overrides have
// the highest precedence).
func (s *treeScan) override(rel, base string, isDir bool) int {
	for _, g := range slices.Backward(s.globs) {
		if g.matches(rel, base) {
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

func (s *treeScan) skips(rel, base string) bool {
	if o := s.override(rel, base, false); o != 0 {
		return o < 0
	}

	if slices.ContainsFunc(s.exclude, func(p string) bool { return matchAny(p, rel, base) }) {
		return true
	}

	if len(s.include) > 0 && !slices.ContainsFunc(s.include, func(p string) bool { return matchAny(p, rel, base) }) {
		return true
	}

	return false
}

// skipsDir reports whether the read skips a directory by name. ripgrep
// reads a hidden directory that an ignore file re-includes.
func (s *treeScan) skipsDir(base string, whitelisted bool) bool {
	if s.noHidden && strings.HasPrefix(base, ".") && !whitelisted {
		return true
	}

	return slices.ContainsFunc(s.excludeDir, func(p string) bool { return matchAny(p, base, base) })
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
// it; the files found under it are not.
func (c *checker) reach(root string, s *treeScan) (string, bool) {
	fi, err := os.Stat(root)
	if err != nil {
		return "", false
	}

	if !fi.IsDir() {
		base := filepath.Base(root)

		return root, !s.skips(base, base) && c.isSecret(root)
	}

	stack, honour := rootIgnores(root, s.ignores)

	queue := []scanDir{{path: root, ignores: stack}}
	for len(queue) > 0 && c.budget > 0 {
		dir := queue[0]
		queue = queue[1:]

		if hit, ok := c.reachDir(root, dir, honour, s, &queue); ok {
			return hit, true
		}
	}

	return "", false
}

// scanDir is a directory a recursive read visits, with the .gitignore files
// that apply above it.
type scanDir struct {
	path    string
	ignores []ignoreFile
}

// reachDir checks the files in dir and queues its subdirectories.
func (c *checker) reachDir(root string, dir scanDir, honour bool, s *treeScan, queue *[]scanDir) (string, bool) {
	entries, err := os.ReadDir(dir.path)
	if err != nil {
		return "", false
	}

	stack := dir.ignores
	if honour {
		stack = withIgnoreFile(stack, dir.path)
	}

	for _, e := range entries {
		c.budget--
		full := filepath.Join(dir.path, e.Name())

		rel, err := filepath.Rel(root, full)
		if err != nil {
			rel = e.Name()
		}

		rel = filepath.ToSlash(rel)
		ov := s.override(rel, e.Name(), e.IsDir())
		ignore, whitelisted := ignored(stack, full, e.IsDir())
		whitelisted = whitelisted || ov > 0

		switch {
		case ov < 0, ov == 0 && ignore:
		case e.IsDir():
			if e.Name() != ".git" && e.Name() != "node_modules" && !s.skipsDir(e.Name(), whitelisted) {
				*queue = append(*queue, scanDir{path: full, ignores: s.below(stack, full)})
			}
		case e.Type()&fs.ModeSymlink != 0 && !s.follow:
		case c.reachFile(full, rel, e.Name(), whitelisted, s):
			return full, true
		}
	}

	return "", false
}

// below returns the .gitignore files that apply under dir: none from
// above when dir holds a repository of its own and the reader keeps each
// repository's rules to it.
func (s *treeScan) below(stack []ignoreFile, dir string) []ignoreFile {
	if s.ignores != nil && s.ignores.perRepo && exists(filepath.Join(dir, ".git")) {
		return nil
	}

	return stack
}

// reachFile reports whether the read opens full and it is a secret file.
// whitelisted means a --glob or an ignore file re-includes it, which
// ripgrep reads even when it is hidden.
func (c *checker) reachFile(full, rel, base string, whitelisted bool, s *treeScan) bool {
	if s.noHidden && strings.HasPrefix(base, ".") && !whitelisted {
		return false
	}

	return !s.skips(rel, base) && c.isSecret(full)
}

// hookManagerPath says which hook files p is besides .git/hooks: the
// folder core.hooksPath names (git-config(1)), husky's .husky folder, and
// the config files of lefthook (lefthook.dev, Config file name) and
// pre-commit (pre-commit.com), or returns "".
func (c *checker) hookManagerPath(p string) string {
	slash := filepath.ToSlash(p)
	segs := strings.Split(slash, "/")
	base := segs[len(segs)-1]

	switch {
	case slices.Contains(segs, ".husky"):
		return "husky git hooks"
	case lefthookConfig(base):
		return "lefthook git hooks config"
	case base == ".pre-commit-config.yaml":
		return "pre-commit git hooks config"
	case slices.ContainsFunc(c.hooksPathDirs(filepath.Dir(p)), func(d string) bool { return within(p, d) }):
		return "the git hooks folder core.hooksPath names"
	}

	return ""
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
		files = append(files, filepath.Join(r.common, "config"), filepath.Join(r.gitDir, "config.worktree"))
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
	}

	c.hookDirs[dir] = dirs
	c.includes[dir] = files[configs:]

	return dirs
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
	// macOS keeps /etc in /private/etc.
	if slices.Contains(startupSystem, strings.TrimPrefix(p, "/private")) {
		return true
	}

	if !slices.Contains(startupNames, filepath.Base(p)) {
		return false
	}

	dir := filepath.Dir(p)
	zdot := c.getenv("ZDOTDIR")

	return c.home != "" && dir == c.home || zdot != "" && dir == absPath(c.cwd, zdot)
}
