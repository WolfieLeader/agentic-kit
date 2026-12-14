package guard

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var protectedBranches = []string{"main", "master"}

func isProtectedBranch(b string) bool {
	return slices.ContainsFunc(protectedBranches, func(p string) bool { return strings.EqualFold(p, b) })
}

var gitConfigKeyEnv = regexp.MustCompile(`^GIT_CONFIG_KEY_[0-9]+$`)

// gitConfigEnv blocks the variables that inject git configuration, which
// can point core.hooksPath away from the repository's hooks.
func gitConfigEnv(name string) error {
	switch {
	case name == "GIT_CONFIG_COUNT" || name == "GIT_CONFIG_PARAMETERS" || gitConfigKeyEnv.MatchString(name),
		name == "GIT_CONFIG_GLOBAL" || name == "GIT_CONFIG_SYSTEM" || name == "GIT_CONFIG_NOSYSTEM":
		return deny(famGit, "setting %s injects git configuration, which can disable hooks", name)
	}

	return nil
}

// commandEnv are variables whose value git, gh, ssh, or another program
// runs as a shell command. git-difftool--helper evals GIT_DIFFTOOL_EXTCMD,
// which git difftool -x sets, and gh runs GH_BROWSER or BROWSER, GH_EDITOR,
// and GH_PAGER (gh help environment).
var commandEnv = []string{
	"GIT_PAGER", "PAGER", "GIT_SSH_COMMAND", "GIT_SSH", "GIT_EXTERNAL_DIFF", "GIT_EDITOR", "GIT_SEQUENCE_EDITOR",
	"EDITOR", "VISUAL", "GIT_ASKPASS", "SSH_ASKPASS", "GIT_PROXY_COMMAND", "GIT_DIFFTOOL_EXTCMD", "GH_BROWSER",
	"BROWSER", "GH_EDITOR", "GH_PAGER",
}

// identityEnv are the variables that name a commit's author or committer;
// git takes the address from EMAIL when no other names one
// (git-commit-tree(1), Commit Information; ident.c).
var identityEnv = []string{"GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_NAME", "GIT_COMMITTER_EMAIL", "EMAIL"}

// envVar checks a variable a command sets: git config injection is blocked,
// and a value some program runs as a command is checked as one.
func (c *checker) envVar(name, value, dir string, st *state) error {
	if err := gitConfigEnv(name); err != nil {
		return err
	}

	if slices.Contains(identityEnv, name) {
		if err := aiIdentity(name, value); err != nil {
			return err
		}
	}

	// GIT_ALLOW_PROTOCOL is a colon-separated list of the protocols git may
	// use (git(1)); ext runs the URL's command (git-remote-ext(1)).
	if name == "GIT_ALLOW_PROTOCOL" && (isUnresolved(value) || slices.Contains(strings.Split(value, ":"), "ext")) {
		return deny(famGit, "GIT_ALLOW_PROTOCOL=%s lets an ext:: URL run any command", value)
	}

	if name == "GIT_TEMPLATE_DIR" && value != "" {
		return deny(famGit, "GIT_TEMPLATE_DIR=%s copies config and hooks the guard cannot check into new repositories", value)
	}

	if !slices.Contains(commandEnv, name) || value == "" {
		return nil
	}

	return c.commandValue(name, value, dir, st)
}

// aiIdentity blocks naming an AI tool as a commit's author or committer.
func aiIdentity(what, value string) error {
	name, email, _ := strings.Cut(value, "<")
	name = strings.Trim(name, " \t'\".,;")
	email = strings.Trim(email, " \t<>")

	if aiName.MatchString(name) || aiEmail.MatchString(name) || aiEmail.MatchString(email) {
		return deny(famAttrib, "%s %s makes an AI tool the commit's author or committer; commit as the user", what, value)
	}

	return nil
}

// identityKey reports whether a git config key names a commit's author or
// committer (git-config(1), user.name and author.name).
func identityKey(key string) bool {
	section, name, _ := strings.Cut(strings.ToLower(key), ".")

	return (section == "user" || section == "author" || section == "committer") && (name == "name" || name == "email")
}

// commandValue checks a setting whose value a program runs as a shell
// command, such as core.pager or GIT_SSH_COMMAND, in a shell that knows the
// files this command wrote. A leading ! marks a shell command in git's
// alias and submodule.<name>.update values.
func (c *checker) commandValue(what, value, dir string, st *state) error {
	if strings.TrimSpace(value) == unresolved {
		return deny(famParse, "cannot read the command %s runs", what)
	}

	// An editor or trailer command can write the text into a message.
	if credit := aiCredit(value); credit != "" {
		return deny(famAttrib, "the command %s runs credits an AI tool (%s)", what, credit)
	}

	// The program runs as a child process: it sees no shell functions, and
	// $1 and the rest are its own.
	sub := st.clone()
	sub.cwd = dir
	sub.params, sub.paramsKnown = nil, true

	for k, fn := range sub.funcs {
		sub.funcs[k] = function{body: fn.body}
	}

	return c.script(strings.TrimPrefix(strings.TrimSpace(value), "!"), sub)
}

// protectedGitKey reports whether setting a git config key can bypass hooks,
// rewrite commands, or send pushes to other branches.
func protectedGitKey(key string) bool {
	k := strings.ToLower(key)
	section, rest, _ := strings.Cut(k, ".")
	name := lastName(rest)

	switch {
	case k == "core.hookspath", k == "commit.gpgsign", k == "include.path", k == "push.default":
		return true
	case section == "alias", section == "credential" && name == "helper":
		return true
	case section == "includeif" && name == "path":
		return true
	case section == "remote" && (name == "push" || name == "mirror"):
		return true
	case k == "init.templatedir":
		// git init and git clone copy the template's config and hooks.
		return true
	case section == "hook":
		// hook.<name>.command adds a hook, and hook.<name>.enabled=false or an
		// empty hook.<name>.event switches one off (git-config(1), hook.*).
		return true
	}

	return false
}

// commandGitKey reports whether git runs a config key's value as a shell
// command or a program, per git-config(1): core.pager, core.fsmonitor, and
// the rest below.
func commandGitKey(key string) bool {
	k := strings.ToLower(key)
	section, rest, _ := strings.Cut(k, ".")
	name := lastName(rest)

	switch k {
	case "core.fsmonitor", "core.pager", "core.sshcommand", "core.editor", "core.askpass", "core.gitproxy",
		"core.alternaterefscommand", "sequence.editor", "diff.external", "gpg.program", "uploadpack.packobjectshook",
		"gc.recentobjectshook", "interactive.difffilter", "imap.tunnel", "instaweb.httpd":
		return true
	}

	switch section {
	case "pager":
		return true
	case "diff":
		return name == "command" || name == "textconv"
	case "difftool", "mergetool", "browser", "man":
		return name == "cmd" || name == "path"
	case "guitool":
		return name == "cmd"
	case "merge":
		return name == "driver"
	case "filter":
		return name == "clean" || name == "smudge" || name == "process"
	case "gpg":
		return name == "program" || name == "defaultkeycommand"
	case "remote":
		return name == "uploadpack" || name == "receivepack"
	case "sendemail":
		return slices.Contains([]string{"tocmd", "cccmd", "headercmd", "sendmailcmd", "smtpserver"}, name)
	case "trailer":
		return name == "command" || name == "cmd"
	case "tar":
		return name == "command"
	case "submodule":
		// submodule.<name>.update = !command runs the command.
		return name == "update"
	}

	return false
}

// enablesExt reports whether setting key to value lets git use ext:: URLs,
// which run a command: ext is never allowed unless protocol.ext.allow or
// protocol.allow says otherwise (git-config(1), protocol.allow; transport.c
// get_protocol_config).
func enablesExt(key, value string) bool {
	k := strings.ToLower(key)

	return (k == "protocol.allow" || k == "protocol.ext.allow") && !strings.EqualFold(strings.TrimSpace(value), "never")
}

