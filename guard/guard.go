// Package guard decides whether a coding agent may run a shell command.
//
// It parses the command with mvdan.cc/sh, walks every command the shell would
// run (lists, pipelines, subshells, compound commands, function bodies,
// command and process substitutions, and the scripts given to sh -c, eval, or
// a shell's standard input), and blocks destructive git and GitHub actions,
// AI attribution in commit and PR text, secret reads, deletes of whole trees,
// code fetched from the network, infrastructure, deploy, database, and Docker
// changes, and writes to the hooks and settings that enforce these rules.
//
// The guard fails closed: a command it cannot parse, or a word a rule needs
// that holds an expansion it cannot read, is blocked.
package guard

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// Verdict is the decision on one shell command.
type Verdict struct {
	// Allowed reports whether the command may run.
	Allowed bool
	// Family names the rule family that blocked the command, such as git or
	// secrets. It is empty when the command is allowed.
	Family string
	// Reason says in one line why the command was blocked.
	Reason string
}

// Options says where a command runs.
type Options struct {
	// Cwd is the directory the command starts in. Relative paths, the git
	// branch, and the files the command reads resolve against it. Empty means
	// the process's working directory.
	Cwd string
	// Home is the user's home directory, for ~ and $HOME. Empty means
	// os.UserHomeDir.
	Home string
	// Guard is the path of the guard binary, which commands may not
	// overwrite. Empty means os.Executable.
	Guard string
	// Startup holds the aliases the user's shell startup files define,
	// from LoadStartup. Nil means none are known.
	Startup *Startup
	// Getenv reads the environment the command inherits, for the files
	// rg, git, and zsh find through RIPGREP_CONFIG_PATH, XDG_CONFIG_HOME,
	// and ZDOTDIR. Nil means none is set.
	Getenv func(key string) string
	// ClaudeCodeShell means the command runs in Claude Code's Bash tool,
	// where grep is a shell function that runs ugrep with --ignore-files,
	// so a recursive grep skips the files .gitignore lists.
	ClaudeCodeShell bool
}

// Rule families. Each blocked command names one.
const (
	famParse     = "parse"
	famGit       = "git"
	famAttrib    = "attribution"
	famGitHub    = "github"
	famSecrets   = "secrets"
	famRM        = "rm"
	famRemote    = "remote-exec"
	famInfra     = "infra-change"
	famDeploy    = "deploy-publish"
	famDatabase  = "database-reset"
	famDocker    = "docker-destroy"
	famSelf      = "self-protection"
	famInternal  = "guard"
	maxReasonLen = 240
	// readTemplateInstead ends each reason that blocks reading a secret file.
	readTemplateInstead = "; read a template such as .env.example, or ask the user"
	printSecretInstead  = "; use the values without printing them, or ask the user"
)

// Check parses command and decides whether it may run in the directory and
// for the user that opts describe. ctx bounds the git commands it runs to
// read git aliases.
func Check(ctx context.Context, command string, opts Options) (v Verdict) {
	defer func() {
		if r := recover(); r != nil {
			v = Verdict{Family: famInternal, Reason: oneLine(fmt.Sprintf("internal error while checking the command: %v", r))}
		}
	}()

	if opts.ClaudeCodeShell {
		opts.Startup = opts.Startup.claudeCode()
	}

	looked := &gitLookup{}

	for {
		c, err := checkShell(command, opts, looked)

		need, ok := errors.AsType[*gitNeed](err)
		if !ok {
			return verdict(err)
		}

		if err := looked.fetch(ctx, need, c.home); err != nil {
			return verdict(err)
		}
	}
}

// checkShell walks command once, and again as the system grep when the
// command may replace Claude Code's grep. A *gitNeed error asks the caller
// to run a git command and walk again.
func checkShell(command string, opts Options, looked *gitLookup) (*checker, error) {
	c := newChecker(opts)
	c.ugrepShell = opts.ClaudeCodeShell
	c.gitInfo = looked
	err := c.script(command, c.start())

	grep, ignores := c.ugrepUsed && c.grepChanged, c.ignoresUsed && c.ignoresChanged
	if grep || ignores {
		// The command may replace Claude Code's grep, or change the ignore
		// files, before a read the first pass let through runs, as in a
		// loop: check it as the system grep, or without ignore rules.
		c = newChecker(opts)
		c.ugrepShell = opts.ClaudeCodeShell && !grep
		c.noIgnores = ignores
		c.gitInfo = looked
		err = c.script(command, c.start())
	}

	return c, err
}

// CheckFile decides whether a file tool, such as Read, Edit, Write,
// MultiEdit, NotebookEdit, or Grep, may open paths. glob is Grep's file
// filter, or "". Relative paths and ~ resolve against opts.
func CheckFile(tool string, paths []string, glob string, opts Options) (v Verdict) {
	defer func() {
		if r := recover(); r != nil {
			v = Verdict{Family: famInternal, Reason: oneLine(fmt.Sprintf("internal error while checking the file: %v", r))}
		}
	}()

	return verdict(newChecker(opts).fileTool(tool, paths, glob))
}

