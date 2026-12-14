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
		if err := c.rmTree(k.dir, w, false); err != nil {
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

	narrowed, err := c.findExpr(k, expr)
	if err != nil || !hasWord(expr, "-delete") {
		return err
	}

	if len(roots) == 0 {
		roots = []word{{s: ".", known: true}}
	}

	for _, r := range roots {
		if err := c.rmTree(k.dir, r, narrowed); err != nil {
			return err
		}
	}

	return nil
}

// findExpr checks the commands of find's -exec, -execdir, -ok, and -okdir,
// and reports whether a test narrows which files the expression picks.
func (c *checker) findExpr(k *call, expr []word) (narrowed bool, err error) {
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

		if err := c.command(k.with(expr[j+1 : end])); err != nil {
			return false, err
		}

		j = end
	}

	return narrowed, nil
}

// rmTree blocks a recursive delete of w. narrowed lets it delete some
// files of the working directory or its parents.
func (c *checker) rmTree(dir string, w word, narrowed bool) error {
	if !w.known {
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

	if filepath.Base(p) == ".git" {
		return "the repository's history", false
	}

	full := abs(dir, p)
	if full == "" {
		if strings.Trim(filepath.Clean(p), "./") == "" {
			return "the working directory or a parent of it", true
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
		case dir != "" && within(dir, x), c.start != "" && within(c.start, x):
			return "the working directory or a parent of it", true
		}
	}

	return "", false
}

// writes checks the files a program writes or deletes: rm, mv, cp, ln,
// tee, sed -i, perl -i, chmod, truncate, install, and dd of=.
func (c *checker) writes(k *call) error {
	a := k.args()

	var targets []word

	switch k.name() {
	case "rm", "rimraf", "mv", "tee", "chmod", "unlink":
		targets = operands(a, "")
	case "truncate":
		targets = operands(a, "-s --size -r --reference")
	case "cp", "ln", "install":
		targets = destinations(k)
	case "sed":
		if flag(a, "i", "efl", "--in-place") || hasPrefixWord(a, "--in-place=") {
			targets = operands(a, "-e -f -l --expression --file")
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

// destinations returns the files cp, ln, or install write: the last
// operand, or the files they put in it when it is a folder.
func destinations(k *call) []word {
	ops := operands(k.args(), "-S --suffix -m --mode -o --owner -g --group -t --target-directory")
	dst, ok := optValue(k.args(), "-t")

	if !ok {
		if len(ops) < 2 {
			return nil
		}

		dst, ops = ops[len(ops)-1], ops[:len(ops)-1]
	}

	out := []word{dst}

	if dst.known && isDir(abs(k.dir, dst.s)) {
		for _, src := range ops {
			out = append(out, word{s: filepath.Join(dst.s, filepath.Base(src.s)), known: src.known})
		}
	}

	return out
}

// wrote blocks writes to the guard's binary, the settings that run it,
// and the repository's git hooks.
func (c *checker) wrote(by, dir string, targets []word) error {
	for _, t := range targets {
		if !t.known || t.s == "" {
			continue
		}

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
