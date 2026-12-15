package guard

import (
	"path/filepath"
	"slices"
	"strings"
)

// rm checks a recursive rm and rimraf, which delete whole trees.
func (c *checker) rm(k *call) error {
	if k.name() != "rimraf" && !flag(k.args(), "rR", "", "--recursive") {
		return nil
	}

	for _, w := range operands(k.args(), "") {
		if err := c.rmTree(k.dir, w, false, k.name() == "rm"); err != nil {
			return err
		}
	}

	return nil
}

// findNarrows are the find tests that pick some files of a tree, so that
// find . -name '*.log' -delete does not delete the tree itself.
var findNarrows = []string{
	"-name", "-iname", "-path", "-ipath", "-wholename", "-iwholename", "-regex", "-iregex", "-newer", "-mtime", "-mmin",
	"-atime", "-amin", "-ctime", "-cmin", "-size", "-empty", "-user", "-group", "-perm", "-links",
}

// find checks the commands find runs with -exec and the like, and find
// -delete of a whole tree.
func (c *checker) find(k *call) error {
	a := k.args()

	i := 0
	for i < len(a) && slices.Contains([]string{"-H", "-L", "-P", "-E", "-X", "-s", "-x", "-d"}, a[i].s) {
		i++
	}

	roots, expr := a[i:], []word(nil)
	if j := slices.IndexFunc(roots, func(w word) bool { return strings.HasPrefix(w.s, "-") || w.s == "(" || w.s == "!" }); j >= 0 {
		roots, expr = roots[:j], roots[j:]
	}

	if len(roots) == 0 {
		roots = []word{{s: ".", known: true}}
	}

	narrowed, err := c.findExpr(k, roots, expr)
	if err != nil || !hasWord(expr, "-delete") {
		return err
	}

	for _, r := range roots {
		if err := c.rmTree(k.dir, r, narrowed, false); err != nil {
			return err
		}
	}

	return nil
}

// findExpr checks the commands of find's -exec, -execdir, -ok, and -okdir,
// and reports whether a test narrows which files the expression picks.
func (c *checker) findExpr(k *call, roots, expr []word) (narrowed bool, err error) {
	for j := 0; j < len(expr); j++ {
		s := expr[j].s
		narrowed = narrowed || slices.Contains(findNarrows, s) && (j+1 >= len(expr) || expr[j+1].s != "*")

		if !slices.Contains([]string{"-exec", "-execdir", "-ok", "-okdir"}, s) {
			continue
		}

		end := j + 1
		for end < len(expr) && expr[end].s != ";" && expr[end].s != "+" {
			end++
		}

		if err := c.findExec(k, expr[j+1:end], roots, narrowed); err != nil {
			return false, err
		}

		j = end
	}

	return narrowed, nil
}

// findExec checks the command of an -exec action. With no test before it,
// find runs it on each root too, so it is checked with each root in place
// of {}.
func (c *checker) findExec(k *call, run, roots []word, narrowed bool) error {
	if c.unrolled += len(roots); narrowed || !hasWord(run, "{}") || c.unrolled > maxUnrolled {
		roots = []word{{s: "{}", known: true}}
	}

	for _, r := range roots {
		argv := slices.Clone(run)
		for i := range argv {
			if argv[i].s == "{}" {
				argv[i] = r
			}
		}

		if err := c.command(k.with(argv)); err != nil {
			return err
		}
	}

	return nil
}

// rmTree blocks a recursive delete of w. narrowed lets it delete some
// files of the working directory or its parents. tail lets an unknown end
// follow a named folder, for rm only: rm refuses a path that ends in ..
// (rm(1): "It is an error to attempt to remove the files /, . or ..";
// POSIX rm), but find -delete and rimraf delete build/.. whole.
func (c *checker) rmTree(dir string, w word, narrowed, tail bool) error {
	if !w.known {
		// An unknown end, as in build/"$X", stays in a named folder inside
		// a known working directory, which it deletes when it is empty.
		if d, ok := under(w.lead); ok && tail && dir != "" {
			return c.rmPath(dir, w.s, d, false)
		}

		return deny(famRM, "cannot read the path %s a recursive delete removes; an empty variable can make it /, so name the path", w.s)
	}

	// rm -rf dir/* empties dir.
	for _, p := range w.pats {
		if p == "*" || strings.HasSuffix(p, "/*") {
			if err := c.rmPath(dir, p, filepath.Dir(p), narrowed); err != nil {
				return err
			}
		}
	}

	return c.rmPath(dir, w.s, w.s, narrowed)
}

// under returns the folder that a path starting with lead stays in: its
// part before the last /, when that is a plain relative path inside the
// working directory, not it, and not in a .git folder. A glob, ~, a brace,
// or a backslash in it fails, since the shell changes those.
func under(lead string) (string, bool) {
	i := strings.LastIndex(lead, "/")
	if i < 0 || strings.ContainsAny(lead[:i], "*?[{~\\") {
		return "", false
	}

	d := filepath.Clean(lead[:i])

	return d, d != "." && filepath.IsLocal(d) && !slices.Contains(strings.Split(d, "/"), ".git")
}

