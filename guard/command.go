package guard

import (
	"bytes"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"unicode"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

// command is one simple command after expansion: the program, its
// arguments, and where it runs.
type command struct {
	// args holds the program and its arguments.
	args []field
	// env holds the variables assigned for this command only.
	env map[string]string
	// dir is the directory the program runs in, or "" when unknown.
	dir   string
	stdin *stream
	// external means a wrapper such as sudo, env, or command runs the
	// program as a separate process, which sees no shell functions.
	external bool
}

func (cmd *command) with(args []field) *command {
	cp := *cmd
	cp.args = args

	return &cp
}

var (
	readRedirs  = []syntax.RedirOperator{syntax.RdrIn, syntax.RdrInOut, syntax.DplIn}
	writeRedirs = []syntax.RedirOperator{
		syntax.RdrOut, syntax.AppOut, syntax.RdrInOut, syntax.RdrClob, syntax.AppClob,
		syntax.RdrAll, syntax.RdrAllClob, syntax.AppAll, syntax.AppAllClob, syntax.DplOut,
	}
	appendRedirs = []syntax.RedirOperator{syntax.AppOut, syntax.AppClob, syntax.AppAll, syntax.AppAllClob}
)

// call checks one simple command with its redirections and returns what it
// writes to standard output.
func (c *checker) call(x *syntax.CallExpr, redirs []*syntax.Redirect, st *state) (*stream, error) {
	if err := c.nested(x, st); err != nil {
		return nil, err
	}

	for _, r := range redirs {
		if err := c.nested(r, st); err != nil {
			return nil, err
		}
	}

	if err := c.redirects(redirs, st); err != nil {
		return nil, err
	}

	if len(x.Args) == 0 {
		if err := c.assign(x.Assigns, st); err != nil {
			return nil, err
		}

		if st.secretEnv && st.xtrace && slices.ContainsFunc(x.Assigns, func(a *syntax.Assign) bool {
			return a.Name != nil && isUnresolved(st.vars[a.Name.Value])
		}) {
			return nil, deny(famSecrets, "set -x prints values loaded from a secret file"+printSecretInstead)
		}

		c.recordWrites(redirs, st, &stream{known: true})

		return &stream{known: true}, nil
	}

	env, err := c.prefixEnv(x.Assigns, st)
	if err != nil {
		return nil, err
	}

	cmd := &command{args: c.fields(x.Args, st), env: env, dir: st.cwd, stdin: c.stdinOf(redirs, st)}
	if autoCd(cmd, st) {
		cmd.args = append([]field{{s: "cd"}}, cmd.args...)
	}

	c.direct = cmd
	if c.failed != nil {
		return nil, c.failed
	}

	out, err := c.run(cmd, st)
	if err != nil {
		return nil, err
	}

	if err := c.hookRedirects(redirs, st, out); err != nil {
		return nil, err
	}

	c.recordWrites(redirs, st, out)

	return out, nil
}

func (c *checker) prefixEnv(list []*syntax.Assign, st *state) (map[string]string, error) {
	env := map[string]string{}

	for _, a := range list {
		if a.Name == nil {
			continue
		}

		value := c.literal(a.Value, st)
		if err := c.setVar(a.Name.Value, value, st.cwd, st); err != nil {
			return nil, err
		}

		env[a.Name.Value] = value
	}

	return env, nil
}

// redirects blocks reads of secret files and writes to protected files.
func (c *checker) redirects(rs []*syntax.Redirect, st *state) error {
	for _, r := range rs {
		target, ok := c.redirTarget(r, st)
		if !ok {
			continue
		}

		p := absPath(st.cwd, target)

		if slices.Contains(readRedirs, r.Op) && c.isSecret(p) {
			return deny(famSecrets, "reads the secret file %s"+readTemplateInstead, target)
		}

		if slices.Contains(writeRedirs, r.Op) {
			c.noteWrite(p)

			if what := c.protected(p); what != "" {
				return deny(famSelf, "writes %s (%s)", target, what)
			}
		}
	}

	return nil
}

// redirTarget returns the file a redirection opens, if it names one the
// guard can read.
func (c *checker) redirTarget(r *syntax.Redirect, st *state) (string, bool) {
	if r.Hdoc != nil || r.Op == syntax.WordHdoc || r.Word == nil {
		return "", false
	}

	target := c.literal(r.Word, st)
	if target == "" || isUnresolved(target) || strings.HasPrefix(target, "/dev/") {
		return "", false
	}

	if (r.Op == syntax.DplIn || r.Op == syntax.DplOut) && (target == "-" || strings.Trim(target, "0123456789") == "") {
		return "", false
	}

	return target, true
}

// stdinOf returns what a command with these redirections reads, falling
// back to what the shell feeds it.
func (c *checker) stdinOf(rs []*syntax.Redirect, st *state) *stream {
	in := st.stdin

	for _, r := range rs {
		if r.N != nil && r.N.Value != "0" {
			continue
		}

		switch {
		case r.Hdoc != nil:
			in = knownStream(c.document(r.Hdoc, st))
		case r.Word != nil && fetches(r.Word):
			in = &stream{remote: true}
		case r.Op == syntax.WordHdoc:
			in = knownStream(c.literal(r.Word, st) + "\n")
		case r.Op == syntax.RdrIn:
			if target, ok := c.redirTarget(r, st); ok {
				s := c.readStream(absPath(st.cwd, target), st)
				in = &s
			} else {
				in = &stream{}
			}
		}
	}

	return in
}

func knownStream(text string) *stream {
	return &stream{text: text, known: !isUnresolved(text)}
}

// recordWrites remembers what a command wrote to files, so a later command
// that runs or reads them can be checked.
func (c *checker) recordWrites(rs []*syntax.Redirect, st *state, out *stream) {
	for _, r := range rs {
		if !slices.Contains(writeRedirs, r.Op) || r.Op == syntax.DplOut {
			continue
		}

		target, ok := c.redirTarget(r, st)
		if !ok {
			continue
		}

		p := absPath(st.cwd, target)
		if p == "" {
			continue
		}

		written := stream{}
		if out != nil && (r.N == nil || r.N.Value == "1") {
			written = *out
		}

		if prev, ok := st.files[p]; ok && slices.Contains(appendRedirs, r.Op) {
			written = stream{text: prev.text + written.text, known: prev.known && written.known, remote: prev.remote || written.remote}
		}

		c.record(p, written, st)
	}
}

// record notes that st wrote s to the file p.
func (c *checker) record(p string, s stream, st *state) {
	st.files[p] = s
	if st.detached && !slices.Contains(c.writes[p], s) {
		c.writes[p] = append(c.writes[p], s)
	}
}

// versions returns what this command may have written to p: what st wrote
// last, and what any subshell, pipeline stage, background job, or child
// shell wrote.
func (c *checker) versions(p string, st *state) []stream {
	var out []stream
	if s, ok := st.files[p]; ok {
		out = append(out, s)
	}

	for _, s := range c.writes[p] {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}

	return out
}

// readStream returns the contents of a file: what this command wrote to it
// earlier, or what is on disk. A file written more than one way is unknown.
func (c *checker) readStream(p string, st *state) stream {
	if p == "" {
		return stream{}
	}

	switch vs := c.versions(p, st); len(vs) {
	case 0:
	case 1:
		return vs[0]
	default:
		return stream{remote: slices.ContainsFunc(vs, func(s stream) bool { return s.remote })}
	}

	text, ok := readSmall(p)
	if !ok {
		return stream{}
	}

	return stream{text: text, known: true}
}

const maxRead = 1 << 20

// readSmall reads a regular file of at most maxRead bytes.
func readSmall(p string) (string, bool) {
	return readRegular(p, maxRead)
}

// readRegular reads a regular file of at most limit bytes. Other files,
// such as a FIFO or /dev/urandom, may block or never end. O_NONBLOCK keeps
// open from waiting for a FIFO's writer (open(2)), and the type is checked
// on the file opened, so it cannot change in between.
func readRegular(p string, limit int64) (string, bool) {
	f, err := os.OpenFile(filepath.Clean(p), os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", false
	}

	defer func() {
		if cerr := f.Close(); cerr != nil {
			return
		}
	}()

	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return "", false
	}

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, io.LimitReader(f, limit+1)); err != nil || int64(buf.Len()) > limit {
		return "", false
	}

	return buf.String(), true
}

