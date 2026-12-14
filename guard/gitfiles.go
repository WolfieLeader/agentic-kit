package guard

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// gitWrites blocks git writing its output to a protected file: --output of
// the diff options (diff.c, "output") and of git archive, -o of git archive
// and git format-patch, whose files go into that folder
// (git-format-patch(1), --output-directory), and the file git bundle
// create writes (git-bundle(1)). A path it cannot read is let through, as
// a redirect to one is.
func (c *checker) gitWrites(g gitCall) error {
	var files []string

	short := g.sub.s == "archive" || g.sub.s == "format-patch"
	args := expandLong(g.args, []string{"--output", "--output-directory"})

	for i := 0; i < len(args) && args[i].s != "--"; i++ {
		value, took, ok := outputOption(args, i, short)
		if !ok {
			continue
		}

		i += took

		if g.sub.s == "format-patch" {
			value = filepath.Join(value, "0001.patch")
		}

		files = append(files, value)
	}

	if g.sub.s == "bundle" && len(g.args) > 1 && g.args[0].s == "create" {
		if f := parseArgs(g.args[1:], optSpec{long: []string{"--version"}}).operand(0); f != "" {
			files = append(files, f)
		}
	}

	for _, f := range files {
		if what := c.protected(absPath(g.dir, f)); what != "" {
			return deny(famSelf, "git %s writes %s (%s)", g.sub.s, f, what)
		}
	}

	return nil
}

// gitRm blocks git rm -r of the whole working tree, and git rm of the files
// that enforce the guard. git rm --cached leaves the files in place.
func (c *checker) gitRm(g gitCall, cmd *command, st *state) error {
	a := parseArgs(g.args, optSpec{long: []string{"--pathspec-from-file"}})
	if a.has("--cached") {
		return nil
	}

	specs := a.pos

	if f, ok := a.value("--pathspec-from-file"); ok {
		text, known := c.textFile(f, g.dir, cmd, st)
		if !known {
			return deny(famGit, "cannot read the paths git rm --pathspec-from-file deletes")
		}

		specs = nil

		for line := range strings.FieldsFuncSeq(text, func(r rune) bool { return r == '\n' || r == 0 }) {
			specs = append(specs, field{s: line})
		}
	}

	recursive := a.has("-r")
	if recursive && allExclude(specs) {
		return deny(famGit, "git rm -r with only excluding pathspecs deletes every other tracked file")
	}

	var lookup []string

	for _, s := range specs {
		switch {
		case isUnresolved(s.s) && recursive:
			return deny(famGit, "cannot read the path %s that git rm -r deletes", wordText(s))
		case isUnresolved(s.s):
			continue
		case recursive && c.wholeTreeSpec(s.s, g.dir, g.gitDir):
			return deny(famGit, "git rm -r %s deletes every tracked file", s.s)
		}

		p := c.specPath(g, s.s)
		if what := c.protected(p); what != "" {
			return deny(famSelf, "git rm deletes %s (%s)", s.s, what)
		}

		if recursive && isDir(p) || hasGlob(s.s) || strings.HasPrefix(s.s, ":") {
			lookup = append(lookup, s.s)
		}
	}

	return c.trackedProtected(g, "git rm deletes", lookup)
}

// gitMv blocks git mv from or onto the files that enforce the guard
// (git-mv(1): the last operand is the new name, or the folder the others
// move into).
func (c *checker) gitMv(g gitCall, _ *command, _ *state) error {
	a := parseArgs(g.args, optSpec{})
	if len(a.pos) < 2 {
		return nil
	}

	srcs, dst := a.pos[:len(a.pos)-1], a.pos[len(a.pos)-1].s
	into := len(srcs) > 1 || isDir(absPath(g.dir, dst))

	var dirs []string

	for _, s := range srcs {
		target := dst
		if into {
			target = filepath.Join(dst, filepath.Base(s.s))
		}

		for _, p := range []string{s.s, target} {
			if what := c.protected(absPath(g.dir, p)); what != "" {
				return deny(famSelf, "git mv moves %s (%s)", p, what)
			}
		}

		if isDir(absPath(g.dir, s.s)) {
			dirs = append(dirs, s.s)
		}
	}

	return c.trackedProtected(g, "git mv moves", dirs)
}

