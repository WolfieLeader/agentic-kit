package guard

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// gitCommands are the commands git runs before it looks for an alias: git
// tries a builtin, then a git-<name> program, then an alias (git.c
// run_argv). The list is git --list-cmds=builtins of git 2.56.1 and the
// programs git installs in its exec-path.
var gitCommands = strings.Fields(`
	add am annotate apply archimport archive backfill bisect blame branch bugreport bundle cat-file check-attr
	check-ignore check-mailmap check-ref-format checkout checkout--worker checkout-index cherry cherry-pick
	citool clean clone column commit commit-graph commit-tree config count-objects credential credential-cache
	credential-cache--daemon credential-store cvsexportcommit cvsimport cvsserver daemon describe diagnose diff
	diff-files diff-index diff-pairs diff-tree difftool difftool--helper fast-export fast-import fetch
	fetch-pack filter-branch fmt-merge-msg for-each-ref for-each-repo format-patch format-rev fsck fsck-objects
	fsmonitor--daemon gc get-tar-commit-id grep gui hash-object help history hook http-backend http-fetch
	http-push imap-send index-pack init init-db instaweb interpret-trailers last-modified log ls-files ls-remote
	ls-tree mailinfo mailsplit maintenance merge merge-base merge-file merge-index merge-octopus merge-one-file
	merge-ours merge-recursive merge-recursive-ours merge-recursive-theirs merge-resolve merge-subtree
	merge-tree mergetool mktag mktree multi-pack-index mv name-rev notes p4 pack-objects pack-redundant
	pack-refs patch-id pickaxe prune prune-packed pull push quiltimport range-diff read-tree rebase receive-pack
	reflog refs remote remote-ext remote-fd remote-ftp remote-ftps remote-http remote-https repack replace
	replay repo request-pull rerere reset restore rev-list rev-parse revert rm send-email send-pack sh-i18n
	sh-i18n--envsubst sh-setup shell shortlog show show-branch show-index show-ref sparse-checkout stage stash
	status stripspace submodule submodule--helper svn switch symbolic-ref tag unpack-file unpack-objects
	update-index update-ref update-server-info upload-archive upload-archive--writer upload-pack url-parse var
	verify-commit verify-pack verify-tag version web--browse whatchanged worktree write-tree`)

// gitDeprecated are the builtins an alias may override (git.c
// is_deprecated_command and run_argv).
var gitDeprecated = []string{"whatchanged", "pack-redundant"}

// gitLookup holds what the guard learned from git during one hook call.
// The walk cannot run git itself: it returns a *gitNeed, and Check runs the
// lookup with its context and walks the command again.
type gitLookup struct {
	// results holds git's output by gitNeed.id.
	results map[string]gitResult
	// chain holds the aliases being expanded, to stop at a loop as git does.
	chain []string
}

type gitResult struct {
	out string
	err error
}

// The lookups the guard asks git for.
const (
	lookupAliases   = "aliases"
	lookupCommands  = "commands"
	lookupUntracked = "untracked"
	lookupTracked   = "tracked"
)

// gitNeed asks Check to run a git lookup in dir and walk the command again.
type gitNeed struct {
	kind, dir, gitDir string
}

func (n *gitNeed) Error() string { return "the guard has to ask git first" }

func (n *gitNeed) id() string {
	return n.kind + "\x00" + n.dir + "\x00" + n.gitDir
}

// maxGitLookups bounds the git commands one hook call runs.
const maxGitLookups = 4

// fetch runs the lookup n asks for and keeps git's output.
func (l *gitLookup) fetch(ctx context.Context, n *gitNeed, home string) error {
	if len(l.results) >= maxGitLookups {
		return deny(famGit, "the command needs more than %d git lookups to check; split it up", maxGitLookups)
	}

	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	var cmd *exec.Cmd

	// Reading the index runs core.fsmonitor when it names a hook
	// (read-cache.c:1980 and fsmonitor.c:792-822 at git v2.56.1); the
	// guard's own lookups run nothing.
	switch n.kind {
	case lookupCommands:
		cmd = exec.CommandContext(ctx, "git", "--list-cmds=main,others")
	case lookupUntracked:
		cmd = exec.CommandContext(ctx, "git", "-c", "core.fsmonitor=false", "ls-files", "-z", "--others", "--exclude-standard")
	case lookupTracked:
		cmd = exec.CommandContext(ctx, "git", "-c", "core.fsmonitor=false", "ls-files", "-z", "--cached")
	default:
		cmd = exec.CommandContext(ctx, "git", "config", "-z", "--get-regexp", `^(alias\..+|help\.autocorrect)$`)
	}

	cmd.Dir = n.dir
	if n.gitDir != "" {
		cmd.Env = append(os.Environ(), "GIT_DIR="+n.gitDir)
	}

	out, err := runGit(cmd, home)

	if l.results == nil {
		l.results = map[string]gitResult{}
	}

	l.results[n.id()] = gitResult{out: out, err: err}

	return nil
}

