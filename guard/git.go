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

// commandEnv are variables whose value git, ssh, or another program runs as
// a shell command.
var commandEnv = []string{
	"GIT_PAGER", "PAGER", "GIT_SSH_COMMAND", "GIT_SSH", "GIT_EXTERNAL_DIFF", "GIT_EDITOR", "GIT_SEQUENCE_EDITOR",
	"EDITOR", "VISUAL", "GIT_ASKPASS", "SSH_ASKPASS", "GIT_PROXY_COMMAND",
}

// envVar checks a variable a command sets: git config injection is blocked,
// and a value some program runs as a command is checked as one.
func (c *checker) envVar(name, value, dir string) error {
	if err := gitConfigEnv(name); err != nil {
		return err
	}

	if !slices.Contains(commandEnv, name) || value == "" {
		return nil
	}

	return c.commandValue(name, value, dir)
}

// commandValue checks a setting whose value a program runs as a shell
// command, such as core.pager or GIT_SSH_COMMAND.
func (c *checker) commandValue(what, value, dir string) error {
	if strings.TrimSpace(value) == unresolved {
		return deny(famParse, "cannot read the command %s runs", what)
	}

	st := c.start()
	st.cwd = dir

	return c.script(value, st)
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
	case section == "remote" && (name == "push" || name == "mirror" || name == "receivepack"):
		return true
	}

	return false
}

// commandGitKey reports whether git runs a config key's value as a shell
// command, such as core.pager or core.fsmonitor.
func commandGitKey(key string) bool {
	k := strings.ToLower(key)
	section, rest, _ := strings.Cut(k, ".")
	name := lastName(rest)

	switch k {
	case "core.fsmonitor", "core.pager", "core.sshcommand", "core.editor", "core.askpass", "core.gitproxy",
		"sequence.editor", "diff.external", "gpg.program", "uploadpack.packobjectshook":
		return true
	}

	switch section {
	case "pager":
		return true
	case "diff":
		return name == "command" || name == "textconv"
	case "difftool", "mergetool":
		return name == "cmd"
	case "merge":
		return name == "driver"
	case "filter":
		return name == "clean" || name == "smudge" || name == "process"
	case "gpg":
		return name == "program"
	}

	return false
}

// protectedSection reports whether renaming or removing a config section
// can change the keys protectedGitKey and commandGitKey guard.
func protectedSection(s string) bool {
	section, _, _ := strings.Cut(strings.ToLower(s), ".")

	return slices.Contains([]string{
		"core", "alias", "include", "includeif", "remote", "push", "credential", "pager", "diff", "difftool",
		"mergetool", "merge", "filter", "gpg", "sequence", "uploadpack",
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
	case "-c", "--config-env":
		key, v, _ := strings.Cut(value, "=")
		if isUnresolved(key) {
			return deny(famGit, "cannot read the git config git %s sets: %s", name, value)
		}

		if protectedGitKey(key) {
			return deny(famGit, "git %s %s overrides config that guards hooks and commands", name, key)
		}

		if name == "--config-env" && commandGitKey(key) {
			return deny(famGit, "git --config-env %s sets a command from a variable the guard cannot read", key)
		}

		g.config = append(g.config, [2]string{key, v})
	}

	return nil
}

// git applies the git rules.
func (c *checker) git(cmd *command, st *state) error {
	g, err := c.gitCall(cmd, st)
	if err != nil {
		return err
	}

	for _, kv := range g.config {
		if commandGitKey(kv[0]) {
			if err := c.commandValue("git -c "+kv[0], kv[1], g.dir); err != nil {
				return err
			}
		}
	}

	for _, v := range []string{"HOME", "XDG_CONFIG_HOME"} {
		_, prefixed := cmd.env[v]
		if _, assigned := st.vars[v]; prefixed || assigned {
			return deny(famGit, "git with %s set reads another global git config, which can disable hooks", v)
		}
	}

	if err := hookSkips(g.sub.s, cmd, st); err != nil {
		return err
	}

	if g.sub.s == "clone" || g.sub.s == "init" {
		trackRepo(g, st)
	}

	if g.sub.s == "" {
		return nil
	}

	if isUnresolved(g.sub.s) {
		return deny(famGit, "cannot read the git subcommand %s", wordText(g.sub))
	}

	if f := gitRule(g.sub.s); f != nil {
		return f(c, g, cmd, st)
	}

	if slices.Contains(gitReaders, g.sub.s) {
		return c.gitReads(g, cmd)
	}

	return nil
}

// hookSkips blocks the variables that hook managers read to skip their
// hooks: HUSKY=0, LEFTHOOK=0, and pre-commit's SKIP.
func hookSkips(sub string, cmd *command, st *state) error {
	if !slices.Contains([]string{"commit", "push", "merge", "rebase", "am", "cherry-pick", "revert", "pull"}, sub) {
		return nil
	}

	value := func(name string) string {
		if v, ok := cmd.env[name]; ok {
			return v
		}

		return st.vars[name]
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
	case "send-pack", "http-push":
		return func(_ *checker, g gitCall, _ *command, _ *state) error {
			return deny(famGit, "git %s pushes without the checks git push gets; use git push", g.sub.s)
		}
	case "submodule", "bisect", "filter-branch":
		return (*checker).gitRunsCommands
	case "rm":
		return (*checker).gitRm
	case "add":
		return (*checker).gitAdd
	}

	if strings.HasPrefix(sub, "credential") {
		return func(*checker, gitCall, *command, *state) error {
			return deny(famSecrets, "git credential prints stored credentials; ask the user")
		}
	}

	return nil
}

// gitRunsCommands checks the commands git submodule foreach, git bisect run,
// and the git filter-branch filters run.
func (c *checker) gitRunsCommands(g gitCall, cmd *command, st *state) error {
	args := strs(g.args)

	switch g.sub.s {
	case "submodule":
		if i := slices.Index(args, "foreach"); i >= 0 {
			rest := slices.DeleteFunc(slices.Clone(args[i+1:]), func(s string) bool { return s == "--recursive" || s == "-q" || s == "--quiet" })

			return c.commandValue("git submodule foreach", strings.Join(rest, " "), g.dir)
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
				if err := c.commandValue("git filter-branch "+f.name, f.value, g.dir); err != nil {
					return err
				}
			}
		}

		return c.onProtected(g, st, "git filter-branch")
	}

	return nil
}