// CheckPatch decides whether Codex's apply_patch tool may apply patch: it
// checks each file the patch adds, updates, deletes, or moves to as the
// file tools are checked.
func CheckPatch(patch string, opts Options) (v Verdict) {
	defer func() {
		if r := recover(); r != nil {
			v = Verdict{Family: famInternal, Reason: oneLine(fmt.Sprintf("internal error while checking the patch: %v", r))}
		}
	}()

	c := newChecker(opts)

	return verdict(c.applyPatch(c.cwd, patch))
}

func verdict(err error) Verdict {
	if err == nil {
		return Verdict{Allowed: true}
	}

	if b, ok := errors.AsType[*blocked](err); ok {
		return Verdict{Family: b.family, Reason: oneLine(b.reason)}
	}

	return Verdict{Family: famInternal, Reason: oneLine(err.Error())}
}

// blocked is the error a rule returns to block the command.
type blocked struct {
	family string
	reason string
}

func (b *blocked) Error() string { return b.family + ": " + b.reason }

func deny(family, format string, args ...any) error {
	return &blocked{family: family, reason: fmt.Sprintf(format, args...)}
}

// oneLine keeps a reason on one printable line of bounded length.
func oneLine(s string) string {
	s = strings.ReplaceAll(s, unresolved, "…")
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}

		return r
	}, s)

	if runes := []rune(s); len(runes) > maxReasonLen {
		s = string(runes[:maxReasonLen-1]) + "…"
	}

	return s
}

// checker holds what one Check call knows about its surroundings.
type checker struct {
	cwd   string
	home  string
	guard []string
	tmp   string
	depth int
	nest  int
	steps int
	// calls counts the active calls of each function, to bound recursion.
	calls map[string]int
	// expanding holds the aliases being expanded, which the shell does not
	// expand again inside their own text.
	expanding map[string]bool
	budget    int
	startup   *Startup
	// failed is the first word the guard could not expand, which blocks
	// the command once the statement that holds it is checked.
	failed error
	getenv func(string) string
	// ugrepShell means grep runs Claude Code's ugrep function. ugrepUsed
	// records that a grep was judged as that function, and grepChanged that
	// the command may remove or replace it.
	ugrepShell, ugrepUsed, grepChanged bool
	// ignoresUsed records that a recursive read was judged with the ignore
	// files on disk, ignoresChanged that the command may change them, and
	// noIgnores that reads are judged without them.
	ignoresUsed, ignoresChanged, noIgnores bool
	// direct is the command the shell is calling by its own name, before
	// any wrapper or alias.
	direct *command
	// hookDirs caches the core.hooksPath folders by directory, and real
	// the paths resolve has resolved.
	hookDirs map[string][]string
	real     map[string]string
	// links holds the symlinks this command makes, by absolute path, with
	// the absolute paths they point to, and goModules the module paths go
	// mod init gives, by folder.
	links, goModules map[string]string
	// gitInfo holds what the guard learned from git.
	gitInfo *gitLookup
	// writes holds what subshells, pipeline stages, background jobs, and
	// child shells wrote to files, by absolute path: the files outlive the
	// shell state they were written in.
	writes map[string][]stream
	// scripts counts the scripts written earlier being run, to bound a
	// script that runs itself.
	scripts int
	// gitDirs are the git directories outside a .git folder that this
	// command makes.
	gitDirs []string
	// includes holds the files the git config includes, by the directory
	// whose config hooksPathDirs read.
	includes map[string][]string
}

const (
	maxDepth   = 8
	maxNest    = 64
	maxSteps   = 4096
	scanBudget = 20000
)

func newChecker(opts Options) *checker {
	c := &checker{
		cwd: opts.Cwd, home: opts.Home, calls: map[string]int{}, expanding: map[string]bool{}, budget: scanBudget,
		startup: opts.Startup, hookDirs: map[string][]string{}, real: map[string]string{}, links: map[string]string{},
		goModules: map[string]string{}, gitInfo: &gitLookup{},
		writes:   map[string][]stream{},
		includes: map[string][]string{},
	}

	if c.cwd == "" {
		if wd, err := os.Getwd(); err == nil {
			c.cwd = wd
		}
	}

	if c.cwd != "" && !filepath.IsAbs(c.cwd) {
		if abs, err := filepath.Abs(c.cwd); err == nil {
			c.cwd = abs
		}
	}

	c.cwd = cleanDir(c.cwd)

	if c.home == "" {
		if home, err := os.UserHomeDir(); err == nil {
			c.home = home
		}
	}

	c.home = cleanDir(c.home)

	c.getenv = opts.Getenv
	if c.getenv == nil {
		c.getenv = func(string) string { return "" }
	}

	guard := opts.Guard
	if guard == "" {
		if exe, err := os.Executable(); err == nil {
			guard = exe
		}
	}

	if guard != "" {
		c.guard = append(c.guard, filepath.Clean(guard))
		if real, err := filepath.EvalSymlinks(guard); err == nil {
			c.guard = append(c.guard, real)
		}
	}

	c.tmp = cleanDir(os.TempDir())

	return c
}

func cleanDir(dir string) string {
	if dir == "" {
		return ""
	}

	return filepath.Clean(dir)
}