// outputOption reads the output option at args[i]: --output and
// --output-directory, with the value attached by = or next, and for
// archive and format-patch also -o, with the value next or attached. It
// returns the file and how many more arguments it took.
func outputOption(args []field, i int, short bool) (string, int, bool) {
	arg := args[i].s

	if name, value, ok := strings.Cut(arg, "="); ok && (name == "--output" || name == "--output-directory") {
		return value, 0, true
	}

	switch {
	case arg == "--output" || arg == "--output-directory" || short && arg == "-o":
		if i+1 < len(args) {
			return args[i+1].s, 1, true
		}
	case short && strings.HasPrefix(arg, "-o") && !strings.HasPrefix(arg, "--"):
		return arg[2:], 0, true
	}

	return "", 0, false
}

// trackedProtected blocks a git rm or git mv whose pathspecs may match a
// protected tracked file. It lists the index with git ls-files and matches
// each pathspec loosely, so that it refuses more than git would touch,
// never less (gitglossary(7), pathspec): see loosePathspec; exclude magic is
// dropped, and attr magic, or excludes alone, match every file. git rm -n
// would list the matches exactly, but takes the index lock
// (builtin/rm.c:303 at git v2.56.1) and fails while another git holds it.
func (c *checker) trackedProtected(g gitCall, verb string, specs []string) error {
	r, ok := findRepo(g.dir)
	if len(specs) == 0 || !ok || g.gitDir != "" {
		return nil
	}

	prefix, err := filepath.Rel(r.top, g.dir)
	if err != nil {
		return deny(famGit, "cannot read where %s runs in the repository", verb)
	}

	res, all := looseSpecs(specs, filepath.ToSlash(prefix))

	// ls-files lists only the files under the folder it runs in.
	out, err := c.gitOutput(gitNeed{kind: lookupTracked, dir: r.top}, "for the files "+verb)
	if err != nil {
		return err
	}

	for name := range strings.SplitSeq(out, "\x00") {
		if name == "" || !all && !slices.ContainsFunc(res, func(re *regexp.Regexp) bool { return re.MatchString(name) }) {
			continue
		}

		if what := c.protected(filepath.Join(r.top, filepath.FromSlash(name))); what != "" {
			return deny(famSelf, "%s %s (%s)", verb, name, what)
		}
	}

	return nil
}

// looseSpecs returns a loose match for each pathspec, given from the folder
// prefix of the working tree, or true when they may match every file: one
// names the top, has attr magic, or all exclude.
func looseSpecs(specs []string, prefix string) ([]*regexp.Regexp, bool) {
	var res []*regexp.Regexp

	for _, s := range specs {
		magic, p := pathspecMagic(s)
		if slices.Contains(magic, "exclude") {
			continue
		}

		if !slices.Contains(magic, "top") {
			p = path.Join(prefix, p)
		}

		if p = path.Clean("/" + p)[1:]; p == "" || slices.Contains(magic, "attr") {
			return nil, true
		}

		res = append(res, loosePathspec(p))
	}

	return res, len(res) == 0
}

// loosePathspec matches the paths, from the top of the working tree, that
// pathspec p may match, and more: case is ignored as with icase magic, *
// and ? also match /, as without glob magic, **/ matches no folder too, a
// bracket expression matches any one character, and a path matches with
// all that is under it (gitglossary(7), pathspec; wildmatch.c).
func loosePathspec(p string) *regexp.Regexp {
	var b strings.Builder

	b.WriteString(`(?is)^`)

	for i := 0; i < len(p); i++ {
		switch ch := p[i]; {
		case strings.HasPrefix(p[i:], "**/"):
			b.WriteString(`(.*/)?`)
			i += 2
		case ch == '*':
			b.WriteString(`.*`)
		case ch == '?':
			b.WriteString(`.`)
		case ch == '[' && bracketEnd(p, i) > i:
			b.WriteString(`.`)
			i = bracketEnd(p, i)
		case ch == '\\' && i+1 < len(p):
			b.WriteString(regexp.QuoteMeta(p[i+1 : i+2]))
			i++
		default:
			b.WriteString(regexp.QuoteMeta(p[i : i+1]))
		}
	}

	b.WriteString(`(/.*)?$`)

	return regexp.MustCompile(b.String())
}