// extURL reports whether an argument is an ext:: URL, or an option that
// sets one; with anywhere, as in config keys such as url.<base>.insteadOf,
// it may appear anywhere. git-remote-ext(1) runs the URL's text as a
// command.
func extURL(arg string, anywhere bool) bool {
	lower := strings.ToLower(arg)
	if anywhere {
		return strings.Contains(lower, "ext::")
	}

	return strings.HasPrefix(lower, "ext::") || strings.Contains(lower, "=ext::")
}

// protectedSection reports whether renaming or removing a config section
// can change the keys protectedGitKey and commandGitKey guard.
func protectedSection(s string) bool {
	section, _, _ := strings.Cut(strings.ToLower(s), ".")

	return slices.Contains([]string{
		"core", "alias", "include", "includeif", "remote", "push", "credential", "pager", "diff", "difftool",
		"mergetool", "merge", "filter", "gpg", "sequence", "uploadpack", "hook", "protocol", "url", "browser", "man",
		"guitool", "gc", "interactive", "imap", "instaweb", "sendemail", "trailer", "tar", "submodule", "help",
	}, section)
}

// lastName returns a config key's final name, after its subsection.
func lastName(s string) string {
	if _, after, ok := strings.CutLast(s, "."); ok {
		return after
	}

	return s
}

// gitCall is a git command line after git's own options.
type gitCall struct {
	sub    field
	args   []field
	dir    string
	gitDir string
	// execPath is the --exec-path=<dir> git looks up git-<name> programs in.
	execPath string
	// config holds the -c and --config-env settings as key, value pairs.
	config [][2]string
}

var gitGlobalValues = []string{"-C", "-c", "--git-dir", "--work-tree", "--namespace", "--super-prefix", "--config-env", "--exec-path", "--list-cmds"}

func (c *checker) gitCall(cmd *command, st *state) (gitCall, error) {
	g := gitCall{dir: cmd.dir, gitDir: cmd.env["GIT_DIR"]}
	if v, ok := st.vars["GIT_DIR"]; ok && g.gitDir == "" {
		g.gitDir = v
	}

	args := cmd.args[1:]

	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a.s, "-") {
			g.sub, g.args = a, args[i+1:]

			return g, nil
		}

		name, value, attached := strings.Cut(a.s, "=")
		if a.s == "-C" || a.s == "-c" || !strings.HasPrefix(a.s, "--") {
			name, attached = a.s, false
		}

		if !slices.Contains(gitGlobalValues, name) {
			continue
		}

		if !attached {
			if i+1 >= len(args) {
				break
			}

			i++
			value = args[i].s
		}

		if err := g.global(name, value); err != nil {
			return g, err
		}
	}

	return g, nil
}

func (g *gitCall) global(name, value string) error {
	switch name {
	case "-C":
		g.dir = absPath(g.dir, value)
	case "--git-dir":
		g.gitDir = value
	case "--exec-path":
		g.execPath = value
	case "-c", "--config-env":
		key, v, err := configSetting("git "+name, value)
		if err != nil {
			return err
		}

		if name == "--config-env" && commandGitKey(key) {
			return deny(famGit, "git --config-env %s sets a command from a variable the guard cannot read", key)
		}

		g.config = append(g.config, [2]string{key, v})
	}

	return nil
}

// configSetting checks a key=value setting git -c or git clone -c makes. A
// key without "=" has no value, which git reads as true (config.c
// git_config_parse_parameter; parse.c git_parse_maybe_bool_text).
func configSetting(what, value string) (string, string, error) {
	key, v, hasValue := strings.Cut(value, "=")
	if !hasValue {
		v = "true"
	}
	if isUnresolved(key) {
		return key, v, deny(famGit, "cannot read the git config %s sets: %s", what, value)
	}

	if protectedGitKey(key) {
		return key, v, deny(famGit, "%s %s overrides config that guards hooks and commands", what, key)
	}

	if enablesExt(key, v) || extURL(value, true) {
		return key, v, deny(famGit, "%s %s lets an ext:: URL run any command", what, value)
	}

	return key, v, nil
}

// git applies the git rules.
func (c *checker) git(cmd *command, st *state) error {
	return c.gitCommand(cmd, st, true)
}

// dashedGit checks git-<name> as git <name>: git runs a builtin called by
// its dashed name as the builtin, without aliases (git.c cmd_main,
// "git-xxxx" is the same as "git xxxx"), and a helper such as
// git-credential-osxkeychain is what git <name> runs.
func (c *checker) dashedGit(cmd *command, st *state) error {
	sub := strings.TrimPrefix(baseName(cmd.args[0].s), "git-")

	return c.gitCommand(cmd.with(slices.Concat([]field{{s: "git"}, {s: sub}}, cmd.args[1:])), st, false)
}

func (c *checker) gitCommand(cmd *command, st *state, aliases bool) error {
	g, err := c.gitCall(cmd, st)
	if err != nil {
		return err
	}

	if err := c.gitSetup(g, cmd, st); err != nil {
		return err
	}

	if g.sub.s == "" {
		return nil
	}

	if isUnresolved(g.sub.s) {
		return deny(famGit, "cannot read the git subcommand %s", wordText(g.sub))
	}

	if err := c.gitWrites(g); err != nil {
		return err
	}

	if aliases {
		if judged, err := c.gitAlias(g, cmd, st); judged || err != nil {
			return err
		}
	}

	if f := gitRule(g.sub.s); f != nil {
		return f(c, g, cmd, st)
	}

	if slices.Contains(gitReaders, g.sub.s) {
		return c.gitReads(g, cmd)
	}

	return nil
}

// gitSetup checks what git reads before it runs a subcommand: config and
// environment that run programs or skip hooks, options whose value is a
// command, and the config a new repository gets.
func (c *checker) gitSetup(g gitCall, cmd *command, st *state) error {
	for _, kv := range g.config {
		if err := c.configArg("git -c "+kv[0], kv[0], kv[1], g.dir, st, false); err != nil {
			return err
		}
	}

	if err := c.writtenGitDir(g, st); err != nil {
		return err
	}

	for _, v := range []string{"HOME", "XDG_CONFIG_HOME"} {
		_, prefixed := cmd.env[v]
		if _, assigned := st.vars[v]; prefixed || assigned {
			return deny(famGit, "git with %s set reads another global git config, which can disable hooks", v)
		}
	}

	if err := c.gitCommandOptions(g, st); err != nil {
		return err
	}

	if err := hookSkips(g.sub.s, cmd, st); err != nil {
		return err
	}

	if g.sub.s == "clone" || g.sub.s == "init" {
		if err := c.trackRepo(g, st); err != nil {
			return err
		}
	}

	return gitEditor(g, cmd, st)
}

// gitEditor blocks an editor the command sets for git when git opens it on
// a message: the guard cannot read what it writes. An editor that leaves
// the text as it is, such as true, stays allowed.
func gitEditor(g gitCall, cmd *command, st *state) error {
	editor, set := commandEditor(g, cmd, st)
	if !set || !editorOpens(g) {
		return nil
	}

	switch strings.TrimSpace(editor) {
	case "", ":", "true", "/bin/true", "/usr/bin/true", "cat":
		return nil
	}

	return deny(famAttrib, "git %s runs the editor %s, which writes a message the guard cannot read; pass the message with -m or -F", g.sub.s, editor)
}

// commandEditor returns the editor this command sets for git, in git's
// order: GIT_EDITOR, core.editor, VISUAL, EDITOR (editor.c
// git_editor). VISUAL and EDITOR are taken even where the user's
// core.editor would win.
func commandEditor(g gitCall, cmd *command, st *state) (string, bool) {
	if v, ok := cmdVar(cmd, st, "GIT_EDITOR"); ok {
		return v, true
	}

	for _, kv := range slices.Backward(g.config) {
		if strings.EqualFold(kv[0], "core.editor") {
			return kv[1], true
		}
	}

	if v, ok := cmdVar(cmd, st, "VISUAL"); ok {
		return v, true
	}

	return cmdVar(cmd, st, "EDITOR")
}

// cmdVar returns a variable cmd sees: set for the command, or in the shell.
func cmdVar(cmd *command, st *state, name string) (string, bool) {
	if v, ok := cmd.env[name]; ok {
		return v, true
	}

	v, ok := st.vars[name]

	return v, ok
}