// gitOutput returns what git printed for a lookup, or a *gitNeed that has
// Check run it. what describes the lookup in a block.
func (c *checker) gitOutput(need gitNeed, what string) (string, error) {
	n := &need

	r, ok := c.gitInfo.results[n.id()]
	switch {
	case !ok:
		return "", n
	case r.err != nil:
		return "", deny(famGit, "cannot ask git %s: %v", what, r.err)
	}

	return r.out, nil
}

type configEntry struct {
	key, value string
	// bare marks a key written without "=", which git reads as true.
	bare bool
}

// gitAlias checks the command git runs for a subcommand that is not one of
// its own: an alias, or the command help.autocorrect guesses. It reports
// whether it judged the subcommand.
func (c *checker) gitAlias(g gitCall, cmd *command, st *state) (bool, error) {
	sub := g.sub.s
	deprecated := slices.Contains(gitDeprecated, sub)

	if _, builtin := slices.BinarySearch(gitCommands, sub); builtin && !deprecated {
		return false, nil
	}

	if !deprecated {
		p, err := c.gitExternal(sub, g, cmd, st)

		switch {
		case err != nil:
			return true, err
		case p == "":
		case c.wrote(p, st):
			// git runs the program this command wrote.
			_, err := c.run(cmd.with(slices.Concat([]field{{s: p}}, g.args)), st.clone())

			return true, err
		default:
			return false, nil
		}
	}

	if slices.Contains(c.gitInfo.chain, sub) {
		// git stops at an alias loop and runs nothing.
		return true, nil
	}

	entries, err := c.aliasConfig(g)
	if err != nil {
		return true, err
	}

	text, found := aliasText(entries, sub)
	if !found {
		if deprecated || !autocorrects(entries, g.config) {
			return false, nil
		}

		return true, c.autocorrect(sub)
	}

	c.gitInfo.chain = append(c.gitInfo.chain, sub)
	defer func() { c.gitInfo.chain = c.gitInfo.chain[:len(c.gitInfo.chain)-1] }()

	if shell, ok := strings.CutPrefix(text, "!"); ok {
		// git runs a ! alias as sh -c '<alias> "$@"' '<alias>' <args>, from
		// the top of the work tree (run-command.c prepare_shell_cmd;
		// git-config(1), alias.*).
		sc := cmd.with(nil)
		sc.dir = g.dir
		if top, ok := st.repoTop(g.dir); ok {
			sc.dir = top
		}

		return true, c.nestedScript("git "+sub, shell+` "$@"`, append([]field{{s: shell}}, g.args...), sc, st, shellMode{child: true})
	}

	words, ok := splitCmdline(text)
	if !ok {
		// git refuses a badly quoted alias.
		return true, nil
	}

	head := cmd.args[:len(cmd.args)-len(g.args)-1]
	args := slices.Concat(head, words, g.args)

	return true, c.git(cmd.with(args), st)
}

// gitExternal finds the git-<sub> program git runs for sub: in the exec
// path, then in PATH, which git puts after it (git.c execv_dashed_external;
// exec-cmd.c setup_path), as this command sets them. It returns "" when
// there is none, and blocks when a part of the path it cannot read may
// hold one this command wrote.
func (c *checker) gitExternal(sub string, g gitCall, cmd *command, st *state) (string, error) {
	name := "git-" + sub
	execPath, set := cmdVar(cmd, st, "GIT_EXEC_PATH")
	if g.execPath != "" {
		execPath, set = g.execPath, true
	}

	path, ok := cmdVar(cmd, st, "PATH")
	if !ok {
		path = c.getenv("PATH")
	}

	var dirs []string
	if set {
		dirs = append(dirs, execPath)
	}

	dirs = append(dirs, filepath.SplitList(path)...)

	for _, d := range dirs {
		if isUnresolved(d) {
			for _, p := range c.writtenFiles(st) {
				if filepath.Base(p) == name {
					return "", deny(famGit, "cannot read the path git looks up %s in, and this command wrote one", name)
				}
			}

			continue
		}

		p := absPath(cmd.dir, filepath.Join(d, name))
		if c.wrote(p, st) {
			return p, nil
		}

		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0 {
			return p, nil
		}
	}

	return "", nil
}

// hasFile reports whether this command wrote p.
// writtenFiles returns the files this command wrote earlier, in this shell,
// a subshell, a pipeline stage, a background job, or a child shell.
func (c *checker) writtenFiles(st *state) []string {
	out := slices.Collect(maps.Keys(st.files))

	return slices.AppendSeq(out, maps.Keys(c.writes))
}

// wrote reports whether this command wrote p earlier.
func (c *checker) wrote(p string, st *state) bool {
	return len(c.versions(p, st)) > 0
}

// autocorrect blocks a subcommand that is neither a git command nor an
// alias while help.autocorrect would run the closest one (help.c
// help_unknown_cmd), unless a git-<name> program answers to it.
func (c *checker) autocorrect(sub string) error {
	out, err := c.gitOutput(gitNeed{kind: lookupCommands, dir: c.cwd}, "for its commands to check git "+sub)
	if err != nil {
		return err
	}

	if slices.Contains(strings.Fields(out), sub) {
		return nil
	}

	return deny(famGit, "git %s is not a git command, and help.autocorrect runs the closest one; spell the command out", sub)
}