// bracketEnd returns the index of the ] that ends the bracket expression
// starting at p[i], or -1: a leading ! or ^ negates, a ] right after them
// is literal, and [:class:] holds its own ] (wildmatch.c, dowild).
func bracketEnd(p string, i int) int {
	j := i + 1
	if j < len(p) && (p[j] == '!' || p[j] == '^') {
		j++
	}

	if j < len(p) && p[j] == ']' {
		j++
	}

	for ; j < len(p); j++ {
		switch {
		case strings.HasPrefix(p[j:], "[:"):
			end := strings.Index(p[j+2:], ":]")
			if end < 0 {
				return -1
			}

			j += end + 3
		case p[j] == ']':
			return j
		}
	}

	return -1
}

// pathspecMagic splits a pathspec into its magic words and its path:
// :(word,...)path, or :<signs>[:]path, where / is top and ! and ^ are
// exclude (gitglossary(7), pathspec; pathspec.c parse_short_magic).
func pathspecMagic(spec string) ([]string, string) {
	rest, ok := strings.CutPrefix(spec, ":")
	if !ok {
		return nil, spec
	}

	var magic []string

	if inner, after, ok := strings.Cut(strings.TrimPrefix(rest, "("), ")"); strings.HasPrefix(rest, "(") && ok {
		for w := range strings.SplitSeq(inner, ",") {
			name, _, _ := strings.Cut(strings.TrimSpace(w), ":")
			magic = append(magic, name)
		}

		return magic, after
	}

	i := 0
	for ; i < len(rest) && strings.IndexByte("/!^", rest[i]) >= 0; i++ {
		if rest[i] == '/' {
			magic = append(magic, "top")
		} else {
			magic = append(magic, "exclude")
		}
	}

	return magic, strings.TrimPrefix(rest[i:], ":")
}

// allExclude reports whether every pathspec only excludes paths, which git
// applies to the whole tree as if no pathspec were given (gitglossary(7),
// exclude).
func allExclude(specs []field) bool {
	return len(specs) > 0 && !slices.ContainsFunc(specs, func(f field) bool {
		magic, _ := pathspecMagic(f.s)

		return !slices.Contains(magic, "exclude")
	})
}

// specPath returns the file a pathspec names, from the top of the working
// tree for top magic.
func (c *checker) specPath(g gitCall, spec string) string {
	magic, p := pathspecMagic(spec)
	if slices.Contains(magic, "top") {
		if r, ok := findRepo(g.dir); ok {
			return absPath(r.top, p)
		}
	}

	return absPath(g.dir, p)
}

// gitDirFile reports whether p is the config, hooks, HEAD, or refs of a git
// directory that is not a .git folder: a bare repository or a
// --separate-git-dir on disk, which holds HEAD, objects, and refs
// (setup.c is_git_directory), or one this command makes. git reads its
// config and runs its hooks as it does a .git folder's.
func (c *checker) gitDirFile(p string) bool {
	segs := strings.Split(filepath.ToSlash(p), "/")

	var dirs []string

	switch segs[len(segs)-1] {
	case "config", "config.worktree", "HEAD", "packed-refs", "commondir":
		dirs = append(dirs, filepath.Dir(p))
	}

	for i := 1; i < len(segs)-1; i++ {
		if segs[i] == "hooks" || segs[i] == "refs" {
			dirs = append(dirs, filepath.FromSlash(strings.Join(segs[:i], "/")))
		}
	}

	return slices.ContainsFunc(dirs, func(d string) bool {
		return filepath.Base(d) != ".git" && (slices.Contains(c.gitDirs, d) || isGitDir(d))
	})
}