// editorOpens reports whether git opens the editor on a message:
// builtin/commit.c (no editor with -m, -F, -C, or a plain --fixup, unless
// -e), builtin/merge.c default_edit_option and sequencer.c should_edit
// (merge, pull, and revert edit on a terminal unless --no-edit or a
// message is given), git-tag(1) (an annotated tag without a message), and
// git-notes(1). rebase opens it to reword or squash.
func editorOpens(g gitCall) bool {
	spec := gitSpecs[g.sub.s]
	if g.sub.s == "notes" {
		spec = optSpec{short: "mFcC", long: []string{"--message", "--file", "--reuse-message", "--reedit-message", "--ref"}}
	}

	a := parseArgs(g.args, spec)
	message := a.has("-m", "--message", "-F", "--file")

	switch {
	case a.has("-e", "--edit"):
		return g.sub.s != "notes"
	case a.has("--no-edit"):
		return false
	}

	switch g.sub.s {
	case "commit":
		fixup, _ := a.value("--fixup")
		plainFixup := a.has("--fixup") && !strings.HasPrefix(fixup, "amend:") && !strings.HasPrefix(fixup, "reword:")

		return !message && !a.has("-C", "--reuse-message") && !plainFixup
	case "merge", "pull", "revert":
		return !message
	case "rebase":
		return true
	case "tag":
		return !message && a.has("-a", "--annotate", "-s", "--sign", "-u", "--local-user")
	case "notes":
		sub := a.operand(0)

		return sub == "edit" || (sub == "add" || sub == "append") && !message && !a.has("-C", "--reuse-message")
	}

	return false
}

// hookSkips blocks the variables that hook managers read to skip their
// hooks: HUSKY=0, LEFTHOOK=0, and pre-commit's SKIP.
func hookSkips(sub string, cmd *command, st *state) error {
	if !slices.Contains([]string{"commit", "push", "merge", "rebase", "am", "cherry-pick", "revert", "pull"}, sub) {
		return nil
	}

	value := func(name string) string {
		v, _ := cmdVar(cmd, st, name)

		return v
	}

	switch {
	case value("HUSKY") == "0":
		return deny(famGit, "HUSKY=0 skips the git hooks, as --no-verify does")
	case value("LEFTHOOK") == "0" || value("LEFTHOOK") == "false":
		return deny(famGit, "LEFTHOOK=%s skips the git hooks, as --no-verify does", value("LEFTHOOK"))
	case value("SKIP") != "":
		return deny(famGit, "SKIP=%s skips the git hooks, as --no-verify does", value("SKIP"))
	}

	return nil
}

type gitRuleFunc func(*checker, gitCall, *command, *state) error

func gitRule(sub string) gitRuleFunc {
	switch sub {
	case "push":
		return (*checker).gitPush
	case "commit":
		return (*checker).gitCommit
	case "merge", "rebase", "cherry-pick", "revert", "am", "pull":
		return (*checker).gitOnBranch
	case "reset":
		return (*checker).gitReset
	case "clean":
		return (*checker).gitClean
	case "checkout", "switch", "restore":
		return (*checker).gitCheckout
	case "stash":
		return (*checker).gitStash
	case "branch":
		return (*checker).gitBranch
	case "config":
		return (*checker).gitConfig
	case "tag":
		return (*checker).gitTag
	case "update-ref":
		return (*checker).gitUpdateRef
	case "symbolic-ref":
		return (*checker).gitSymbolicRef
	case "worktree":
		return (*checker).gitWorktree
	case "read-tree", "checkout-index":
		return (*checker).gitIndexToTree
	case "send-pack", "http-push":
		return func(_ *checker, g gitCall, _ *command, _ *state) error {
			return deny(famGit, "git %s pushes without the checks git push gets; use git push", g.sub.s)
		}
	case "submodule", "bisect", "filter-branch":
		return (*checker).gitRunsCommands
	case "rm":
		return (*checker).gitRm
	case "mv":
		return (*checker).gitMv
	case "commit-tree":
		return (*checker).gitCommitTree
	case "fetch":
		return (*checker).gitFetch
	case "add", "update-index", "hash-object":
		return (*checker).gitAdd
	case "notes":
		return (*checker).gitNotes
	}

	if strings.HasPrefix(sub, "credential") {
		return func(*checker, gitCall, *command, *state) error {
			return deny(famSecrets, "git credential prints stored credentials; ask the user")
		}
	}

	return nil
}

// gitCommandOpts lists, by subcommand, the options whose value git runs as a
// command, and the subcommand's short options that take a value, so that a
// cluster such as clone -qu <cmd> parses. Sources: git-ls-remote(1) and
// builtin/ls-remote.c (--exec), fetch-options.adoc (fetch, pull),
// git-clone(1), git-push(1), git-archive(1), git-fetch-pack(1),
// git-difftool(1), git-send-email(1), and git-instaweb(1), git v2.56.1.
var gitCommandOpts = map[string]struct {
	short string
	long  []string
}{
	"ls-remote":  {"o", []string{"--upload-pack", "--exec"}},
	"fetch":      {"jo", []string{"--upload-pack"}},
	"pull":       {"jsXo", []string{"--upload-pack"}},
	"clone":      {"boucj", []string{"-u", "--upload-pack"}},
	"push":       {"o", []string{"--receive-pack", "--exec"}},
	"archive":    {"o", []string{"--exec"}},
	"fetch-pack": {"", []string{"--upload-pack", "--exec"}},
	"difftool":   {"txX", []string{"-x", "--extcmd"}},
	"send-email": {"", []string{"--to-cmd", "--cc-cmd", "--header-cmd", "--sendmail-cmd", "--smtp-server"}},
	"instaweb":   {"dpb", []string{"-d", "--httpd"}},
}

// gitMessageSubs are the subcommands whose arguments include message text,
// which may mention ext:: without being a URL.
var gitMessageSubs = []string{"commit", "tag", "merge", "notes", "stash", "commit-tree"}

// gitCommandOptions checks the option values a subcommand runs as commands,
// and blocks ext:: URLs, which run the command they name.
func (c *checker) gitCommandOptions(g gitCall, st *state) error {
	if !slices.Contains(gitMessageSubs, g.sub.s) {
		for _, a := range g.args {
			if extURL(a.s, g.sub.s == "config") {
				return deny(famGit, "git %s %s: an ext:: URL runs a command; use an https or ssh URL", g.sub.s, a.s)
			}
		}
	}

	spec, ok := gitCommandOpts[g.sub.s]
	if !ok {
		return nil
	}

	args := expandLong(g.args, spec.long)
	for _, f := range parseArgs(args, optSpec{short: spec.short, long: spec.long}).values(spec.long...) {
		if err := c.commandValue("git "+g.sub.s+" "+f.name, f.value, g.dir, st); err != nil {
			return err
		}
	}

	return nil
}

// expandLong spells out the abbreviated long options in args that are a
// prefix of one in long. git accepts a unique prefix of a long option
// (gitcli(7)); an ambiguous one fails, so reading any prefix as the full
// option only errs toward checking more.
func expandLong(args []field, long []string) []field {
	out := slices.Clone(args)

	for i, a := range out {
		if a.s == "--" {
			break
		}

		name, value, eq := strings.Cut(a.s, "=")
		if len(name) < len("--x") || !strings.HasPrefix(name, "--") {
			continue
		}

		if j := slices.IndexFunc(long, func(full string) bool { return strings.HasPrefix(full, name) }); j >= 0 {
			out[i].s = long[j]
			if eq {
				out[i].s += "=" + value
			}
		}
	}

	return out
}

