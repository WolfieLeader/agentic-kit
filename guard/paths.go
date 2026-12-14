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
	secretExts  = []string{".pem", ".key", ".p12", ".pfx", ".p8", ".jks", ".keystore", ".tfvars", ".tfstate", ".tfstate.backup"}
	secretNames = []string{
		".netrc", ".git-credentials", ".pgpass", ".npmrc", ".pypirc", ".vault-token", "credentials.json", "kubeconfig",
		".envrc", "id_rsa", "id_dsa", "id_ecdsa", "id_ed25519", "id_ecdsa_sk", "id_ed25519_sk", "credentials.tfrc.json",
		"application_default_credentials.json",
	}
	// secretSuffixes are path endings that hold secrets in any directory.
	secretSuffixes = []string{"/.aws/credentials", "/.docker/config.json", "/.kube/config", "/.config/gh/hosts.yml"}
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

	real, err := filepath.EvalSymlinks(p)

	return err == nil && real != p && c.secretPath(real)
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

	if real := resolveExisting(p); real != p {
		return c.protectedPath(real)
	}

	return ""
}

func (c *checker) protectedPath(p string) string {
	if slices.Contains(c.guard, p) || filepath.Base(p) == "agent-guard" {
		return "the guard binary"
	}

	if root := c.startup.cacheRoot(); root != "" && (p == root || strings.HasPrefix(p, root+string(filepath.Separator))) {
		return "the guard's copy of the shell's aliases and functions"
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
	// none means the command reads no file contents.
	none bool
}

// scanGlob is one --glob rule; not means it starts with ! and excludes.
type scanGlob struct {
	pattern string
	not     bool
}

func (s *treeScan) skips(rel, base string) bool {
	for _, g := range slices.Backward(s.globs) {
		if matchAny(g.pattern, rel, base) {
			return g.not
		}
	}

	if slices.ContainsFunc(s.globs, func(g scanGlob) bool { return !g.not }) {
		return true
	}

	if slices.ContainsFunc(s.exclude, func(p string) bool { return matchAny(p, rel, base) }) {
		return true
	}

	if len(s.include) > 0 && !slices.ContainsFunc(s.include, func(p string) bool { return matchAny(p, rel, base) }) {
		return true
	}

	return false
}

func (s *treeScan) skipsDir(base string) bool {
	if s.noHidden && strings.HasPrefix(base, ".") {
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
func (c *checker) reach(root string, s *treeScan) (string, bool) {
	fi, err := os.Stat(root)
	if err != nil {
		return "", false
	}

	if !fi.IsDir() {
		base := filepath.Base(root)

		return root, !s.skips(base, base) && c.isSecret(root)
	}

	queue := []string{root}
	for len(queue) > 0 && c.budget > 0 {
		dir := queue[0]
		queue = queue[1:]

		if hit, ok := c.reachDir(root, dir, s, &queue); ok {
			return hit, true
		}
	}

	return "", false
}

// reachDir checks the files in dir and queues its subdirectories.
func (c *checker) reachDir(root, dir string, s *treeScan, queue *[]string) (string, bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}

	for _, e := range entries {
		c.budget--
		full := filepath.Join(dir, e.Name())

		switch {
		case e.IsDir():
			if e.Name() != ".git" && e.Name() != "node_modules" && !s.skipsDir(e.Name()) {
				*queue = append(*queue, full)
			}
		case e.Type()&fs.ModeSymlink != 0 && !s.follow:
		case c.reachFile(root, full, e.Name(), s):
			return full, true
		}
	}

	return "", false
}

func (c *checker) reachFile(root, full, base string, s *treeScan) bool {
	if s.noHidden && strings.HasPrefix(base, ".") {
		return false
	}

	rel, err := filepath.Rel(root, full)
	if err != nil {
		rel = base
	}

	return !s.skips(filepath.ToSlash(rel), base) && c.isSecret(full)
}
