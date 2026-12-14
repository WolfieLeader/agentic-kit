package guard

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// ignoreRule is one pattern line of a .gitignore file, as gitignore(5)
// describes it. ripgrep reads its --glob rules and its .ignore and
// .rgignore files the same way.
type ignoreRule struct {
	segs    []string
	negate  bool
	dirOnly bool
	// anchored means the pattern has a slash before its end, so it matches
	// the path relative to the .gitignore's directory, not any base name.
	anchored bool
}

// Kinds of ignore file, in ripgrep's order of precedence: a rule that
// matches in a .rgignore decides before any .ignore, and an .ignore before
// any .gitignore, at whatever depth (ignore crate 0.4, dir.rs,
// Ignore::matched_ignore).
const (
	kindRg = iota
	kindDot
	kindVCS
	kinds
)

// ignoreNames are the file names of each kind.
var ignoreNames = [kinds]string{".rgignore", ".ignore", ".gitignore"}

// ignoreFile holds the rules of one ignore file and the directory it
// governs.
type ignoreFile struct {
	dir   string
	kind  int
	rules []ignoreRule
}

// ignoreSpec says which ignore files a recursive reader honours.
type ignoreSpec struct {
	// vcs means .gitignore files, and dot .ignore and .rgignore files, which
	// only ripgrep reads.
	vcs, dot bool
	// requireGit means the .gitignore rules apply only inside a git
	// repository, and stop at a repository nested in it, as ripgrep's do
	// unless --no-require-git is given; ugrep's apply below it too.
	requireGit bool
	// parents means the ignore files in the parent directories of a search
	// root apply too: .ignore and .rgignore files up to the filesystem root,
	// .gitignore files up to the repository's top.
	parents bool
}

func parseIgnore(dir string, kind int, text string) ignoreFile {
	f := ignoreFile{dir: dir, kind: kind}

	for line := range strings.SplitSeq(text, "\n") {
		line = trimTrailingSpaces(strings.TrimSuffix(line, "\r"))
		if line == "" || line[0] == '#' {
			continue
		}

		if r, ok := parseRule(line); ok {
			f.rules = append(f.rules, r)
		}
	}

	return f
}

// trimTrailingSpaces drops the spaces at the end of a line that no
// backslash quotes; a tab stays part of the pattern (git dir.c,
// trim_trailing_spaces; ripgrep agrees).
func trimTrailingSpaces(line string) string {
	end := -1

	for i := 0; i < len(line); i++ {
		switch line[i] {
		case ' ':
			if end < 0 {
				end = i
			}
		case '\\':
			i++

			fallthrough
		default:
			end = -1
		}
	}

	if end >= 0 {
		return line[:end]
	}

	return line
}

// parseRule reads one gitignore pattern; a leading ! negates it.
func parseRule(line string) (ignoreRule, bool) {
	r := ignoreRule{}
	if rest, ok := strings.CutPrefix(line, "!"); ok {
		r.negate, line = true, rest
	} else if strings.HasPrefix(line, `\!`) || strings.HasPrefix(line, `\#`) {
		line = line[1:]
	}

	if rest, ok := strings.CutSuffix(line, "/"); ok {
		r.dirOnly, line = true, rest
	}

	if line == "" {
		return r, false
	}

	r.anchored = strings.Contains(line, "/")
	r.segs = strings.Split(strings.TrimPrefix(line, "/"), "/")

	return r, true
}

// match reports whether a rule of f matches rel, a slash-separated path
// relative to f.dir, and whether the last rule that matches negates.
func (f ignoreFile) match(rel string, isDir bool) (matched, negate bool) {
	segs := strings.Split(rel, "/")

	for _, r := range slices.Backward(f.rules) {
		if r.dirOnly && !isDir {
			continue
		}

		ok, err := r.matches(segs)
		if err != nil {
			// A pattern the guard cannot read counts against ignoring: a
			// negation re-includes, anything else ignores nothing.
			ok = r.negate
		}

		if ok {
			return true, r.negate
		}
	}

	return false, false
}

func (r ignoreRule) matches(segs []string) (bool, error) {
	if !r.anchored {
		return path.Match(goGlob(r.segs[0]), segs[len(segs)-1])
	}

	return matchSegs(r.segs, segs)
}