// gitRunsCommands checks the commands git submodule foreach, git bisect run,
// and the git filter-branch filters run.
func (c *checker) gitRunsCommands(g gitCall, cmd *command, st *state) error {
	args := strs(g.args)

	switch g.sub.s {
	case "submodule":
		if i := slices.Index(args, "foreach"); i >= 0 {
			rest := slices.DeleteFunc(slices.Clone(args[i+1:]), func(s string) bool { return s == "--recursive" || s == "-q" || s == "--quiet" })

			return c.commandValue("git submodule foreach", strings.Join(rest, " "), g.dir, st)
		}
	case "bisect":
		if len(g.args) > 1 && g.args[0].s == "run" {
			_, err := c.run(cmd.with(g.args[1:]), st.clone())

			return err
		}
	case "filter-branch":
		a := parseArgs(g.args, optSpec{long: []string{
			"--env-filter", "--tree-filter", "--index-filter", "--parent-filter", "--msg-filter", "--commit-filter",
			"--tag-name-filter", "--subdirectory-filter", "--original", "-d", "--state-branch",
		}})
		for _, f := range a.flags {
			if strings.HasSuffix(f.name, "-filter") && f.name != "--subdirectory-filter" {
				if err := c.commandValue("git filter-branch "+f.name, f.value, g.dir, st); err != nil {
					return err
				}
			}
		}

		return c.onProtected(g, st, "git filter-branch")
	}

	return nil
}

// gitUpdateRef blocks moving or deleting a protected branch directly: by
// name, through HEAD while it is checked out, or in the commands --stdin
// reads (git-update-ref(1)).
func (c *checker) gitUpdateRef(g gitCall, cmd *command, st *state) error {
	a := parseArgs(g.args, optSpec{short: "m"})

	for _, f := range g.args {
		if isUnresolved(f.s) {
			return deny(famGit, "cannot read the argument %s of git update-ref", wordText(f))
		}
	}

	records, err := updateRefRecords(a, cmd)
	if err != nil {
		return err
	}

	for _, rec := range records {
		if err := c.updateRefRecord(g, a, rec[0], rec[1:], st); err != nil {
			return err
		}
	}

	return nil
}

// updateRefRecord checks one change git update-ref makes: verb, then the
// ref and its values.
func (c *checker) updateRefRecord(g gitCall, a argv, verb string, words []string, st *state) error {
	// Deleting a branch drops its unmerged work, as git branch -D does.
	if strings.HasSuffix(verb, "delete") && len(words) > 0 && strings.HasPrefix(words[0], "refs/heads/") {
		return deny(famGit, "git update-ref deletes the branch %s, unmerged work included; use git branch -d", shortRef(words[0]))
	}

	for _, w := range words {
		if isProtectedBranch(shortRef(w)) {
			return deny(famGit, "git update-ref changes the protected branch %s", shortRef(w))
		}
	}

	// HEAD stands for the branch it points to, unless --no-deref.
	if len(words) > 0 && (words[0] == "HEAD" || words[0] == "@") && !a.has("--no-deref") {
		if b, _, _ := c.branchOf(g.dir, g.gitDir, st); isProtectedBranch(b) {
			return deny(famGit, "git update-ref %s changes the protected branch %s", words[0], b)
		}
	}

	return nil
}

// updateRefRecords returns what git update-ref changes, each a command, a
// ref, and its values: the operands, or with --stdin each line, <command>
// SP <ref> ..., NUL-separated with -z.
func updateRefRecords(a argv, cmd *command) ([][]string, error) {
	if !a.has("--stdin") {
		verb := "update"
		if a.has("-d") {
			verb = "delete"
		}

		return [][]string{append([]string{verb}, strs(a.pos)...)}, nil
	}

	if cmd.stdin == nil || !cmd.stdin.known {
		return nil, deny(famGit, "cannot read the refs git update-ref --stdin changes")
	}

	var records [][]string

	for rec := range strings.FieldsFuncSeq(cmd.stdin.text, func(r rune) bool { return r == 0 || r == '\n' }) {
		if words := strings.Fields(rec); len(words) > 1 {
			records = append(records, words)
		}
	}

	return records, nil
}

// gitSymbolicRef tracks git symbolic-ref HEAD <ref>, which moves HEAD onto
// another branch as git switch does, without touching the files. git
// refuses to point HEAD outside refs/ (builtin/symbolic-ref.c, v2.56.1).
func (c *checker) gitSymbolicRef(g gitCall, _ *command, st *state) error {
	a := parseArgs(g.args, optSpec{short: "m"})
	if len(a.pos) != 2 || a.pos[0].s != "HEAD" || g.dir == "" {
		return nil
	}

	top, ok := st.repoTop(g.dir)
	ref := a.pos[1].s

	switch {
	case !ok:
	case isUnresolved(ref):
		st.heads[top] = unresolved
	case strings.HasPrefix(ref, "refs/heads/"):
		st.heads[top] = shortRef(ref)
	case strings.HasPrefix(ref, "refs/"):
		// Not a branch: commits move a ref that git push does not name.
		st.heads[top] = ""
	}

	return nil
}

// gitWorktree blocks git worktree remove --force, which deletes a worktree
// with uncommitted changes, and add -B of a protected branch, which resets
// it. It tracks the branch git worktree add checks out: -b or -B, the
// commit-ish, or else the path's base name (git-worktree(1)).
func (c *checker) gitWorktree(g gitCall, _ *command, st *state) error {
	a := parseArgs(g.args, optSpec{short: "bB", long: []string{"--reason"}})

	switch a.operand(0) {
	case "remove":
		if a.has("-f", "--force") {
			return deny(famGit, "git worktree remove --force discards the worktree's uncommitted changes")
		}
	case "add":
		if b, ok := a.value("-B"); ok && isProtectedBranch(b) {
			return deny(famGit, "git worktree add -B resets the protected branch %s", b)
		}

		path := a.operand(1)
		if path == "" || g.dir == "" {
			return nil
		}

		branch, ok := a.value("-b", "-B")

		switch {
		case ok:
		case a.has("-d", "--detach"):
			branch = ""
		case a.operand(2) != "":
			branch = shortRef(a.operand(2))
		default:
			branch = filepath.Base(path)
		}

		st.newRepo(absPath(g.dir, path), branch, !a.has("--orphan"))
	}

	return nil
}

// gitIndexToTree blocks git read-tree -u --reset and git checkout-index -f
// -a, which overwrite the working tree and discard uncommitted changes
// (git-read-tree(1), git-checkout-index(1)).
func (c *checker) gitIndexToTree(g gitCall, _ *command, _ *state) error {
	a := parseArgs(g.args, optSpec{long: []string{"--prefix", "--stage", "--index-output", "--super-prefix"}})

	if g.sub.s == "read-tree" {
		if a.has("-u") && a.has("--reset") {
			return deny(famGit, "git read-tree -u --reset discards uncommitted work")
		}

		return nil
	}

	switch {
	case !a.has("-f", "--force"):
		return nil
	case a.has("-a", "--all"):
		return deny(famGit, "git checkout-index -f -a discards uncommitted work")
	case a.has("--stdin"):
		return deny(famGit, "git checkout-index -f --stdin can discard changes to any file")
	}

	return c.checkoutSpecs(g, a.pos)
}

// gitAdd blocks staging a secret file, which puts it into a commit and into
// git diff output.
// gitAdd blocks storing a secret file in git: git add, git update-index
// --add, and git hash-object -w, whose --stdin-paths and --stdin read the
// paths from standard input (git-update-index(1), git-hash-object(1)).
func (c *checker) gitAdd(g gitCall, cmd *command, _ *state) error {
	a := parseArgs(g.args, optSpec{short: "t", long: []string{"--chmod", "--pathspec-from-file", "--path", "--cacheinfo"}})
	verb := "git add stages"

	switch {
	case g.sub.s == "update-index" && !a.has("--add"), g.sub.s == "hash-object" && !a.has("-w"):
		return nil
	case g.sub.s == "update-index":
		verb = "git update-index --add stages"
	case g.sub.s == "hash-object":
		verb = "git hash-object -w stores"
	}

	paths := a.pos
	if a.has("--stdin-paths") || g.sub.s == "update-index" && a.has("--stdin") {
		if cmd.stdin == nil || !cmd.stdin.known {
			return deny(famSecrets, "cannot read the paths %s from standard input", verb)
		}

		for _, line := range strings.FieldsFunc(cmd.stdin.text, func(r rune) bool { return r == '\n' || r == 0 }) {
			paths = append(paths, field{s: line})
		}
	}

	for _, p := range paths {
		// A pathspec's * also matches a leading dot.
		if hasGlob(p.s) && targetsSecretsAll(p.s) && g.sub.s == "add" {
			return deny(famSecrets, "%s the secret files %s matches; keep them out of git or ask the user", verb, p.s)
		}

		if hit, ok := c.secretArg(g.dir, p.s); ok {
			return deny(famSecrets, "%s the secret file %s; keep it out of git or ask the user", verb, hit)
		}
	}

	return nil
}