const maxWrappers = 16

// run sees through wrapper programs such as env, sudo, and xargs, then
// checks the program they run.
func (c *checker) run(cmd *command, st *state) (*stream, error) {
	// The text an alias stands for is checked besides the program of the
	// same name, since the guard cannot be sure which one runs; what they do
	// to the shell is joined.
	var alts []*state

	defer func() {
		for _, a := range alts {
			*st = *join(st, a)
		}
	}()

	for range maxWrappers {
		if len(cmd.args) == 0 {
			return &stream{remote: cmd.stdin != nil && cmd.stdin.remote}, nil
		}

		name, err := c.program(cmd)
		if err != nil {
			return nil, err
		}

		if err = printsSecrets(name, cmd, st); err != nil {
			return nil, err
		}

		if st.secretEnv && listsEnv(name, cmd) {
			// What it prints holds values loaded from a secret file.
			return &stream{text: unresolved}, nil
		}

		more, err := c.expandAlias(name, cmd, st)
		if err != nil {
			return nil, err
		}

		alts = append(alts, more...)

		inner, wrapped, err := c.unwrap(name, cmd)
		if err != nil {
			return nil, err
		}

		if !wrapped {
			return c.exec(name, cmd, st)
		}

		cmd = inner
	}

	return nil, deny(famParse, "too many nested wrapper commands")
}

// printsSecrets blocks a program that prints values loaded from a secret
// file, or one whose words hold them under set -x.
func printsSecrets(name string, cmd *command, st *state) error {
	if st.secretEnv && !st.piped && printsEnv(name, cmd) {
		return deny(famSecrets, "%s prints values loaded from a secret file"+printSecretInstead, name)
	}

	if st.secretEnv && st.xtrace && tracesUnknown(cmd) {
		return deny(famSecrets, "set -x prints the words of %s, which hold values loaded from a secret file"+printSecretInstead, name)
	}

	return nil
}

// expandAlias checks each text an alias that names cmd's program stands
// for, with cmd's arguments after it, and returns the shell states they
// leave. A command another process runs leaves none, though it is still
// checked: an alias ending in a space, as alias sudo='sudo ' does, expands
// the next word too (bash(1), ALIASES).
func (c *checker) expandAlias(name string, cmd *command, st *state) ([]*state, error) {
	if strings.Contains(cmd.args[0].s, "/") || c.expanding[name] {
		return nil, nil
	}

	texts := st.aliases[name]
	if text, ok := c.startup.alias(name); ok && !slices.Contains(texts, text) {
		texts = append(slices.Clone(texts), text)
	}

	if len(texts) == 0 {
		return nil, nil
	}

	var prefix, rest strings.Builder

	for _, k := range slices.Sorted(maps.Keys(cmd.env)) {
		prefix.WriteString(k + "=" + quoteWord(cmd.env[k]) + " ")
	}

	for _, a := range cmd.args[1:] {
		rest.WriteString(" " + quoteWord(a.s))
	}

	c.expanding[name] = true
	defer delete(c.expanding, name)

	var out []*state

	for _, text := range texts {
		sub := st.clone()
		sub.cwd, sub.stdin = cmd.dir, cmd.stdin

		if err := c.script(prefix.String()+text+rest.String(), sub); err != nil {
			return nil, err
		}

		out = append(out, sub)
	}

	if cmd.external {
		return nil, nil
	}

	return out, nil
}

