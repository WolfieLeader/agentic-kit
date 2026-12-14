package guard

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// hookInstallers blocks the hook managers that install git hooks which run
// what the guard does not protect:
//   - pre-commit install and init-templatedir write hooks that run the
//     config -c names (pre-commit v4.7.0, commands/install_uninstall.py:88;
//     argparse takes --config abbreviated);
//   - husky DIR points core.hooksPath at DIR/_, whose hooks run the scripts
//     in DIR, and replaces the folder core.hooksPath named (husky v9.1.7,
//     index.js and bin.js);
//   - lefthook installs hooks from the config LEFTHOOK_CONFIG names, and
//     any lefthook command may install them (lefthook docs, LEFTHOOK_CONFIG
//     and lefthook install);
//   - simple-git-hooks writes hooks from its config in package.json or a
//     file (simple-git-hooks README).
func (c *checker) hookInstallers(name string, cmd *command, st *state) error {
	args := cmd.args[1:]

	switch name {
	case "pre-commit":
		return c.preCommitConfig(cmd, args)
	case "husky":
		return c.huskyDir(cmd, args)
	case "lefthook":
		p, set := cmd.env["LEFTHOOK_CONFIG"]
		if !set {
			p, set = st.vars["LEFTHOOK_CONFIG"]
		}

		if set && p != "" {
			return c.hookConfig("lefthook", "the config LEFTHOOK_CONFIG names", p, cmd.dir, "lefthook.yml")
		}
	case "simple-git-hooks":
		return deny(famSelf, "simple-git-hooks writes git hooks from its config in package.json or a file, which the guard does not protect; ask the user to run it")
	}

	return nil
}

func (c *checker) preCommitConfig(cmd *command, args []field) error {
	args = slices.Clone(args)
	for i, a := range args {
		if a.s == "--" {
			break
		}

		name, value, eq := strings.Cut(a.s, "=")
		if longPrefix(name, "--config", len("--con")) {
			args[i].s = "--config"
			if eq {
				args[i].s += "=" + value
			}
		}
	}

	a := parseArgs(args, optSpec{short: "ct", long: []string{"--config", "--hook-type", "--color"}})
	if sub := a.operand(0); sub != "install" && sub != "init-templatedir" {
		return nil
	}

	if p, ok := a.value("-c", "--config"); ok {
		return c.hookConfig("pre-commit "+a.operand(0), "the config -c names", p, cmd.dir, ".pre-commit-config.yaml")
	}

	return nil
}

// hookConfig blocks a hook manager whose hooks run the config p, unless the
// guard protects p.
func (c *checker) hookConfig(who, what, p, dir, instead string) error {
	if isUnresolved(p) {
		return deny(famParse, "cannot read %s for %s", what, who)
	}

	if c.protected(absPath(dir, c.homePath(p))) == "" {
		return deny(famSelf, "%s installs git hooks from %s, %s, which the guard does not protect; use %s, or ask the user", who, what, p, instead)
	}

	return nil
}

func (c *checker) huskyDir(cmd *command, args []field) error {
	dir := ".husky"
	if len(args) > 0 && args[0].s != "install" {
		dir = args[0].s
	}

	switch {
	case slices.Contains([]string{"init", "add", "set", "uninstall"}, dir), strings.Contains(dir, ".."):
		return nil
	case isUnresolved(dir):
		return deny(famParse, "cannot read the folder husky installs hooks from")
	case c.protected(absPath(cmd.dir, filepath.Join(dir, "pre-commit"))) == "":
		return deny(famSelf, "husky %s makes git run the scripts in %s, which the guard does not protect; use .husky, or ask the user", dir, dir)
	}

	hooks := filepath.Join(dir, "_")
	if r, ok := findRepo(cmd.dir); ok {
		hooks = filepath.Join(r.top, hooks)
	}

	for _, d := range c.hooksPathDirs(cmd.dir) {
		if fold(d) != fold(hooks) {
			return deny(famSelf, "husky replaces the git hooks folder %s that core.hooksPath names; ask the user", d)
		}
	}

	return nil
}

// hookTree reports whether p is in, or is, the agents, commands, or skills
// folder of a .claude folder, project or home, and whether it is a
// Markdown file there. Claude Code runs the hooks a subagent's, skill's, or
// command's frontmatter declares, which the guard does not check (Claude
// Code docs: hooks, Hooks in skills and agents; skills, Command files).
func hookTree(p string) (tree, md bool) {
	segs := strings.Split(filepath.ToSlash(fold(p)), "/")

	i := slices.Index(segs, ".claude")
	if i < 0 {
		return false, false
	}

	tree = slices.ContainsFunc(segs[i+1:], func(s string) bool { return s == "agents" || s == "commands" || s == "skills" })

	return tree, tree && strings.HasSuffix(segs[len(segs)-1], ".md")
}

// hooksKey matches a hooks key in YAML: plain, quoted, or explicit (? key).
var hooksKey = regexp.MustCompile(`hooks["']?\s*:|\?\s*["']?hooks`)

// frontmatter returns the YAML frontmatter of a Markdown file, read
// generously: the text up to its second --- line, or all of it, when the
// text starts with ---.
func frontmatter(text string) string {
	if !strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(text, "\ufeff")), "---") {
		return ""
	}

	n := 0
	for i := 0; i < len(text); {
		end := len(text)
		if j := strings.IndexByte(text[i:], '\n'); j >= 0 {
			end = i + j + 1
		}

		if strings.TrimSpace(text[i:end]) == "---" {
			if n++; n == 2 {
				return text[:end]
			}
		}

		i = end
	}

	return text
}