// matchSegs matches path segments against pattern segments, where ** in a
// segment of its own matches zero or more directories, and a trailing **
// matches everything inside.
func matchSegs(pat, segs []string) (bool, error) {
	if len(pat) == 0 {
		return len(segs) == 0, nil
	}

	if pat[0] == "**" {
		if len(pat) == 1 {
			return len(segs) > 0, nil
		}

		for i := 0; i <= len(segs); i++ {
			if ok, err := matchSegs(pat[1:], segs[i:]); err != nil || ok {
				return ok, err
			}
		}

		return false, nil
	}

	if len(segs) == 0 {
		return false, nil
	}

	ok, err := path.Match(goGlob(pat[0]), segs[0])
	if err != nil || !ok {
		return false, err
	}

	return matchSegs(pat[1:], segs[1:])
}

// ignored reports whether the ignore files in stack, shallowest first,
// ignore full, and whether one of them re-includes it with a ! rule. Of
// each kind a deeper file decides before a shallower one.
func ignored(stack []ignoreFile, full string, isDir bool) (ignore, whitelisted bool) {
	for kind := range kinds {
		for _, f := range slices.Backward(stack) {
			if f.kind != kind {
				continue
			}

			rel, err := filepath.Rel(f.dir, full)
			if err != nil || strings.HasPrefix(rel, "..") {
				continue
			}

			if matched, negate := f.match(filepath.ToSlash(rel), isDir); matched {
				return !negate, negate
			}
		}
	}

	return false, false
}

// ignoreLevel is what the walk knows of the ignore files above a
// directory: the files themselves and whether .gitignore rules apply.
type ignoreLevel struct {
	files []ignoreFile
	vcsOn bool
}

// enter returns the ignore files that apply in dir, whose entries are
// names, once its own are added. A .git there makes it a repository's top:
// ripgrep then drops the .gitignore files above it.
func (l ignoreLevel) enter(dir string, names []string, spec *ignoreSpec) ignoreLevel {
	if spec == nil {
		return l
	}

	if spec.requireGit && slices.Contains(names, ".git") && gitTop(dir) {
		l.vcsOn = true
		l.files = slices.DeleteFunc(slices.Clone(l.files), func(f ignoreFile) bool { return f.kind == kindVCS })
	}

	for kind, name := range ignoreNames {
		if !spec.reads(kind) || kind == kindVCS && !l.vcsOn || !slices.Contains(names, name) {
			continue
		}

		if text, ok := readSmall(filepath.Join(dir, name)); ok {
			l.files = append(slices.Clip(l.files), parseIgnore(dir, kind, text))
		}
	}

	return l
}

func (s *ignoreSpec) reads(kind int) bool {
	if kind == kindVCS {
		return s.vcs
	}

	return s.dot
}

// rootIgnores returns the ignore files that apply when a recursive read
// starts at root, before the walk reads root's own. ripgrep reads the
// ignore files of every parent directory, and a .gitignore only up to the
// nearest one that holds a .git of any kind (ignore crate 0.4, dir.rs,
// add_parents and matched_ignore).
func rootIgnores(root string, spec *ignoreSpec) ignoreLevel {
	if spec == nil {
		return ignoreLevel{}
	}

	// chain is root and its parents, nearest first.
	chain := []string{root}
	for d := root; filepath.Dir(d) != d; d = filepath.Dir(d) {
		chain = append(chain, filepath.Dir(d))
	}

	// A .gitignore applies from chain[top] down. Under requireGit, none
	// applies outside a repository.
	top := len(chain) - 1
	if spec.requireGit {
		top = slices.IndexFunc(chain, gitTop)
	}

	level := ignoreLevel{vcsOn: top >= 0}
	if !spec.parents {
		return level
	}

	for i := len(chain) - 1; i > 0; i-- {
		for kind, name := range ignoreNames {
			if !spec.reads(kind) || kind == kindVCS && (!level.vcsOn || i > top) {
				continue
			}

			if text, ok := readSmall(filepath.Join(chain[i], name)); ok {
				level.files = append(level.files, parseIgnore(chain[i], kind, text))
			}
		}
	}

	return level
}

// gitTop reports whether dir holds a .git of any kind, which makes it a
// repository's top for ripgrep, valid or not.
func gitTop(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))

	return err == nil
}