// gitNotes checks the text git notes add and append attach to a commit.
func (c *checker) gitNotes(g gitCall, cmd *command, st *state) error {
	a := parseArgs(g.args, optSpec{short: "mFcC", long: []string{
		"--message", "--file", "--reuse-message", "--reedit-message", "--ref", "--strategy", "--separator",
	}})

	return c.attribution("note", g.args, a.values("-F", "--file"), g.dir, cmd, st)
}

// gitSpecs lists the options that take a value, per subcommand.
var gitSpecs = map[string]optSpec{
	"commit": {short: "mFCctSu", long: []string{
		"--message", "--file", "--reuse-message", "--reedit-message", "--fixup", "--squash", "--author", "--date",
		"--template", "--cleanup", "--trailer", "--pathspec-from-file",
	}},
	"merge":       {short: "mFsXS", long: []string{"--message", "--file", "--strategy", "--strategy-option", "--into-name"}},
	"push":        {short: "o", long: []string{"--push-option", "--repo", "--receive-pack", "--exec"}},
	"rebase":      {short: "sXx", long: []string{"--onto", "--strategy", "--strategy-option", "--exec", "--rebase-merges", "--whitespace"}},
	"pull":        {short: "sX", long: []string{"--strategy", "--strategy-option", "--depth", "--shallow-since"}},
	"cherry-pick": {short: "mXs", long: []string{"--mainline", "--strategy", "--strategy-option"}},
	"revert":      {short: "mXs", long: []string{"--mainline", "--strategy", "--strategy-option"}},
	"am":          {short: "pC", long: []string{"--whitespace", "--directory", "--exclude", "--include", "--patch-format"}},
	"reset":       {long: []string{"--pathspec-from-file"}},
	"clean":       {short: "e", long: []string{"--exclude"}},
	"checkout":    {short: "bB", long: []string{"--orphan", "--conflict", "--pathspec-from-file"}},
	"switch":      {short: "cC", long: []string{"--create", "--force-create", "--orphan", "--conflict"}},
	"restore":     {short: "s", long: []string{"--source", "--conflict", "--pathspec-from-file"}},
	"branch":      {short: "ut", long: []string{"--set-upstream-to", "--contains", "--no-contains", "--merged", "--no-merged", "--points-at", "--sort", "--format", "--color"}},
	"tag":         {short: "mFu", long: []string{"--message", "--file", "--local-user", "--cleanup", "--sort", "--format", "--contains", "--points-at", "--trailer"}},
	"config":      {short: "f", long: []string{"--file", "--blob", "--type", "--default", "--comment", "--value"}},
	"stash":       {short: "m", long: []string{"--message", "--pathspec-from-file"}},
}

// gitArgs parses a subcommand's arguments and blocks hook bypasses and
// words the rules cannot read.
func gitArgs(g gitCall) (argv, error) {
	a := parseArgs(g.args, gitSpecs[g.sub.s])

	for _, f := range a.flags {
		if longPrefix(f.name, "--no-verify", len("--no-v")) {
			return a, deny(famGit, "git %s %s skips the git hooks", g.sub.s, f.name)
		}

		if f.name == "-n" && g.sub.s == "commit" {
			return a, deny(famGit, "git commit -n skips the git hooks")
		}
	}

	for _, f := range g.args {
		if isUnresolved(f.s) {
			return a, deny(famGit, "cannot read the argument %s of git %s", wordText(f), g.sub.s)
		}
	}

	return a, nil
}

// branchOf returns the branch checked out in dir, whether it is known, and
// whether it has a commit yet.
func (c *checker) branchOf(dir, gitDir string, st *state) (string, bool, bool) {
	var r repo

	switch {
	case gitDir != "":
		p := absPath(dir, gitDir)
		if p == "" {
			return "", false, true
		}

		r = repo{top: filepath.Dir(p), gitDir: p, common: p}
	case dir == "":
		return "", false, true
	default:
		found, ok := findRepo(dir)
		if top := st.madeRepo(dir); len(top) > len(found.top) {
			b := st.heads[top]

			return b, !isUnresolved(b), st.born[top]
		}

		if !ok {
			return "", true, true
		}

		r = found
	}

	if b, ok := st.heads[r.top]; ok {
		return b, !isUnresolved(b), true
	}

	b, born := r.head()

	return b, true, born || st.born[r.top]
}

// madeRepo returns the top of the repository that git clone or git init
// made earlier in this command and that holds dir, or "".
func (s *state) madeRepo(dir string) string {
	top := ""

	for k := range s.heads {
		if _, made := s.born[k]; made && within(dir, k) && len(k) > len(top) && !exists(filepath.Join(k, ".git")) {
			top = k
		}
	}

	return top
}

// repoTop returns the key the state keeps a repository's branch under.
func (s *state) repoTop(dir string) (string, bool) {
	r, ok := findRepo(dir)
	if top := s.madeRepo(dir); len(top) > len(r.top) {
		return top, true
	}

	return r.top, ok
}

// newGitDir remembers the git directory git init or git clone makes outside
// a .git folder: a bare repository, a mirror, --separate-git-dir, or
// GIT_DIR (git-init(1), git-clone(1)).
func (c *checker) newGitDir(g gitCall, a argv, dir string) {
	switch sep, _ := a.value("--separate-git-dir"); {
	case a.has("--bare") || g.sub.s == "clone" && a.has("--mirror"):
		c.gitDirs = append(c.gitDirs, absPath(g.dir, dir))
	case sep != "":
		c.gitDirs = append(c.gitDirs, absPath(g.dir, sep))
	case g.gitDir != "":
		c.gitDirs = append(c.gitDirs, absPath(g.dir, g.gitDir))
	}
}

// trackRepo checks the config git clone or git init writes into the
// repository it makes, and remembers the repository: its branch, unknown
// unless given, and whether it has a commit yet.
func (c *checker) trackRepo(g gitCall, st *state) error {
	a := parseArgs(expandLong(g.args, []string{"--template", "--config"}), optSpec{short: "boucj", long: []string{
		"--branch", "--origin", "--upload-pack", "--template", "--reference", "--config", "--separate-git-dir", "--depth",
		"--jobs", "--filter", "--initial-branch", "--object-format", "--shallow-since", "--shallow-exclude",
	}})

	// git copies the template directory, config and hooks included, into
	// the new repository (setup.c copy_templates); an empty one copies
	// nothing.
	if t, _ := a.value("--template"); t != "" {
		return deny(famGit, "git %s --template copies config and hooks the guard cannot check into the new repository; drop --template", g.sub.s)
	}

	for _, f := range a.values("-c", "--config") {
		if g.sub.s != "clone" {
			break
		}

		key, v, err := configSetting("git clone "+f.name, f.value)
		if err != nil {
			return err
		}

		if err := c.configArg("git clone "+f.name+" "+key, key, v, g.dir, st, true); err != nil {
			return err
		}
	}

	dir := a.operand(0)
	if g.sub.s == "clone" {
		dir = a.operand(1)
		if dir == "" {
			dir = strings.TrimSuffix(urlBase(a.operand(0), true), ".git")
		}
	}

	if dir == "" {
		dir = "."
	}

	branch, ok := a.value("-b", "--branch", "--initial-branch")
	if !ok {
		branch = unresolved
	}

	c.newGitDir(g, a, dir)
	st.newRepo(absPath(g.dir, dir), branch, g.sub.s == "clone")

	return nil
}

// newRepo remembers a repository this command made at top, unless one was
// there already.
func (s *state) newRepo(top, branch string, born bool) {
	if top == "" || exists(filepath.Join(top, ".git")) {
		return
	}

	s.heads[top] = branch
	s.born[top] = born
}