func isGitDir(d string) bool {
	if fi, err := os.Stat(filepath.Join(d, "HEAD")); err != nil || !fi.Mode().IsRegular() {
		return false
	}

	return isDir(filepath.Join(d, "objects")) && isDir(filepath.Join(d, "refs"))
}

// writtenGitDir blocks git using a git directory this command wrote config
// or hooks into by hand, which the guard cannot check: the --git-dir or
// GIT_DIR, or a folder at or above the working directory that the command
// gave a HEAD, as git finds a bare repository (setup.c
// setup_git_directory_gently).
func (c *checker) writtenGitDir(g gitCall, st *state) error {
	var dirs []string

	if g.gitDir != "" {
		dirs = append(dirs, absPath(g.dir, g.gitDir))
	} else {
		for d := g.dir; d != "" && d != filepath.Dir(d); d = filepath.Dir(d) {
			dirs = append(dirs, d)
		}
	}

	for _, p := range c.writtenFiles(st) {
		for _, d := range dirs {
			rel, ok := strings.CutPrefix(filepath.ToSlash(p), filepath.ToSlash(d)+"/")
			if !ok || rel != "config" && rel != "config.worktree" && rel != "commondir" && !strings.HasPrefix(rel, "hooks/") {
				continue
			}

			if g.gitDir != "" || c.wrote(filepath.Join(d, "HEAD"), st) {
				return deny(famGit, "git %s reads git config or hooks that this command wrote into %s; ask the user", g.sub.s, displayPath(g.dir, d))
			}
		}
	}

	return nil
}

// includePaths returns the files a git config file includes through
// include.path and includeIf.<cond>.path, whatever the condition. A
// relative path is taken from the including file's folder and ~/ from the
// home directory (git-config(1), Includes); git stops 10 levels deep
// (config.c MAX_INCLUDE_DEPTH), so a file at depth 10 includes none.
func (c *checker) includePaths(f, text string, depth int) []string {
	if depth >= 10 {
		return nil
	}

	var out []string

	for _, v := range configIncludePaths(text) {
		if v = c.homePath(v); !filepath.IsAbs(v) {
			v = filepath.Join(filepath.Dir(f), v)
		}

		out = append(out, filepath.Clean(v))
	}

	return out
}

// configIncludePaths returns the path values of the include and includeIf
// sections in the text of a git config file.
func configIncludePaths(text string) []string {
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
		if strings.ToLower(strings.TrimSpace(name)) != "path" || current != "include" && !strings.HasPrefix(current, "includeif") {
			continue
		}

		if v := configValue(value); v != "" {
			out = append(out, v)
		}
	}

	return out
}

// includedConfig reports whether p is a file that the global or system git
// config, or the config of the repository that holds p or the working
// directory, includes.
func (c *checker) includedConfig(p string) bool {
	for _, dir := range []string{filepath.Dir(p), c.cwd} {
		c.hooksPathDirs(dir)

		if slices.Contains(c.includes[dir], p) {
			return true
		}
	}

	return false
}

// savedScript blocks saving a command git runs later, out of the guard's
// sight, when its program, or the script an interpreter runs, is a file
// the agent can change after this check: a relative path, or one under the
// home or working directory.
func (c *checker) savedScript(what, value, dir string) error {
	words := strings.Fields(strings.TrimPrefix(strings.TrimSpace(value), "!"))
	if len(words) == 0 {
		return nil
	}

	target := words[0]

	if !strings.Contains(target, "/") {
		if !isInterpreter(target) || slices.ContainsFunc(words[1:], func(w string) bool { return w == "-c" || w == "-e" }) {
			return nil
		}

		i := slices.IndexFunc(words[1:], func(w string) bool { return !strings.HasPrefix(w, "-") })
		if i < 0 {
			return nil
		}

		target = words[i+1]
	}

	full := c.homePath(target)
	if p := absPath(dir, full); filepath.IsAbs(full) && !within(p, c.home) && !within(p, dir) {
		return nil
	}

	return deny(famGit, "%s saves a command that runs %s, a file that can change after this check; name a program on PATH, or ask the user", what, target)
}