// gitUpdateRef blocks moving or deleting a protected branch directly.
func (c *checker) gitUpdateRef(g gitCall, _ *command, _ *state) error {
	for _, a := range g.args {
		if isUnresolved(a.s) {
			return deny(famGit, "cannot read the argument %s of git update-ref", wordText(a))
		}

		if !strings.HasPrefix(a.s, "-") && isProtectedBranch(shortRef(a.s)) {
			return deny(famGit, "git update-ref changes the protected branch %s", shortRef(a.s))
		}
	}

	return nil
}

// gitRm blocks git rm -r of the whole working tree.
func (c *checker) gitRm(g gitCall, _ *command, _ *state) error {
	a := parseArgs(g.args, optSpec{long: []string{"--pathspec-from-file"}})
	if a.has("--cached") || !a.has("-r") {
		return nil
	}

	for _, s := range a.pos {
		if isUnresolved(s.s) {
			return deny(famGit, "cannot read the path %s that git rm -r deletes", wordText(s))
		}

		if c.wholeTreeSpec(s.s, g.dir, g.gitDir) {
			return deny(famGit, "git rm -r %s deletes every tracked file", s.s)
		}
	}

	return nil
}

// gitAdd blocks staging a secret file, which puts it into a commit and into
// git diff output.
func (c *checker) gitAdd(g gitCall, _ *command, _ *state) error {
	for _, a := range parseArgs(g.args, optSpec{long: []string{"--chmod", "--pathspec-from-file"}}).pos {
		// A pathspec's * also matches a leading dot.
		if hasGlob(a.s) && targetsSecretsAll(a.s) {
			return deny(famSecrets, "git add stages the secret files %s matches; keep them out of git or ask the user", a.s)
		}

		if hit, ok := c.secretArg(g.dir, a.s); ok {
			return deny(famSecrets, "git add stages the secret file %s; keep it out of git or ask the user", hit)
		}
	}

	return nil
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
	"tag":         {short: "mFu", long: []string{"--message", "--file", "--local-user", "--cleanup", "--sort", "--format", "--contains", "--points-at"}},
	"config":      {short: "f", long: []string{"--file", "--blob", "--type", "--default", "--comment", "--value"}},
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

// trackRepo remembers the repository git clone or git init makes: its
// branch, unknown unless given, and whether it has a commit yet.
func trackRepo(g gitCall, st *state) {
	a := parseArgs(g.args, optSpec{short: "boucj", long: []string{
		"--branch", "--origin", "--upload-pack", "--template", "--reference", "--config", "--separate-git-dir", "--depth",
		"--jobs", "--filter", "--initial-branch", "--object-format", "--shallow-since", "--shallow-exclude",
	}})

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

	st.newRepo(absPath(g.dir, dir), branch, g.sub.s == "clone")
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
	if err := c.attribution("commit message", g.args, a.values("-F", "--file"), g.dir, cmd, st); err != nil {
		return err
	}

	if _, err := gitArgs(g); err != nil {
		return err
	}

	for _, t := range a.values("--trailer") {
		if aiCredit(strings.Replace(t.value, "=", ":", 1)) != "" {
			return deny(famAttrib, "the commit trailer %q credits an AI tool", t.value)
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
		if err := c.commandValue("git rebase --exec", x.value, g.dir); err != nil {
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
// a glob of it.
func (c *checker) wholeTreeSpec(spec, dir, gitDir string) bool {
	s := strings.TrimSuffix(spec, "/")

	switch {
	case s == "." || s == "" || s == ":/" || s == ":" || strings.HasPrefix(s, ":("):
		return true
	case hasGlob(s):
		return true
	}

	p := absPath(dir, s)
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
	for _, s := range specs {
		if c.wholeTreeSpec(s.s, g.dir, g.gitDir) {
			return deny(famGit, "git %s %s discards changes across the working tree", g.sub.s, s.s)
		}

		if what := c.protected(absPath(g.dir, s.s)); what != "" {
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

func (c *checker) gitStash(g gitCall, _ *command, _ *state) error {
	a, err := gitArgs(g)
	if err != nil {
		return err
	}

	if sub := a.operand(0); sub == "drop" || sub == "clear" {
		return deny(famGit, "git stash %s deletes stashed work", sub)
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

func (c *checker) gitConfig(g gitCall, cmd *command, _ *state) error {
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

	if protectedGitKey(keys[0].s) {
		return deny(famGit, "git config writes %s, which guards hooks and commands", keys[0].s)
	}

	if commandGitKey(keys[0].s) && len(keys) > 1 {
		return c.commandValue("git config "+keys[0].s, keys[1].s, g.dir)
	}

	return nil
}

func (c *checker) gitTag(g gitCall, cmd *command, st *state) error {
	a := parseArgs(g.args, gitSpecs["tag"])
	if err := c.attribution("tag message", g.args, a.values("-F", "--file"), g.dir, cmd, st); err != nil {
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
	}

	return stream{}
}