// quoteWord quotes s as one shell word. Unreadable text stays unreadable.
func quoteWord(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// tracesUnknown reports whether set -x would print a word of cmd that the
// guard cannot read.
func tracesUnknown(cmd *command) bool {
	if slices.ContainsFunc(cmd.args, func(a field) bool { return isUnresolved(a.s) }) {
		return true
	}

	for _, v := range cmd.env {
		if isUnresolved(v) {
			return true
		}
	}

	return false
}

// stdinPrinters are programs that print what they read on standard input.
var stdinPrinters = []string{
	"cat", "tac", "rev", "nl", "head", "tail", "tee", "less", "more", "bat", "batcat", "od", "xxd", "hexdump",
	"base64", "base32", "strings", "fold", "fmt", "column", "sort", "uniq", "cut", "tr", "sed", "awk", "grep", "jq",
	"yq",
}

// listsEnv reports whether cmd lists the environment or the shell's
// variables, and does nothing else.
func listsEnv(name string, cmd *command) bool {
	args := cmd.args[1:]

	switch name {
	case "printenv":
		return true
	case "env":
		_, _, rest := leading(args, wrapSpecs["env"], true)

		return len(rest) == 0
	case "set":
		return len(args) == 0
	case "export", "declare", "typeset", "readonly":
		return len(args) == 0 || slices.ContainsFunc(args, func(a field) bool {
			return strings.HasPrefix(a.s, "-") && strings.Contains(a.s, "p")
		})
	}

	return false
}

// printsEnv reports whether cmd prints the environment, a variable the
// guard cannot read, or standard input that holds one.
func printsEnv(name string, cmd *command) bool {
	args := cmd.args[1:]

	switch name {
	case "printenv", "env", "set", "export", "declare", "typeset", "readonly":
		return listsEnv(name, cmd)
	case "echo", "printf", "print":
		return slices.ContainsFunc(args, func(a field) bool { return strings.Contains(a.s, unresolved) })
	}

	return slices.Contains(stdinPrinters, name) && cmd.stdin != nil && isUnresolved(cmd.stdin.text)
}

// program returns the base name of the program cmd runs. zsh runs =name
// as the program name finds on the PATH.
func (c *checker) program(cmd *command) (string, error) {
	f := cmd.args[0]
	if strings.Contains(f.s, "://") {
		return "", deny(famRemote, "runs a program from the network: %s", f.s)
	}

	if !isUnresolved(f.s) {
		return baseName(strings.TrimPrefix(f.s, "=")), nil
	}

	if f.w != nil && fetches(f.w) {
		return "", deny(famRemote, "runs a command that comes from the network: %s", wordText(f))
	}

	if base := baseName(f.s); base != "" && !isUnresolved(base) {
		return base, nil
	}

	return "", deny(famParse, "cannot read the program name %s", wordText(f))
}

func baseName(p string) string {
	if _, base, ok := strings.CutLast(p, "/"); ok {
		return base
	}

	return p
}

// wordText is the source text of the word f came from.
func wordText(f field) string {
	if f.w == nil {
		return f.s
	}

	var buf bytes.Buffer
	if err := syntax.NewPrinter().Print(&buf, f.w); err != nil {
		return f.s
	}

	return buf.String()
}

// exec checks a program that is not a wrapper.
func (c *checker) exec(name string, cmd *command, st *state) (*stream, error) {
	// A program run by another program, or by command or builtin, is never
	// a shell function.
	if !strings.Contains(cmd.args[0].s, "/") && !cmd.external {
		fn, ok := st.funcs[name]
		ok = ok && fn.body != nil

		// A function declared in this shell and called by name is what
		// runs. Any other may not be, so the program of the same name is
		// checked too, and what they do to the shell is joined.
		switch {
		case ok && fn.certain:
			return &stream{}, c.callFunction(name, fn.body, cmd.args[1:], true, st)
		case ok:
			alt := st.clone()
			if err := c.callFunction(name, fn.body, cmd.args[1:], true, alt); err != nil {
				return nil, err
			}

			defer func() { *st = *join(st, alt) }()
		}
	}

	if err := c.writtenProgram(name, cmd, st); err != nil {
		return nil, err
	}

	checks := []func(string, *command, *state) error{c.rule, c.fileReads, c.recursiveReads, c.fileChecks}
	for _, check := range checks {
		if err := check(name, cmd, st); err != nil {
			return nil, err
		}
	}

	c.track(name, cmd, st)

	out := c.predict(cmd, st)

	return &out, nil
}

// fileReads checks the files a program reads. The code of sh -c is text,
// not a file.
func (c *checker) fileReads(name string, cmd *command, st *state) error {
	if isShell(name) {
		if i := shellCodeIndex(cmd.args[1:]); i >= 0 {
			cmd = cmd.with(slices.Delete(slices.Clone(cmd.args), i+1, i+2))
		}
	}

	return c.secretReads(name, cmd, st)
}

// maxScripts bounds how deep scripts written earlier run one another.
const maxScripts = 8

// writtenProgram checks a program this command wrote earlier, run by its
// path or found on the PATH, as the interpreter its #! line names runs it,
// or as sh runs a file without one. A download is blocked.
func (c *checker) writtenProgram(name string, cmd *command, st *state) error {
	var paths []string

	if strings.Contains(cmd.args[0].s, "/") {
		paths = append(paths, absPath(cmd.dir, cmd.args[0].s))
	} else {
		for p := range st.files {
			paths = append(paths, p)
		}

		for p := range c.writes {
			paths = append(paths, p)
		}

		paths = slices.DeleteFunc(paths, func(p string) bool { return filepath.Base(p) != name })
		slices.Sort(paths)
		paths = slices.Compact(paths)
	}

	for _, p := range paths {
		for _, s := range c.versions(p, st) {
			if err := c.runWritten(p, s, cmd, st); err != nil {
				return err
			}
		}
	}

	return nil
}

// runWritten checks running the file p, which this command wrote s to, as
// the program of cmd: the kernel runs the interpreter its #! line names.
func (c *checker) runWritten(p string, s stream, cmd *command, st *state) error {
	switch {
	case s.remote:
		return deny(famRemote, "runs %s, which was downloaded from the network", cmd.args[0].s)
	case !s.known:
		return deny(famParse, "cannot read the script %s that the command runs", cmd.args[0].s)
	case c.scripts >= maxScripts:
		return deny(famParse, "scripts written by the command run each other deeper than %d levels", maxScripts)
	}

	interp := interpreterOf(s.text)
	if len(interp) == 0 {
		return deny(famParse, "the #! line of %s names no program to run it", cmd.args[0].s)
	}

	c.scripts++
	defer func() { c.scripts-- }()

	args := append(append(interp, field{s: p}), cmd.args[1:]...)
	_, err := c.run(cmd.with(args), st.fork())

	return err
}

// interpreterOf returns the program and option a script's #! line names, or
// sh for a script without one, which the shell runs itself. It returns
// nothing for a #! line of env and no program, which env would run the
// script itself with.
func interpreterOf(text string) []field {
	line, _, _ := strings.Cut(text, "\n")

	interp, ok := strings.CutPrefix(line, "#!")
	if !ok || strings.TrimSpace(interp) == "" {
		return []field{{s: "sh"}}
	}

	var out []field
	for w := range strings.FieldsSeq(interp) {
		out = append(out, field{s: w})
	}

	if _, _, rest := leading(out[1:], wrapSpecs["env"], true); baseName(out[0].s) == "env" && len(rest) == 0 {
		return nil
	}

	return out
}

// rule applies the rules for one program.
func (c *checker) rule(name string, cmd *command, st *state) error {
	if err := c.nameOperands(name, cmd, st); err != nil {
		return err
	}

	if f := programRule(name); f != nil {
		return f(c, cmd, st)
	}

	if isInterpreter(name) {
		return c.interpreter(name, cmd, st)
	}

	return c.operandCommand(name, cmd, st)
}

// nameOperands checks the operands bash reads as variable names or as
// arithmetic, such as read 'a[$(cmd)]' and let 'a[$(cmd)]', whose array
// subscripts run commands, and refuses a builtin that assigns the shell's
// function, alias, or hook tables, as set -A functions g 'cmd' does.
func (c *checker) nameOperands(name string, cmd *command, st *state) error {
	texts := namedVars(name, cmd.args[1:])

	for _, t := range texts {
		if err := c.subscripts(t, st); err != nil {
			return err
		}
	}

	if name == "unset" {
		return nil
	}

	for _, t := range texts {
		if err := tableVar(t); err != nil {
			return err
		}
	}

	return nil
}

// namedVars returns the operands of a builtin that name the variables it
// assigns (zshbuiltins(1): read, set -A, print -v, printf -v, getopts,
// vared, zparseopts in zsh/zutil).
func namedVars(name string, args []field) []string {
	var texts []string

	switch name {
	case "let":
		return strs(args)
	case "read", "unset", "mapfile", "readarray", "getopts", "vared", "zparseopts":
		for _, a := range args {
			if !strings.HasPrefix(a.s, "-") {
				_, v, _ := strings.Cut(a.s, "=")
				texts = append(texts, a.s, v)
			}
		}
	case "printf", "print":
		for _, f := range parseArgs(args, optSpec{short: "vufCxX"}).values("-v") {
			texts = append(texts, f.value)
		}
	case "set":
		for i, a := range args[:max(len(args)-1, 0)] {
			if len(a.s) > 1 && (a.s[0] == '-' || a.s[0] == '+') && strings.Contains(a.s, "A") {
				texts = append(texts, args[i+1].s)
			}
		}
	}

	return texts
}

// cdOperands refuses cd old new, which zsh reads as cd to the working
// directory with old replaced by new, and bash refuses (zshbuiltins(1),
// cd).
func (*checker) cdOperands(cmd *command, _ *state) error {
	if len(parseArgs(cmd.args[1:], optSpec{}).pos) > 1 {
		return deny(famParse, "%s with two operands changes to a directory the guard does not follow; give one directory", cmd.args[0].s)
	}

	return nil
}

// zshModules are the zsh modules that neither read nor write files nor run
// commands (zshmodules(1)); zsh/mapfile, zsh/files, zsh/system, zsh/zpty,
// zsh/net/tcp and the like do.
var zshModules = []string{
	"zsh/complete", "zsh/complist", "zsh/computil", "zsh/compctl", "zsh/datetime", "zsh/deltochar",
	"zsh/langinfo", "zsh/mathfunc", "zsh/nearcolor", "zsh/parameter", "zsh/param/private", "zsh/pcre",
	"zsh/regex", "zsh/rlimits", "zsh/stat", "zsh/termcap", "zsh/terminfo", "zsh/watch", "zsh/zle",
	"zsh/zleparameter", "zsh/zprof", "zsh/zutil",
}

// zmodload refuses loading a zsh module outside zshModules. Unloading,
// testing and listing load nothing. With -a, -F or -A only the first
// operand names a module, and an alias names it after =.
func (*checker) zmodload(cmd *command, _ *state) error {
	a := parseArgs(cmd.args[1:], optSpec{short: "P"})
	if a.has("-u", "-e", "-L") {
		return nil
	}

	mods := strs(a.pos)
	if a.has("-a", "-F", "-A") {
		mods = mods[:min(len(mods), 1)]
	}

	for _, m := range mods {
		_, m, _ = strings.CutLast("="+m, "=")
		if !slices.Contains(zshModules, m) {
			return deny(famParse, "zmodload %s loads a zsh module that reads or writes files or runs commands the guard does not check; use the commands themselves", m)
		}
	}

	return nil
}

// zshHooks refuses add-zsh-hook, which makes zsh call a function by itself
// (zshcontrib(1)), and functions -M, which makes a function callable from
// arithmetic (zshbuiltins(1), functions).
func (*checker) zshHooks(cmd *command, _ *state) error {
	if baseName(cmd.args[0].s) == "add-zsh-hook" {
		return deny(famParse, "add-zsh-hook makes zsh call functions by itself; call them by name")
	}

	if slices.ContainsFunc(cmd.args[1:], func(a field) bool { return strings.HasPrefix(a.s, "-") && strings.Contains(a.s, "M") }) {
		return deny(famParse, "functions -M makes arithmetic call a function; call it by name")
	}

	return nil
}

// dataPrograms take words that name programs as data, so their operands
// are not checked as a command.
var dataPrograms = []string{
	"echo", "printf", "print", "man", "info", "help", "tldr", "apropos", "whatis", "which", "whereis", "whence", "type",
	"brew", "apt", "apt-get", "apt-cache", "dnf", "yum", "pacman", "port", "pip", "pip3", "pipx",
}

// operandCommand checks the words of a program the guard has no rule for
// as a command from the first operand that names a program it guards, as
// a runner such as chronic git push runs them.
func (c *checker) operandCommand(name string, cmd *command, st *state) error {
	if slices.Contains(dataPrograms, name) || isWrapper(name) || isRunner(name) {
		return nil
	}

	for i, a := range cmd.args[1:] {
		// Words without a letter, such as . and !, are paths and operators.
		if strings.HasPrefix(a.s, "-") || !strings.ContainsFunc(a.s, unicode.IsLetter) || !guarded(baseName(a.s)) {
			continue
		}

		inner := cmd.with(cmd.args[i+1:])
		inner.external = true

		_, err := c.run(inner, st.clone())

		return err
	}

	return nil
}

// guarded reports whether the guard has a rule for a program, or sees
// through it to the program it runs.
func guarded(name string) bool {
	return programRule(name) != nil || isInterpreter(name) || isWrapper(name) || isRunner(name)
}

type ruleFunc func(*checker, *command, *state) error

func programRule(name string) ruleFunc {
	switch name {
	case "git":
		return (*checker).git
	case "gh":
		return (*checker).gh
	case "rm":
		return (*checker).rm
	case "rimraf":
		return (*checker).rimraf
	case "rsync":
		return (*checker).rsyncDelete
	case "find":
		return (*checker).find
	case "eval":
		return (*checker).eval
	case "source", ".":
		return (*checker).source
	case "trap", "alias", "watch":
		return (*checker).embedded
	case "export", "declare", "typeset", "readonly", "local":
		return (*checker).exportArgs
	case "op", "security":
		return (*checker).passwords
	case "cd", "pushd":
		return (*checker).cdOperands
	case "zmodload":
		return (*checker).zmodload
	case "add-zsh-hook", "functions":
		return (*checker).zshHooks
	case "at", "batch":
		return (*checker).at
	case "make", "gmake":
		return (*checker).makefile
	}

	if strings.HasPrefix(name, "git-") {
		return (*checker).dashedGit
	}

	if f := opsRule(name); f != nil {
		return f
	}

	return nil
}

// exportArgs checks the variables export and its kin set when a wrapper
// such as env runs them as programs.
func (c *checker) exportArgs(cmd *command, st *state) error {
	for _, a := range cmd.args[1:] {
		if name, value, ok := strings.Cut(a.s, "="); ok {
			if err := c.setVar(name, value, cmd.dir, st); err != nil {
				return err
			}
		}
	}

	return nil
}

// predict returns what cmd writes to standard output, when the guard can
// tell.
func (c *checker) predict(cmd *command, st *state) stream {
	name := baseName(cmd.args[0].s)
	args := cmd.args[1:]

	in := stream{}
	if cmd.stdin != nil {
		in = *cmd.stdin
	}

	if st.secretEnv && slices.Contains(stdinPrinters, name) && isUnresolved(in.text) {
		// What it prints holds values loaded from a secret file.
		return stream{text: unresolved}
	}

	switch name {
	case "echo":
		return echoOut(args)
	case "printf":
		return c.printfOut(args, st)
	case "cat":
		return c.catOut(args, cmd, st)
	case "tee":
		return in
	case "pwd":
		return stream{text: cmd.dir, known: cmd.dir != ""}
	case "mktemp":
		return stream{text: filepath.Join(c.tmp, "guard-mktemp"), known: c.tmp != ""}
	case "which", "command", "type", "whence":
		return c.lookupOut(args)
	case "git":
		return c.gitOut(cmd, st)
	case "git_current_branch":
		// oh-my-zsh's function prints the branch HEAD names
		// (lib/git.zsh:300-309 at c87fd60), as git branch --show-current does.
		if _, ok := st.funcs[name]; !ok {
			b, known, _ := c.branchOf(cmd.dir, "", st)

			return stream{text: b + "\n", known: known && b != ""}
		}
	}

	if isFetcher(name) || (isDecoderName(name) && decodes(name, strs(args))) {
		return stream{remote: true}
	}

	return stream{remote: in.remote}
}

// lookupOut predicts where which or command -v finds the guard, so a write
// to that path is checked. Other lookups stay unknown.
func (c *checker) lookupOut(args []field) stream {
	if len(args) == 0 || baseName(args[len(args)-1].s) != "agent-guard" {
		return stream{}
	}

	p := "agent-guard"
	if len(c.guard) > 0 {
		p = c.guard[0]
	}

	return stream{text: p + "\n", known: true}
}

func echoOut(args []field) stream {
	newline := true

	for len(args) > 0 && (args[0].s == "-n" || args[0].s == "-e" || args[0].s == "-E") {
		if args[0].s == "-n" {
			newline = false
		}

		args = args[1:]
	}

	text := strings.Join(strs(args), " ")
	if newline {
		text += "\n"
	}

	return *knownStream(text)
}

func (c *checker) printfOut(args []field, st *state) stream {
	if len(args) > 0 && args[0].s == "-v" {
		return stream{}
	}

	// -- ends the options and the format follows, as for every builtin that
	// takes options (bash(1): SHELL BUILTIN COMMANDS).
	if len(args) > 0 && args[0].s == "--" {
		args = args[1:]
	}

	if len(args) == 0 {
		return stream{}
	}

	text, _, err := expand.Format(c.config(st), args[0].s, strs(args[1:]))
	if err != nil {
		return stream{}
	}

	return *knownStream(text)
}

func (c *checker) catOut(args []field, cmd *command, st *state) stream {
	var files []string

	for _, a := range args {
		if a.s != "-" && strings.HasPrefix(a.s, "-") {
			continue
		}

		files = append(files, a.s)
	}

	if len(files) == 0 {
		if cmd.stdin == nil {
			return stream{}
		}

		return *cmd.stdin
	}

	out := stream{known: true}

	for _, f := range files {
		s := stream{}
		if !isUnresolved(f) {
			s = c.readStream(absPath(cmd.dir, f), st)
		}

		out = stream{text: out.text + s.text, known: out.known && s.known, remote: out.remote || s.remote}
	}

	return out
}

// autoCd reports whether zsh runs cmd as cd under AUTO_CD: a lone word
// that names a directory, in a shell that reads its script from standard
// input (zshoptions(1), AUTO_CD). A name the guard cannot read may be one.
func autoCd(cmd *command, st *state) bool {
	if !st.zsh || !st.autocd || !st.fromStdin || len(cmd.args) != 1 {
		return false
	}

	w := cmd.args[0].s
	if _, ok := st.funcs[w]; ok {
		return false
	}

	return isUnresolved(w) || strings.HasPrefix(w, "~") || strings.HasSuffix(w, "/") ||
		w == "." || w == ".." || isDir(absPath(st.cwd, w))
}

// track updates the shell state after cmd runs: the directory after cd,
// and the files a download wrote.
func (c *checker) track(name string, cmd *command, st *state) {
	switch name {
	case "cd":
		st.cwd = c.chdir(cmd, st)
	case "pushd":
		c.pushd(cmd, st)
	case "exit":
		st.dead = true
	case "popd":
		st.cwd = ""
		if n := len(st.dirs); n > 0 && len(cmd.args) == 1 {
			st.cwd, st.dirs = st.dirs[n-1], st.dirs[:n-1]
		}
	case "shift":
		st.params, st.paramsKnown = nil, false
	case "set":
		setOptions(cmd.args[1:], st)
	case "setopt", "unsetopt":
		for _, a := range cmd.args[1:] {
			zshOption(a.s, name == "setopt", st)
		}
	case "alias", "hash":
		trackAlias(cmd, st)
	case "unset", "unfunction", "unhash", "disable":
		removeFunctions(name, cmd, st)
	case "functions":
		copyFunction(cmd, st)
	case "read", "mapfile", "readarray", "getopts":
		for _, a := range cmd.args[1:] {
			if !strings.HasPrefix(a.s, "-") {
				st.vars[a.s] = unresolved
			}
		}
	}

	c.trackFiles(name, cmd, st)
}

// metadataTools change a file's name, mode, owner, or times, not what it
// holds.
var metadataTools = []string{
	"chmod", "chown", "chgrp", "chflags", "setfacl", "xattr", "touch", "rm", "rmdir", "unlink", "mkdir",
}

// trackFiles remembers what a program wrote to files: a download, what tee
// writes, and what cp, mv, install, ditto, or dd copy from standard input
// or a file this command wrote. A file this command wrote that another
// program writeTargets knows changes, and a file named in code an
// interpreter runs or by a decoder, holds what the guard cannot read. Like
// any file on disk, a file changed in place or copied from one is not
// tracked.
func (c *checker) trackFiles(name string, cmd *command, st *state) {
	args := cmd.args[1:]

	switch {
	case name == "curl" || name == "wget":
		if out := downloadTarget(name, args); out != "" && out != "-" {
			c.write(out, stream{remote: true}, cmd, st)
		}
	case name == "tee":
		for _, a := range args {
			if !strings.HasPrefix(a.s, "-") && cmd.stdin != nil {
				c.write(a.s, *cmd.stdin, cmd, st)
			}
		}
	case name == "dd":
		c.copyFile(fieldValue(args, "if="), fieldValue(args, "of="), cmd, st)
	case slices.Contains([]string{"cp", "mv", "install", "ditto"}, name):
		c.copyFiles(cmd, st)
	default:
		c.unknownWrites(name, cmd, st)
	}
}

// unknownWrites notes the files a program wrote that the guard cannot
// read: a file this command wrote that a program writeTargets knows
// changes, a file a decoder names, and a file named in interpreter code.
func (c *checker) unknownWrites(name string, cmd *command, st *state) {
	var targets []string

	switch {
	case exactWriter(name, cmd) && !slices.Contains(metadataTools, name):
		targets = slices.DeleteFunc(writeTargets(name, cmd), func(t string) bool {
			return len(c.versions(absPath(cmd.dir, t), st)) == 0
		})
	case isDecoderName(name):
		targets = namedPaths(name, cmd)
	case isInterpreter(name) && !isShell(name):
		for _, a := range cmd.args[1:] {
			targets = append(targets, codePaths(a.s)...)
		}
	}

	for _, t := range targets {
		c.write(t, stream{}, cmd, st)
	}
}

// write notes that cmd wrote s to the file t.
func (c *checker) write(t string, s stream, cmd *command, st *state) {
	if t == "" || isUnresolved(t) {
		return
	}

	if p := absPath(cmd.dir, t); p != "" {
		c.record(p, s, st)
	}
}

// fieldValue returns the rest of the first word of args that starts with
// prefix, or "".
func fieldValue(args []field, prefix string) string {
	for _, a := range args {
		if v, ok := strings.CutPrefix(a.s, prefix); ok {
			return v
		}
	}

	return ""
}

// copyFiles notes what cp, mv, install, and ditto write: each target holds
// what its source does.
func (c *checker) copyFiles(cmd *command, st *state) {
	a := parseArgs(cmd.args[1:], optSpec{short: "tSmogB", long: []string{"--target-directory", "--suffix", "--mode", "--owner", "--group"}})
	sources := a.pos

	if _, toDir := a.value("-t", "--target-directory"); !toDir && len(sources) > 0 {
		sources = sources[:len(sources)-1]
	}

	targets := copyTargets(cmd.dir, cmd.args[1:])
	for i, t := range targets {
		if len(targets) == len(sources) {
			c.copyFile(sources[i].s, t, cmd, st)
		} else {
			c.write(t, stream{}, cmd, st)
		}
	}
}

// copyFile notes that cmd copied the file src, or standard input when src
// is "" or names it, to dst. A copy of a file on disk is on disk too.
func (c *checker) copyFile(src, dst string, cmd *command, st *state) {
	s := stream{}

	switch {
	case dst == "":
		return
	case src == "" || isStdin(src):
		if cmd.stdin != nil {
			s = *cmd.stdin
		}
	case isUnresolved(src):
	case len(c.versions(absPath(cmd.dir, src), st)) > 0:
		s = c.readStream(absPath(cmd.dir, src), st)
	default:
		delete(st.files, absPath(cmd.dir, dst))

		return
	}

	c.write(dst, s, cmd, st)
}

// pushd changes directory and saves the old one for popd. Without an
// operand, or with +N or -N, it rotates the stack, which the guard does not
// follow.
func (c *checker) pushd(cmd *command, st *state) {
	if len(cmd.args) < 2 || strings.HasPrefix(cmd.args[1].s, "+") || strings.HasPrefix(cmd.args[1].s, "-") {
		st.cwd, st.dirs = "", nil

		return
	}

	st.dirs = append(st.dirs, st.cwd)
	st.cwd = c.chdir(cmd, st)
}

// trackAlias remembers aliases, which zsh and an interactive bash expand,
// and hash -p names, so a later command that uses one is checked as the
// command it stands for too.
func trackAlias(cmd *command, st *state) {
	if a := cmd.args[1:]; baseName(cmd.args[0].s) == "hash" {
		if len(a) == 3 && a[0].s == "-p" {
			st.aliases[a[2].s] = []string{quoteWord(a[1].s)}
		}

		return
	}

	for _, a := range cmd.args[1:] {
		name, value, ok := strings.Cut(a.s, "=")
		if ok && !strings.HasPrefix(name, "-") {
			st.aliases[name] = []string{value}
		}
	}
}

// removeFunctions forgets the functions unset -f, a plain unset that may
// find no variable, unfunction, unhash -f, or disable -f removes, so a later
// command of that name runs the program.
func removeFunctions(name string, cmd *command, st *state) {
	opts, _, names := leading(cmd.args[1:], optSpec{}, false)

	switch {
	case name == "unset" && opts.has("-v"):
		return
	case (name == "unhash" || name == "disable") && !opts.has("-f"):
		return
	}

	for _, n := range names {
		if name == "unset" && !opts.has("-f") {
			st.vars[n.s] = unresolved
		}

		if _, ok := st.funcs[n.s]; ok || name != "unset" || opts.has("-f") {
			st.funcs[n.s] = function{}
		}
	}
}

// copyFunction follows zsh's functions -c old new, which declares new
// with the body of old.
func copyFunction(cmd *command, st *state) {
	a := cmd.args[1:]
	if len(a) == 3 && a[0].s == "-c" {
		if fn, ok := st.funcs[a[1].s]; ok {
			st.funcs[a[2].s] = fn
		}
	}
}

// setOptions follows set -x and set -v, and their -o and + forms, and the
// positional parameters the words after the options set.
func setOptions(args []field, st *state) {
	for i := 0; i < len(args); i++ {
		a := args[i].s

		switch {
		case a == "--":
			st.params, st.paramsKnown = strs(args[i+1:]), true

			return
		case len(a) < 2 || a[0] != '-' && a[0] != '+':
			st.params, st.paramsKnown = strs(args[i:]), true

			return
		}

		on := a[0] == '-'

		for _, r := range a[1:] {
			switch r {
			case 'x':
				st.xtrace = on
			case 'v':
				st.verbose = on
			case 'J':
				st.autocd = on
			case 'o':
				if i+1 < len(args) {
					i++
					zshOption(args[i].s, on, st)
				}
			}
		}
	}
}

// zshOption follows one option name given to set -o or setopt. zsh ignores
// case and underscores in option names and reads a leading no as the
// opposite (zshoptions(1)).
func zshOption(opt string, on bool, st *state) {
	o := strings.ToLower(strings.ReplaceAll(opt, "_", ""))
	if rest, ok := strings.CutPrefix(o, "no"); ok {
		o, on = rest, !on
	}

	switch o {
	case "xtrace":
		st.xtrace = on
	case "verbose":
		st.verbose = on
	case "autocd":
		st.autocd = on
	}
}

func (c *checker) chdir(cmd *command, st *state) string {
	var target string

	found := false

	for _, a := range cmd.args[1:] {
		if a.s == "-P" || a.s == "-L" || a.s == "-e" || a.s == "-@" || a.s == "--" {
			continue
		}

		target, found = a.s, true

		break
	}

	switch {
	case !found:
		return c.home
	case target == "-" || isUnresolved(target):
		return ""
	}

	cdpath := st.vars["CDPATH"]
	if v, ok := st.vars["cdpath"]; ok && st.zsh {
		// zsh ties the array cdpath to CDPATH (zshparam(1)).
		cdpath = v
	}

	// A name such as .ssh is looked up in CDPATH too; only a first
	// component of . or .. skips it (bash(1), cd).
	dot := target == "." || target == ".." || strings.HasPrefix(target, "./") || strings.HasPrefix(target, "../")
	if cdpath != "" && !filepath.IsAbs(target) && !dot {
		return cdPathDir(cdpath, target, st.cwd)
	}

	return absPath(st.cwd, target)
}

// cdPathDir is where cd target goes when CDPATH is set: the first entry
// that holds target, else target in the working directory.
func cdPathDir(cdpath, target, cwd string) string {
	if isUnresolved(cdpath) {
		return ""
	}

	for d := range strings.SplitSeq(cdpath, ":") {
		base := cwd
		if d != "" && d != "." {
			base = absPath(cwd, d)
		}

		if p := absPath(base, target); p != "" && isDir(p) {
			return p
		}
	}

	return absPath(cwd, target)
}

// downloadTarget returns the file curl or wget saves a download to, or "".
// curl -O and wget without -O name it after the URL.
func downloadTarget(name string, args []field) string {
	spec := optSpec{short: "odHuAeXrTEwKCxyYzbcDFmQt", long: []string{
		"--output", "--output-dir", "--data", "--header", "--user", "--user-agent", "--referer", "--request",
		"--upload-file", "--cert", "--config", "--proxy", "--cookie", "--cookie-jar", "--form", "--max-time",
		"--write-out", "--retry", "--connect-timeout", "--resolve",
	}}
	out, dirFlag, remoteName := "-o", "--output-dir", "-O"

	if name == "wget" {
		spec = optSpec{short: "OPoaeUtTwQlAR", long: []string{
			"--output-document", "--directory-prefix", "--output-file", "--append-output", "--execute", "--user-agent",
			"--tries", "--timeout", "--wait", "--quota", "--level", "--accept", "--reject", "--header", "--user", "--password",
		}}
		out, dirFlag, remoteName = "-O", "-P", ""
	}

	a := parseArgs(args, spec)

	file, ok := a.value(out, map[string]string{"curl": "--output", "wget": "--output-document"}[name])
	if !ok {
		if name == "curl" && !a.has(remoteName, "--remote-name", "--remote-name-all") || len(a.pos) == 0 {
			return ""
		}

		file = urlBase(a.pos[len(a.pos)-1].s, name == "curl")
	}

	if dir, ok := a.value(dirFlag, "--directory-prefix"); ok && file != "-" && !filepath.IsAbs(file) {
		file = filepath.Join(dir, file)
	}

	return file
}

// urlBase is the file name a download from url gets: the last path
// segment, without the fragment, and without the query for curl.
func urlBase(url string, noQuery bool) string {
	url, _, _ = strings.Cut(url, "#")
	if noQuery {
		url, _, _ = strings.Cut(url, "?")
	}

	if _, rest, ok := strings.Cut(url, "://"); ok {
		url = rest
	}

	_, base := path.Split(url)
	if base == "" || !strings.Contains(url, "/") {
		return "index.html"
	}

	return base
}

// absPath resolves p against dir. It returns "" when p is relative and dir
// is unknown.
func absPath(dir, p string) string {
	if p == "" || isUnresolved(p) {
		return ""
	}

	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}

	if dir == "" {
		return ""
	}

	return filepath.Join(dir, p)
}