// onProtected blocks an action that changes the history of the branch
// checked out in g's directory when that branch is protected.
func (c *checker) onProtected(g gitCall, st *state, action string) error {
	b, known, born := c.branchOf(g.dir, g.gitDir, st)

	switch {
	case !born:
		// The first commit on an unborn branch, as after git init.
		return nil
	case !known:
		return deny(famGit, "cannot read the branch %s would change", action)
	case isProtectedBranch(b):
		return deny(famGit, "%s on the protected branch %s; work on a feature branch", action, b)
	}

	return nil
}

func (c *checker) gitPush(g gitCall, _ *command, st *state) error {
	a, err := gitArgs(g)
	if err != nil {
		return err
	}

	if a.has("-n", "--dry-run") || slices.ContainsFunc(a.flags, func(f flagArg) bool { return longPrefix(f.name, "--dry-run", 4) }) {
		return nil
	}

	for _, f := range a.flags {
		if longPrefix(f.name, "--all", 4) || longPrefix(f.name, "--mirror", 4) || longPrefix(f.name, "--branches", 4) {
			return deny(famGit, "git push %s pushes every branch, protected ones included", f.name)
		}
	}

	force := a.has("-f", "--force")
	if force {
		return deny(famGit, "git push --force overwrites remote history; use --force-with-lease")
	}

	leaseAll := false
	leased := map[string]bool{}

	for _, f := range a.flags {
		switch {
		case f.name != "--force-with-lease":
		case !f.hasValue:
			leaseAll = true
		default:
			ref, _, _ := strings.Cut(f.value, ":")
			leased[shortRef(ref)] = true
		}
	}

	deleting := a.has("-d", "--delete")
	if len(a.pos) <= 1 {
		if a.has("--tags") {
			return nil
		}

		return c.pushCurrent(g, st)
	}

	for _, ref := range a.pos[1:] {
		if err := c.pushRef(g, st, ref.s, deleting, leaseAll, leased); err != nil {
			return err
		}
	}

	return nil
}

func (c *checker) pushCurrent(g gitCall, st *state) error {
	b, known, _ := c.branchOf(g.dir, g.gitDir, st)
	if !known {
		return deny(famGit, "cannot read the current branch that git push pushes")
	}

	if isProtectedBranch(b) {
		return deny(famGit, "git push pushes the current branch %s, which is protected", b)
	}

	return nil
}

func shortRef(ref string) string {
	ref = strings.TrimPrefix(ref, "+")
	if rest, ok := strings.CutPrefix(ref, "refs/heads/"); ok {
		return rest
	}

	return strings.TrimPrefix(ref, "heads/")
}

func (c *checker) pushRef(g gitCall, st *state, spec string, deleting, leaseAll bool, leased map[string]bool) error {
	forced := strings.HasPrefix(spec, "+")
	src, dst, hasColon := strings.Cut(strings.TrimPrefix(spec, "+"), ":")

	if !hasColon {
		dst = src
	}

	switch {
	case hasColon && dst == "":
		return deny(famGit, "git push %s pushes every matching branch, protected ones included", spec)
	case dst == "HEAD" || dst == "@":
		b, known, _ := c.branchOf(g.dir, g.gitDir, st)
		if !known {
			return deny(famGit, "cannot read the branch git push %s pushes", spec)
		}

		dst = b
	case hasGlob(dst):
		return deny(famGit, "git push %s can push protected branches", spec)
	}

	dst = shortRef(dst)
	if isProtectedBranch(dst) {
		if deleting || (hasColon && src == "") {
			return deny(famGit, "git push deletes the protected branch %s", dst)
		}

		return deny(famGit, "git push to the protected branch %s; open a pull request instead", dst)
	}

	if forced && !leaseAll && !leased[dst] {
		return deny(famGit, "git push %s force-pushes without --force-with-lease", spec)
	}

	return nil
}

func (c *checker) gitCommit(g gitCall, cmd *command, st *state) error {
	a := parseArgs(g.args, gitSpecs["commit"])

	// A template is the message the editor starts from (git-commit(1)).
	files := a.values("-F", "--file", "-t", "--template")
	for _, kv := range g.config {
		if strings.EqualFold(kv[0], "commit.template") {
			files = append(files, flagArg{name: "-c commit.template", value: kv[1], hasValue: true})
		}
	}

	if err := c.attribution("commit message", g.args, files, g.dir, cmd, st); err != nil {
		return err
	}

	if _, err := gitArgs(g); err != nil {
		return err
	}

	if err := trailerCredit(a.values("--trailer")); err != nil {
		return err
	}

	for _, f := range a.values("--author") {
		if err := aiIdentity("git commit --author", f.value); err != nil {
			return err
		}
	}

	if err := c.onProtected(g, st, "git commit"); err != nil {
		return err
	}

	if top, ok := st.repoTop(g.dir); ok && g.gitDir == "" {
		st.born[top] = true
	}

	return nil
}

// trailerCredit blocks a --trailer whose value is an AI tool, whatever its
// key: trailer.<alias>.key and a key's prefix can stand for Co-authored-by
// (git-interpret-trailers(1), trailer.<key-alias>.key; trailer.c
// token_matches_item).
func trailerCredit(trailers []flagArg) error {
	for _, t := range trailers {
		i := strings.IndexAny(t.value, ":=")
		if aiCredit(strings.Replace(t.value, "=", ":", 1)) != "" || i >= 0 && aiCredit("Co-authored-by: "+t.value[i+1:]) != "" {
			return deny(famAttrib, "the trailer %q credits an AI tool", t.value)
		}
	}

	return nil
}

// gitCommitTree checks the message of git commit-tree: -m, -F, or standard
// input when neither is given (builtin/commit-tree.c).
func (c *checker) gitCommitTree(g gitCall, cmd *command, st *state) error {
	a := parseArgs(g.args, optSpec{short: "pmF"})

	files := a.values("-F")
	if !a.has("-m", "-F") {
		files = append(files, flagArg{name: "-F", value: "-", hasValue: true})
	}

	return c.attribution("commit message", g.args, files, g.dir, cmd, st)
}

// gitFetch blocks git fetch that force-moves a local protected branch: a
// refspec with + or --force whose destination is one, or a glob over
// refs/heads (git-fetch(1), <refspec>). Without force, git only
// fast-forwards it.
func (c *checker) gitFetch(g gitCall, _ *command, _ *state) error {
	a := parseArgs(g.args, optSpec{short: "jo", long: []string{
		"--depth", "--deepen", "--shallow-since", "--shallow-exclude", "--refmap", "--server-option", "--upload-pack",
		"--jobs", "--negotiation-tip", "--filter", "--submodule-prefix", "--recurse-submodules-default",
	}})
	if a.has("--multiple") || len(a.pos) < 2 {
		return nil
	}

	force := a.has("-f", "--force")

	for _, spec := range a.pos[1:] {
		_, dst, ok := strings.Cut(strings.TrimPrefix(spec.s, "+"), ":")
		if !ok || !force && !strings.HasPrefix(spec.s, "+") {
			continue
		}

		if b := shortRef(dst); isProtectedBranch(b) || hasGlob(dst) && strings.HasPrefix(dst, "refs/heads/") {
			return deny(famGit, "git fetch %s force-moves the local branch %s; fetch into a remote-tracking branch", spec.s, b)
		}
	}

	return nil
}

// gitOnBranch covers merge, rebase, cherry-pick, revert, am, and pull.
func (c *checker) gitOnBranch(g gitCall, cmd *command, st *state) error {
	if g.sub.s == "merge" {
		m := parseArgs(g.args, gitSpecs["merge"])
		if err := c.attribution("merge message", g.args, m.values("-F", "--file"), g.dir, cmd, st); err != nil {
			return err
		}
	}

	a, err := gitArgs(g)
	if err != nil {
		return err
	}

	if a.has("--abort", "--quit", "--show-current-patch") {
		return nil
	}

	for _, x := range a.values("-x", "--exec") {
		if err := c.commandValue("git rebase --exec", x.value, g.dir, st); err != nil {
			return err
		}
	}

	switch g.sub.s {
	case "pull":
		return nil
	case "merge":
		if a.has("--ff-only") {
			return nil
		}
	case "cherry-pick", "revert":
		if a.has("-n", "--no-commit") {
			return nil
		}
	case "rebase":
		// git rebase [<upstream> [<branch>]], or --root [<branch>].
		at := 1
		if a.has("--root") {
			at = 0
		}

		if b := a.operand(at); b != "" {
			if isProtectedBranch(shortRef(b)) {
				return deny(famGit, "git rebase rewrites the protected branch %s", b)
			}

			return nil
		}
	}

	return c.onProtected(g, st, "git "+g.sub.s)
}

