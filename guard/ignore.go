package guard

import (
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// ignoreRule is one pattern line of a .gitignore file, as gitignore(5)
// describes it.
type ignoreRule struct {
	segs    []string
	negate  bool
	dirOnly bool
	// anchored means the pattern has a slash before its end, so it matches
	// the path relative to the .gitignore's directory, not any base name.
	anchored bool
}

// ignoreFile holds the rules of one .gitignore file and the directory it
// governs.
type ignoreFile struct {
	dir   string
	rules []ignoreRule
}

// ignoreSpec says which .gitignore files a recursive reader honours.
type ignoreSpec struct {
	// requireGit means the rules apply only inside a git repository, as
	// ripgrep's do unless --no-require-git is given.
	requireGit bool
	// parents means the .gitignore files in the parent directories of a
	// search root, up to the repository's top, apply too.
	parents bool
	// perRepo means the rules of a repository stop at a repository nested
	// in it, as ripgrep's do; ugrep's apply below it too.
	perRepo bool
}

func parseIgnore(dir, text string) ignoreFile {
	f := ignoreFile{dir: dir}

	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasSuffix(line, `\ `) {
			line = strings.TrimRight(line[:len(line)-2], " \t") + `\ `
		} else {
			line = strings.TrimRight(line, " \t")
		}

		if line == "" || line[0] == '#' {
			continue
		}

		r := ignoreRule{}
		if rest, ok := strings.CutPrefix(line, "!"); ok {
			r.negate, line = true, rest
		} else if strings.HasPrefix(line, `\!`) || strings.HasPrefix(line, `\#`) {
			line = line[1:]
		}

		if rest, ok := strings.CutSuffix(line, "/"); ok {
			r.dirOnly, line = true, rest
		}

		r.anchored = strings.Contains(line, "/")
		r.segs = strings.Split(strings.TrimPrefix(line, "/"), "/")
		f.rules = append(f.rules, r)
	}

	return f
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

// ignored reports whether the .gitignore files in stack, shallowest first,
// ignore full, and whether one of them re-includes it with a ! rule. A
// deeper file overrides a shallower one.
func ignored(stack []ignoreFile, full string, isDir bool) (ignore, whitelisted bool) {
	for _, f := range slices.Backward(stack) {
		rel, err := filepath.Rel(f.dir, full)
		if err != nil || strings.HasPrefix(rel, "..") {
			continue
		}

		if matched, negate := f.match(filepath.ToSlash(rel), isDir); matched {
			return !negate, negate
		}
	}

	return false, false
}

// withIgnoreFile returns stack with the .gitignore file in dir added, if
// dir has one.
func withIgnoreFile(stack []ignoreFile, dir string) []ignoreFile {
	text, ok := readSmall(filepath.Join(dir, ".gitignore"))
	if !ok {
		return stack
	}

	return append(slices.Clip(stack), parseIgnore(dir, text))
}

// rootIgnores returns the .gitignore files that apply when a recursive read
// starts at root, before the walk reads root's own.
func rootIgnores(root string, spec *ignoreSpec) ([]ignoreFile, bool) {
	if spec == nil {
		return nil, false
	}

	r, inRepo := findRepo(root)
	if spec.requireGit && !inRepo {
		return nil, false
	}

	var stack []ignoreFile

	if spec.parents && inRepo && root != r.top && within(root, r.top) {
		var dirs []string
		for d := filepath.Dir(root); within(d, r.top); d = filepath.Dir(d) {
			dirs = append(dirs, d)
			if d == r.top {
				break
			}
		}

		for _, d := range slices.Backward(dirs) {
			stack = withIgnoreFile(stack, d)
		}
	}

	return stack, true
}