// aliasText returns the alias git reads for name: the last alias.<name>,
// matched in any case, or [alias "<name>"] command, matched exactly
// (alias.c config_alias_cb).
func aliasText(entries []configEntry, name string) (string, bool) {
	text, found := "", false

	for _, e := range entries {
		rest, ok := strings.CutPrefix(e.key, "alias.")
		if !ok {
			continue
		}

		// alias.<name> may hold dots; only [alias "<name>"] command, with a
		// non-empty name, is the three-part form.
		match := strings.EqualFold(rest, name)
		if i := strings.LastIndexByte(rest, '.'); i >= 0 && rest[i+1:] == "command" {
			match = i > 0 && rest[:i] == name || i == 0 && strings.EqualFold(name, "command")
		}

		if match {
			// A bare alias has no command; git stops on it.
			text, found = e.value, true
		}
	}

	return text, found
}

// autocorrects reports whether help.autocorrect makes git run the command
// closest to an unknown one, with the last setting winning.
func autocorrects(entries []configEntry, overrides [][2]string) bool {
	value, bare := "0", false

	for _, e := range entries {
		if e.key == "help.autocorrect" {
			value, bare = e.value, e.bare
		}
	}

	for _, kv := range overrides {
		if strings.EqualFold(kv[0], "help.autocorrect") {
			value, bare = kv[1], false
		}
	}

	return autocorrectRuns(value, bare)
}

// autocorrectRuns reports whether a help.autocorrect value runs the guessed
// command: a key with no value, true, immediate, or a number of tenths of a
// second other than 0 (help.c parse_autocorrect and git_unknown_cmd_config;
// prompt asks a terminal, and git has none here).
func autocorrectRuns(value string, bare bool) bool {
	if bare {
		return true
	}

	switch strings.ToLower(value) {
	case "true", "yes", "on", "immediate":
		return true
	case "", "false", "no", "off", "prompt", "never", "show":
		return false
	}

	n, err := strconv.Atoi(value)

	return err != nil || n != 0
}

// splitCmdline splits a git alias into words as git does: whitespace
// separates words, quotes group them, and a backslash outside single
// quotes escapes the next character (alias.c split_cmdline).
func splitCmdline(s string) ([]field, bool) {
	var (
		words  []field
		word   strings.Builder
		quoted byte
	)

	for i := 0; i < len(s); i++ {
		ch := s[i]

		switch {
		case quoted == 0 && strings.IndexByte(" \t\n\r", ch) >= 0:
			words = append(words, field{s: word.String()})
			word.Reset()

			for i+1 < len(s) && strings.IndexByte(" \t\n\r", s[i+1]) >= 0 {
				i++
			}
		case quoted == 0 && (ch == '\'' || ch == '"'):
			quoted = ch
		case ch == quoted:
			quoted = 0
		default:
			if ch == '\\' && quoted != '\'' {
				i++
				if i == len(s) {
					return nil, false
				}

				ch = s[i]
			}

			word.WriteByte(ch)
		}
	}

	return append(words, field{s: word.String()}), quoted == 0
}

// aliasConfig returns the alias and help.autocorrect settings git sees in
// g's directory.
func (c *checker) aliasConfig(g gitCall) ([]configEntry, error) {
	if g.dir == "" || isUnresolved(g.dir) || isUnresolved(g.gitDir) {
		return nil, deny(famGit, "cannot read the directory to look up the git alias %s; run the command it stands for", g.sub.s)
	}

	// A directory this command makes does not exist yet: read the config
	// git sees from the nearest one that does.
	dir := g.dir
	for !exists(dir) && filepath.Dir(dir) != dir {
		dir = filepath.Dir(dir)
	}

	gitDir := ""
	if g.gitDir != "" {
		gitDir = absPath(g.dir, g.gitDir)
	}

	out, err := c.gitOutput(gitNeed{kind: lookupAliases, dir: dir, gitDir: gitDir}, "for the aliases to check git "+g.sub.s)
	if err != nil {
		return nil, err
	}

	var entries []configEntry

	for rec := range strings.SplitSeq(out, "\x00") {
		if rec != "" {
			k, v, hasValue := strings.Cut(rec, "\n")
			entries = append(entries, configEntry{key: k, value: v, bare: !hasValue})
		}
	}

	return entries, nil
}

// runGit runs a git command with the user's home and returns its output.
// git config exits 1 when no key matches.
func runGit(cmd *exec.Cmd, home string) (string, error) {
	cmd.Env = append(cmd.Environ(), "HOME="+home)

	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr

	err := cmd.Run()

	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 && slices.Contains(cmd.Args, "--get-regexp") {
		return "", nil
	}

	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return "", errors.New(strings.SplitN(msg, "\n", 2)[0])
		}

		return "", err
	}

	return out.String(), nil
}