func (c *checker) gitReset(g gitCall, _ *command, st *state) error {
	a, err := gitArgs(g)
	if err != nil {
		return err
	}

	for _, f := range a.flags {
		if longPrefix(f.name, "--hard", 4) {
			return deny(famGit, "git reset --hard discards uncommitted work")
		}
	}

	if a.has("-p", "--patch", "--pathspec-from-file") || a.dashdash >= 0 || len(a.pos) > 1 {
		return nil
	}

	// Resetting to HEAD, or to a path, unstages without moving the branch.
	if op := a.operand(0); op == "HEAD" || op == "@" || op != "" && exists(absPath(g.dir, op)) {
		return nil
	}

	moves := len(a.pos) == 1 || slices.ContainsFunc(a.flags, func(f flagArg) bool {
		return longPrefix(f.name, "--soft", 4) || longPrefix(f.name, "--mixed", 4) ||
			longPrefix(f.name, "--merge", 4) || longPrefix(f.name, "--keep", 4)
	})
	if !moves {
		return nil
	}

	return c.onProtected(g, st, "git reset")
}

func (c *checker) gitClean(g gitCall, _ *command, _ *state) error {
	a, err := gitArgs(g)
	if err != nil {
		return err
	}

	if a.has("-n") || slices.ContainsFunc(a.flags, func(f flagArg) bool { return longPrefix(f.name, "--dry-run", 4) }) {
		return nil
	}

	return deny(famGit, "git clean deletes untracked files; preview with git clean -n")
}

// wholeTreeSpec reports whether a pathspec covers the whole working tree or
// a glob of it. Long magic, as in :(glob), counts as a glob; an excluding
// pathspec only takes paths away.
func (c *checker) wholeTreeSpec(spec, dir, gitDir string) bool {
	magic, path := pathspecMagic(spec)
	s := strings.TrimSuffix(path, "/")

	switch {
	case slices.Contains(magic, "exclude"):
		return false
	case slices.ContainsFunc(magic, func(m string) bool { return m != "top" && m != "literal" }):
		// glob, icase, and attr magic may match across the tree.
		return true
	case s == "." || s == "" || hasGlob(s) && !slices.Contains(magic, "literal"):
		return true
	}

	p := absPath(dir, s)
	if slices.Contains(magic, "top") {
		p = ""
		if r, ok := findRepo(dir); ok {
			p = absPath(r.top, s)
		}
	}

	if p == "" || gitDir != "" {
		return false
	}

	r, ok := findRepo(dir)

	return ok && within(r.top, p)
}

func (c *checker) gitCheckout(g gitCall, _ *command, st *state) error {
	a, err := gitArgs(g)
	if err != nil {
		return err
	}

	sub := g.sub.s

	for _, f := range a.flags {
		if f.name == "-f" || longPrefix(f.name, "--force", len("--forc")) || f.name == "--discard-changes" {
			return deny(famGit, "git %s %s discards local changes", sub, f.name)
		}
	}

	if a.has("--pathspec-from-file") {
		return deny(famGit, "git %s --pathspec-from-file can discard changes to any file", sub)
	}

	if b, ok := a.value("-B", "-C", "--force-create"); ok && isProtectedBranch(b) {
		return deny(famGit, "git %s resets the protected branch %s", sub, b)
	}

	staged := a.has("-S", "--staged")
	worktree := a.has("-W", "--worktree") || !staged

	if sub == "restore" && !worktree {
		return nil
	}

	specs := a.pos
	if sub == "checkout" && a.dashdash < 0 && len(specs) > 0 && !c.wholeTreeSpec(specs[0].s, g.dir, g.gitDir) {
		specs = specs[1:]
	}

	if sub != "switch" {
		if err := c.checkoutSpecs(g, specs); err != nil {
			return err
		}
	}

	c.trackHead(g, a, st)

	return nil
}

// checkoutSpecs blocks pathspecs that discard changes across the working
// tree or overwrite the files that enforce the guard.
func (c *checker) checkoutSpecs(g gitCall, specs []field) error {
	if allExclude(specs) {
		return deny(famGit, "git %s with only excluding pathspecs discards changes across the rest of the working tree", g.sub.s)
	}

	for _, s := range specs {
		if c.wholeTreeSpec(s.s, g.dir, g.gitDir) {
			return deny(famGit, "git %s %s discards changes across the working tree", g.sub.s, s.s)
		}

		if what := c.protected(c.specPath(g, s.s)); what != "" {
			return deny(famSelf, "git %s %s overwrites %s", g.sub.s, s.s, what)
		}
	}

	return nil
}

// trackHead remembers the branch a checkout or switch moves to, for the
// commands after it.
func (c *checker) trackHead(g gitCall, a argv, st *state) {
	if g.sub.s == "restore" || g.dir == "" {
		return
	}

	top, ok := st.repoTop(g.dir)
	if !ok {
		return
	}

	if v, ok := a.value("-b", "-B", "-c", "-C", "--create", "--force-create", "--orphan"); ok {
		st.heads[top] = v

		return
	}

	if a.has("--detach", "-d") {
		st.heads[top] = ""

		return
	}

	if a.dashdash < 0 && len(a.pos) == 1 {
		b := a.pos[0].s

		switch {
		case b == "-" || strings.HasPrefix(b, "@{"):
			b = unresolved
		case a.has("-t", "--track"):
			// --track origin/main makes a local main.
			_, b, _ = strings.Cut(b, "/")
		}

		st.heads[top] = b
	}
}

func (c *checker) gitStash(g gitCall, _ *command, st *state) error {
	a, err := gitArgs(g)
	if err != nil {
		return err
	}

	untracked := a.has("-u", "--include-untracked", "--only-untracked")

	switch sub := a.operand(0); {
	case sub == "drop" || sub == "clear":
		return deny(famGit, "git stash %s deletes stashed work", sub)
	case sub == "show" && untracked && (a.has("-p", "--patch") || !a.has("--stat", "--name-only", "--name-status", "--numstat", "--shortstat", "--summary")):
		return deny(famSecrets, "git stash show --include-untracked prints untracked files, secrets included; show the tracked changes with git stash show -p")
	case sub != "" && sub != "push" && sub != "save":
		return nil
	case a.has("-a", "--all"):
		// --all stashes ignored files as well (git-stash(1)).
		top, _ := st.repoTop(g.dir)
		if hit, ok := c.reach(top, &treeScan{verb: "git stash --all"}); ok && top != "" {
			return deny(famSecrets, "git stash --all stores the secret file %s in git; stash without --all, or ask the user", displayPath(g.dir, hit))
		}
	case untracked && c.ignoreChanged(g.dir, st):
		// The ignore rules on disk are not the ones git stash will read.
		top, _ := st.repoTop(g.dir)
		if hit, ok := c.reach(top, &treeScan{verb: "git stash --include-untracked"}); ok && top != "" {
			return deny(famSecrets, "git stash --include-untracked stores the secret file %s in git once this command changed what git ignores; ask the user", displayPath(g.dir, hit))
		}
	case untracked:
		return c.stashUntracked(g, st)
	}

	return nil
}

// ignoreChanged reports whether this command wrote a file that says what git
// ignores in the repository that holds dir: a .gitignore, .git/info/exclude,
// or the default core.excludesFile (gitignore(5)).
func (c *checker) ignoreChanged(dir string, st *state) bool {
	top, _ := st.repoTop(dir)

	for _, p := range c.writtenFiles(st) {
		switch {
		case filepath.Base(p) == ".gitignore" && within(p, top),
			strings.HasSuffix(filepath.ToSlash(p), "/.git/info/exclude"),
			c.home != "" && p == filepath.Join(c.home, ".config", "git", "ignore"):
			return true
		}
	}

	return false
}