func (c *checker) rmPath(dir, shown, p string, narrowed bool) error {
	if why, local := c.tree(dir, p); why != "" && (!local || !narrowed) {
		return deny(famRM, "a recursive delete of %s removes %s; delete the subfolders you mean by name", shown, why)
	}

	return nil
}

// tree says what deleting the tree at p removes when that is too much,
// such as the home folder, or returns "". local reports that it is the
// working directory or a parent of it.
func (c *checker) tree(dir, p string) (why string, local bool) {
	if p == "" {
		return "", false
	}

	if t := strings.TrimRight(p, "/"); t != "" {
		p = t
	}

	switch filepath.Base(p) {
	case ".git":
		return "the repository's history", false
	case ".claude", ".codex":
		// A narrowed find, as find .claude -name '*.tmp' -delete, passes.
		return "the agent's settings", true
	}

	full := abs(dir, p)
	if full == "" {
		switch cp := filepath.Clean(p); {
		case strings.Trim(cp, "./") == "":
			return "the working directory or a parent of it", true
		case !strings.Contains(cp, "/") || !filepath.IsLocal(cp):
			// An empty variable makes cd go to the home folder, and Documents
			// a folder directly in it.
			return "what may be a folder in the home folder after a cd the guard cannot read", false
		}

		return "", false
	}

	for _, x := range []string{full, realPath(full)} {
		switch {
		case x == "/":
			return "the root folder", false
		case filepath.Dir(x) == "/":
			return "a top-level folder", false
		case x == c.home:
			return "the home folder", false
		case filepath.Dir(x) == c.home:
			return "a folder directly in the home folder", false
		case c.start != "" && within(c.start, x):
			// The folder the command started in; one it moved into with cd
			// is a folder like any other.
			return "the working directory or a parent of it", true
		}
	}

	return "", false
}

// agentDir reports whether w names a .claude or .codex folder, which
// holds the settings that run the guard.
func agentDir(w word) bool {
	b := filepath.Base(w.s)

	return w.known && (b == ".claude" || b == ".codex")
}

// writes checks the files a program writes or deletes: rm, mv, cp, ln,
// tee, sponge, sed -i, perl -i, yq -i, chmod, truncate, install, dd of=,
// and git rm and mv.
func (c *checker) writes(k *call) error {
	a := k.args()

	var targets []word

	switch k.name() {
	case "rm", "rimraf", "mv", "tee", "sponge", "chmod", "unlink":
		targets = operands(a, "")
	case "truncate":
		targets = operands(a, "-s --size -r --reference")
	case "cp", "ln", "install":
		_, targets = copies(k)
	case "sed":
		if sedInPlace(a) {
			targets = operands(a, "-e -f -l --expression --file")
		}
	case "yq":
		if flag(a, "i", "opI", "--inplace") {
			targets = operands(a, "-o -p -I")
		}
	case "git":
		if ops := operands(a, strings.Join(gitGlobals, " ")); len(ops) > 0 && (ops[0].s == "rm" || ops[0].s == "mv") && !hasWord(a, "--cached") {
			targets = ops[1:]
		}
	case "perl":
		if flag(a, "i", "eEIMm") {
			targets = operands(a, "-e -E -I -M -m")
		}
	case "dd":
		for _, w := range a {
			if v, ok := strings.CutPrefix(w.s, "of="); ok {
				targets = append(targets, word{s: v, known: w.known})
			}
		}
	}

	return c.wrote(k.name(), k.dir, targets)
}

// wrote blocks writes to the guard's binary, the settings that run it,
// and the repository's git hooks.
func (c *checker) wrote(by, dir string, targets []word) error {
	for _, t := range targets {
		// written notes each file, "" for one the guard cannot name.
		if !t.known || t.s == "" {
			c.written = append(c.written, "")

			continue
		}

		c.written = append(c.written, abs(dir, t.s))

		p := abs(dir, t.s)
		if p == "" {
			p = "/" + filepath.Clean(t.s)
		}

		if why := c.protected(p); why != "" {
			return deny(famSelf, "%s writes %s, %s; ask the user to change it", by, t.s, why)
		}

		if strings.Contains(p+"/", "/.git/hooks/") {
			return deny(famGit, "%s writes %s, a git hook that runs on every commit or push; ask the user to change the hooks", by, t.s)
		}
	}

	return nil
}

// protected says why p must not change, or returns "".
func (c *checker) protected(p string) string {
	for _, x := range []string{p, realPath(p)} {
		switch {
		case slices.Contains(c.guard, x):
			return "the guard's own binary"
		case strings.HasSuffix(x, "/.claude/settings.json"), strings.HasSuffix(x, "/.claude/settings.local.json"):
			return "Claude Code settings that run the guard"
		case strings.HasSuffix(x, "/.codex/config.toml"), strings.HasSuffix(x, "/.codex/hooks.json"):
			return "Codex settings that run the guard"
		}
	}

	return ""
}