// declaresHooks reports whether frontmatter may declare hooks: it has a
// hooks key, or a backslash, which can spell one in a quoted key.
func declaresHooks(fm string) bool {
	return hooksKey.MatchString(fm) || strings.Contains(fm, `\`)
}

// hookText blocks a write that leaves the Markdown file p in a hook tree
// with frontmatter that declares hooks and is not what p had, or whose text
// the guard cannot read.
func (c *checker) hookText(who, shown, p string, text stream, st *state) error {
	if !text.known {
		return deny(famSelf, "%s writes %s, whose frontmatter can declare Claude Code hooks, and the guard cannot read what it writes; use the Write or Edit tool, or ask the user", who, shown)
	}

	fm := frontmatter(text.text)
	if !declaresHooks(fm) {
		return nil
	}

	if before := c.readStream(p, st); before.known && frontmatter(before.text) == fm {
		return nil
	}

	return deny(famSelf, "%s gives %s hooks in its frontmatter, which Claude Code runs outside the guard; leave them out, or ask the user to add them", who, shown)
}

// keepText are the programs that remove a file or change only its times or
// modes: none puts new text in a file.
var keepText = []string{"rm", "rmdir", "unlink", "shred", "touch", "chmod", "chown", "chgrp", "chflags", "setfacl", "xattr"}

// hookWrite judges a program's write to p in a hook tree: a Markdown file
// on the text it gets, which tee takes from its input and a copy from its
// source; a folder, or a link, the guard cannot read, so it is blocked.
func (c *checker) hookWrite(name string, cmd *command, st *state, shown, p string) error {
	tree, md := hookTree(p)
	if !tree || slices.Contains(keepText, name) {
		return nil
	}

	src, copied := copySource(cmd, p)
	if name == "mv" && !copied {
		// mv removes its sources.
		return nil
	}

	if md {
		text := stream{}

		switch {
		case name == "tee" && cmd.stdin != nil:
			text = *cmd.stdin
		case copied && name != "ln":
			text = c.readStream(absPath(cmd.dir, src), st)
		}

		return c.hookText(name, shown, p, text, st)
	}

	if name == "ln" || isDir(p) || copied && isDir(absPath(cmd.dir, src)) || !copied && filepath.Ext(p) == "" {
		return deny(famSelf, "%s writes %s, a folder or link in Claude Code's agents, commands, or skills, whose files can declare hooks the guard cannot read; ask the user", name, shown)
	}

	return nil
}

// copySource returns the source a copy program puts at p.
func copySource(cmd *command, p string) (string, bool) {
	args := cmd.args[1:]
	a := parseArgs(args, copySpec)

	sources := strs(a.pos)
	if _, toDir := a.value("-t", "--target-directory"); !toDir && len(sources) > 1 {
		sources = sources[:len(sources)-1]
	}

	for i, dest := range copyTargets(cmd.dir, args) {
		if i < len(sources) && absPath(cmd.dir, dest) == p {
			return sources[i], true
		}
	}

	return "", false
}

// hookRedirects judges the redirections that write a Markdown file in a
// hook tree on what the command prints: out, or nil when it is unknown.
func (c *checker) hookRedirects(rs []*syntax.Redirect, st *state, out *stream) error {
	for _, r := range rs {
		if !slices.Contains(writeRedirs, r.Op) {
			continue
		}

		target, ok := c.redirTarget(r, st)
		if !ok {
			continue
		}

		p := absPath(st.cwd, target)
		if _, md := hookTree(p); !md {
			continue
		}

		text := stream{}
		if out != nil && r.Op != syntax.RdrInOut && (r.N == nil || r.N.Value == "1") {
			text = *out
		}

		if slices.Contains(appendRedirs, r.Op) {
			before := c.readStream(p, st)
			if _, recorded := st.files[p]; !recorded && !exists(p) {
				before.known = true
			}

			text = stream{text: before.text + text.text, known: before.known && text.known}
		}

		if err := c.hookText("the redirect", target, p, text, st); err != nil {
			return err
		}
	}

	return nil
}

// Edit is one replacement of an Edit or MultiEdit tool call.
type Edit struct {
	Old, New string
	All      bool
}

// CheckWrite decides whether a Write, Edit, or MultiEdit tool call may
// change path: content is what Write puts there, or nil, and edits are the
// replacements Edit and MultiEdit make in the file on disk, in order.
func CheckWrite(path string, content *string, edits []Edit, opts Options) (v Verdict) {
	defer func() {
		if r := recover(); r != nil {
			v = Verdict{Family: famInternal, Reason: oneLine(fmt.Sprintf("internal error while checking the file: %v", r))}
		}
	}()

	c := newChecker(opts)

	p := absPath(c.cwd, c.homePath(path))
	if _, md := hookTree(p); !md {
		return Verdict{Allowed: true}
	}

	st := c.start()
	text := c.readStream(p, st)

	if content != nil {
		text = stream{text: *content, known: true}
	}

	for _, e := range edits {
		switch {
		case e.Old == "":
			text.text = e.New + text.text
		case e.All:
			text.text = strings.ReplaceAll(text.text, e.Old, e.New)
		default:
			text.text = strings.Replace(text.text, e.Old, e.New, 1)
		}
	}

	if content == nil && !text.known && !exists(p) {
		// A new file: the edits make all of it.
		text.known = true
	}

	return verdict(c.hookText("the edit", path, p, text, st))
}

// patchHooks blocks a Codex patch whose added lines may give a Markdown
// file in a hook tree hooks in its frontmatter: the guard does not apply
// the hunks, so it reads every added line as frontmatter.
func (c *checker) patchHooks(p, added string) error {
	if _, md := hookTree(p); md && declaresHooks(added) {
		return deny(famSelf, "apply_patch adds a hooks key to %s, whose frontmatter Claude Code runs hooks from outside the guard; leave it out, or ask the user", p)
	}

	return nil
}