// stashUntracked blocks git stash --include-untracked when an untracked
// file that .gitignore does not cover is a secret: git ls-files --others
// --exclude-standard lists the files it stashes.
func (c *checker) stashUntracked(g gitCall, st *state) error {
	top, ok := st.repoTop(g.dir)
	if !ok || !exists(top) {
		return nil
	}

	out, err := c.gitOutput(gitNeed{kind: lookupUntracked, dir: top}, "for the untracked files git stash --include-untracked stores")
	if err != nil {
		return err
	}

	for name := range strings.SplitSeq(out, "\x00") {
		// git stores a symlink's target path, not the file it points to.
		if p := filepath.Join(top, name); name != "" && c.secretPath(p) {
			return deny(famSecrets, "git stash --include-untracked stores the secret file %s in git; add it to .gitignore, or ask the user", displayPath(g.dir, p))
		}
	}

	return nil
}

func (c *checker) gitBranch(g gitCall, _ *command, _ *state) error {
	a := parseArgs(g.args, gitSpecs["branch"])

	force := a.has("-f", "--force")
	moves := a.has("-m", "-M", "-c", "-C", "--move", "--copy")

	// git branch -d refuses unmerged branches, so names it cannot read are
	// safe there; forced and renaming forms need them.
	if force || moves || a.has("-D") {
		if _, err := gitArgs(g); err != nil {
			return err
		}
	}

	if a.has("-D") || (force && a.has("-d", "--delete")) {
		return deny(famGit, "git branch -D deletes a branch with unmerged work; use -d")
	}

	if force && slices.ContainsFunc(a.pos, func(f field) bool { return isProtectedBranch(f.s) }) {
		return deny(famGit, "git branch --force moves a protected branch")
	}

	if target := a.operand(len(a.pos) - 1); moves && isProtectedBranch(target) {
		return deny(famGit, "git branch renames or copies onto the protected branch %s", target)
	}

	return nil
}

var (
	configReadVerbs  = []string{"get", "list"}
	configWriteVerbs = []string{"set", "unset", "rename-section", "remove-section", "edit"}
	configReadFlags  = []string{"--get", "--get-all", "--get-regexp", "--get-urlmatch", "--get-color", "--get-colorbool", "-l", "--list"}
	configWriteFlags = []string{"--add", "--replace-all", "--unset", "--unset-all", "--rename-section", "--remove-section"}
)

func (c *checker) gitConfig(g gitCall, cmd *command, st *state) error {
	a, err := gitArgs(g)
	if err != nil {
		return err
	}

	if a.has("-e", "--edit") || a.operand(0) == "edit" {
		return deny(famGit, "git config --edit can change any git config")
	}

	keys := a.pos
	write := false

	switch {
	case slices.Contains(configReadVerbs, a.operand(0)):
		return nil
	case slices.Contains(configWriteVerbs, a.operand(0)):
		write, keys = true, a.pos[1:]
	case a.has(configWriteFlags...):
		write = true
	case a.has(configReadFlags...):
		return nil
	default:
		write = len(a.pos) >= 2
	}

	if !write || len(keys) == 0 {
		return nil
	}

	if f, ok := a.value("-f", "--file"); ok {
		if what := c.protected(absPath(cmd.dir, f)); what != "" {
			return deny(famSelf, "git config -f writes %s (%s)", f, what)
		}
	}

	if a.has("--rename-section", "--remove-section") || a.operand(0) == "rename-section" || a.operand(0) == "remove-section" {
		if slices.ContainsFunc(keys, func(k field) bool { return protectedSection(k.s) }) {
			return deny(famGit, "git config renames or removes a section that guards hooks and commands")
		}

		return nil
	}

	key := keys[0].s
	if protectedGitKey(key) {
		return deny(famGit, "git config writes %s, which guards hooks and commands", key)
	}

	if len(keys) < 2 {
		return nil
	}

	value := keys[1].s

	switch {
	case enablesExt(key, value):
		return deny(famGit, "git config %s %s lets an ext:: URL run any command", key, value)
	case strings.EqualFold(key, "help.autocorrect") && autocorrectRuns(value, false):
		return deny(famGit, "git config help.autocorrect %s makes git run the command closest to a mistyped one; set it to prompt or show", value)
	}

	return c.configArg("git config "+key, key, value, g.dir, st, true)
}

// configArg checks a config value this command gives git: an identity, and
// a command git runs, judged in the command's state and, when saved for
// later, refused if its program can change after this check.
func (c *checker) configArg(what, key, value, dir string, st *state, saved bool) error {
	if identityKey(key) {
		return aiIdentity(what, value)
	}

	if !commandGitKey(key) {
		return nil
	}

	if saved {
		if err := c.savedScript(what, value, dir); err != nil {
			return err
		}
	}

	return c.commandValue(what, value, dir, st)
}

func (c *checker) gitTag(g gitCall, cmd *command, st *state) error {
	a := parseArgs(g.args, gitSpecs["tag"])
	if err := c.attribution("tag message", g.args, a.values("-F", "--file"), g.dir, cmd, st); err != nil {
		return err
	}

	if err := trailerCredit(a.values("--trailer")); err != nil {
		return err
	}

	_, err := gitArgs(g)

	return err
}

// gitReaders are subcommands that print file contents.
var gitReaders = []string{"show", "diff", "log", "blame", "annotate", "cat-file", "grep", "archive", "whatchanged", "difftool"}

func (c *checker) gitReads(g gitCall, cmd *command) error {
	if g.sub.s == "log" || g.sub.s == "whatchanged" {
		patch := slices.ContainsFunc(g.args, func(f field) bool {
			return f.s == "-p" || f.s == "-u" || f.s == "--patch" || strings.HasPrefix(f.s, "-U") || f.s == "--full-diff"
		})
		if !patch {
			return nil
		}
	}

	for _, a := range g.args {
		if strings.HasPrefix(a.s, "-") || isUnresolved(a.s) {
			continue
		}

		s := a.s
		if _, after, ok := strings.Cut(s, ":"); ok {
			s = after
		}

		if hit, ok := c.secretArg(g.dir, s); ok {
			return deny(famSecrets, "git %s reads the secret file %s"+readTemplateInstead, g.sub.s, hit)
		}
	}

	if g.sub.s == "grep" && slices.ContainsFunc(g.args, func(f field) bool { return f.s == "--untracked" || f.s == "--no-index" }) {
		scan := &treeScan{verb: "git grep --untracked"}
		if hit, ok := c.reach(g.dir, scan); ok {
			return deny(famSecrets, "%s reaches the secret file %s; narrow the search or ask the user", scan.verb, displayPath(cmd.dir, hit))
		}
	}

	return nil
}

// gitOut predicts the output of git commands that print the branch or the
// repository's top directory.
func (c *checker) gitOut(cmd *command, st *state) stream {
	g, err := c.gitCall(cmd, st)
	if err != nil {
		return stream{}
	}

	args := strs(g.args)

	switch {
	case g.sub.s == "branch" && slices.Contains(args, "--show-current"),
		g.sub.s == "rev-parse" && slices.Contains(args, "--abbrev-ref") && slices.Contains(args, "HEAD"),
		g.sub.s == "symbolic-ref" && slices.Contains(args, "--short") && slices.Contains(args, "HEAD"):
		b, known, _ := c.branchOf(g.dir, g.gitDir, st)

		return stream{text: b + "\n", known: known}
	case g.sub.s == "rev-parse" && slices.Contains(args, "--show-toplevel"):
		if r, ok := findRepo(g.dir); ok && g.dir != "" {
			return stream{text: r.top + "\n", known: true}
		}
	case g.sub.s == "rev-parse":
		if p, ok := gitDirOut(g.dir, g.gitDir, args); ok {
			return stream{text: p + "\n", known: true}
		}
	}

	return stream{}
}
