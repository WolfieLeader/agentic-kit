package guard

import (
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var shells = []string{
	"sh", "bash", "rbash", "zsh", "dash", "ksh", "ksh93", "mksh", "ash", "fish", "yash", "posh", "csh", "tcsh",
}

func isShell(name string) bool { return slices.Contains(shells, name) }

// langSpec says how a script interpreter takes its program.
type langSpec struct {
	opts optSpec
	// code lists the options whose value is the program text.
	code []string
	// module lists the options that name the program some other way.
	module []string
}

var langs = map[string]langSpec{
	"python": {opts: optSpec{short: "cmWXQ"}, code: []string{"-c"}, module: []string{"-m"}},
	"node": {
		opts: optSpec{short: "eprC", long: []string{
			"--eval", "--print", "--require", "--import", "--loader", "--input-type", "--conditions", "--env-file",
			"--env-file-if-exists",
		}},
		code: []string{"-e", "-p", "--eval", "--print"},
	},
	"deno":  {opts: optSpec{}, module: []string{}},
	"perl":  {opts: optSpec{short: "eEIMmxlC"}, code: []string{"-e", "-E"}},
	"ruby":  {opts: optSpec{short: "eIrCEFx"}, code: []string{"-e"}},
	"php":   {opts: optSpec{short: "rfdcBRFEz"}, code: []string{"-r", "-B", "-R", "-E"}, module: []string{"-f"}},
	"lua":   {opts: optSpec{short: "el"}, code: []string{"-e"}},
	"pwsh":  {opts: optSpec{single: true, long: []string{"-c", "-Command", "-command", "-File", "-file", "-f"}}, code: []string{"-c", "-Command", "-command"}, module: []string{"-File", "-file", "-f"}},
	"tclsh": {},
	// expect runs Tcl from -c, -f, its script operand, or standard input
	// (expect(1)).
	"expect": {opts: optSpec{short: "cDfb"}, code: []string{"-c"}, module: []string{"-f", "-b"}},
	// osascript runs AppleScript, which runs shell commands with do shell
	// script (osascript(1)).
	"osascript": {opts: optSpec{short: "els"}, code: []string{"-e"}},
}

// langOf returns the interpreter family of name, such as python for
// python3.12.
func langOf(name string) (string, bool) {
	if _, ok := langs[name]; ok {
		return name, true
	}

	switch {
	case name == "nodejs":
		return "node", true
	case name == "powershell":
		return "pwsh", true
	case strings.HasPrefix(name, "python") && strings.Trim(name[len("python"):], "0123456789.") == "":
		return "python", true
	}

	return "", false
}

func isInterpreter(name string) bool {
	if isShell(name) {
		return true
	}

	_, ok := langOf(name)

	return ok
}

// interpreter blocks code from the network run by a shell or a script
// interpreter, and checks the scripts a shell runs whose text is known.
func (c *checker) interpreter(name string, cmd *command, st *state) error {
	if isShell(name) {
		return c.shell(name, cmd, st)
	}

	lang, _ := langOf(name)
	spec := langs[lang]

	opts, _, rest := leading(cmd.args[1:], spec.opts, false)
	if err := c.codeOptions(name, spec, opts, cmd); err != nil {
		return err
	}

	if err := c.commandCode(lang, opts, rest, cmd, st); err != nil {
		return err
	}

	if m, ok := opts.value("-m"); ok && lang == "python" {
		// python -m runs a module as a program, as twine upload does.
		_, err := c.run(cmd.with(append([]field{{s: m}}, rest...)), st)

		return err
	}

	if opts.has(spec.code...) || opts.has(spec.module...) {
		return nil
	}

	if lang == "deno" {
		if len(rest) > 0 && rest[0].s == "publish" && !slices.ContainsFunc(rest, func(f field) bool { return f.s == "--dry-run" }) {
			return deny(famDeploy, "deno publish publishes or deploys; a person releases")
		}

		rest = denoScript(rest)
	}

	return c.interpreterScript(name, rest, cmd, st)
}

// codeOptions checks the code an interpreter runs from options such as
// python -c. With node --env-file naming a secret file, code that reads
// process.env may print the secrets.
func (c *checker) codeOptions(name string, spec langSpec, opts argv, cmd *command) error {
	loaded := slices.ContainsFunc(opts.values("--env-file", "--env-file-if-exists"), func(f flagArg) bool {
		_, ok := c.secretArg(cmd.dir, f.value)

		return ok
	})

	for _, f := range opts.flags {
		if !slices.Contains(spec.code, f.name) {
			continue
		}

		if loaded && strings.Contains(f.value, "process.env") {
			return deny(famSecrets, "%s %s prints values loaded from a secret file"+printSecretInstead, name, f.name)
		}

		if err := c.inlineCode(name, f, cmd); err != nil {
			return err
		}
	}

	return nil
}

// commandCode checks the shell commands in AppleScript and Tcl code, from
// its options, a script this command wrote, or standard input. A script on
// disk is not read.
func (c *checker) commandCode(lang string, opts argv, rest []field, cmd *command, st *state) error {
	check := map[string]func(string, *command, *state) error{"osascript": c.appleScript, "tclsh": c.tcl, "expect": c.tcl}[lang]
	if check == nil {
		return nil
	}

	var texts []string
	if lang == "osascript" && opts.has("-e") {
		texts = append(texts, strings.Join(vals(opts.values("-e")), "\n"))
	} else {
		texts = append(texts, vals(opts.values("-c"))...)
	}

	script, ok := opts.value("-f", "-b")
	if !ok && len(rest) > 0 && !opts.has("-e", "-c") {
		script, ok = rest[0].s, rest[0].s != "-"
	}

	var streams []stream
	if ok {
		streams = c.versions(absPath(cmd.dir, script), st)
	} else if len(texts) == 0 && cmd.stdin != nil {
		streams = []stream{*cmd.stdin}
	}

	for _, s := range streams {
		switch {
		case s.remote:
			return deny(famRemote, "pipes code downloaded from the network into %s", cmd.args[0].s)
		case !s.known:
			return deny(famParse, "cannot read the %s code that %s runs", lang, cmd.args[0].s)
		}

		texts = append(texts, s.text)
	}

	for _, t := range texts {
		if err := check(t, cmd, st); err != nil {
			return err
		}
	}

	return nil
}

// doShellScript matches the AppleScript and JavaScript for Automation
// commands that run a shell command or other script: do shell script,
// Terminal's do script, doShellScript, and run script (Apple TN2065).
var doShellScript = regexp.MustCompile(`(?i)\bdo\s+(shell\s+)?script\b|\bdoShellScript\s*\(|\brun\s*script\b|\brunScript\s*\(`)

// appleScript checks the shell commands AppleScript code runs: each must be
// one string literal, which is checked as sh code.
func (c *checker) appleScript(code string, cmd *command, st *state) error {
	for _, m := range doShellScript.FindAllStringIndex(code, -1) {
		word := code[m[0]:m[1]]
		lit, ok := stringLiteral(strings.TrimLeft(code[m[1]:], " \t"))

		if !ok || strings.Contains(strings.ToLower(word), "run") {
			return deny(famParse, "cannot read the command osascript runs with %s; run the command itself", strings.TrimRight(word, " ("))
		}

		if err := c.nestedScript("sh", lit, nil, cmd.with(nil), st, shellMode{child: true}); err != nil {
			return err
		}
	}

	return nil
}

// stringLiteral reads the AppleScript or JavaScript string literal at the
// start of s, unescaped, if nothing joins another value to it.
func stringLiteral(s string) (string, bool) {
	if s == "" || s[0] != '"' && s[0] != '\'' {
		return "", false
	}

	var b strings.Builder

	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			if i+1 < len(s) {
				i++
				b.WriteByte(s[i])
			}
		case s[0]:
			after := strings.TrimLeft(s[i+1:], " \t")

			return b.String(), !strings.HasPrefix(after, "&") && !strings.HasPrefix(after, "+")
		default:
			b.WriteByte(s[i])
		}
	}

	return "", false
}

// tclCommand matches a Tcl command that runs a program, and its words up to
// the end of the command: at the start of a line, after ;, or inside [ ]
// or { } (expect(1) spawn and system; Tcl exec(n), open(n)).
var tclCommand = regexp.MustCompile(`(?m)(?:^|[;\[{])\s*(spawn|exec|system|open)\b([^;\]\n]*)`)

// tclDynamic matches the Tcl that builds or renames commands the guard
// cannot follow: eval, uplevel, source, subst, interp, rename, apply,
// namespace, {*} expansion, and a command named by $ or [ ] at the start
// of a line or after ; or [.
var tclDynamic = regexp.MustCompile(`(?m)(?:^|[;\[{])\s*(?:eval|uplevel|source|subst|interp|rename|apply|namespace)\b|\{\*\}|(?:^|[;\[])\s*[$\[]`)

// tcl checks the programs Tcl code runs: spawn, exec, and system with fixed
// words are checked as sh, with standard input the guard cannot read, as a
// spawned program reads what send writes.
func (c *checker) tcl(code string, cmd *command, st *state) error {
	if m := tclDynamic.FindString(code); m != "" {
		return deny(famParse, "cannot follow the Tcl command %s builds with %s; run the command itself", cmd.args[0].s, strings.Trim(m, " \t\n;[{"))
	}

	for _, m := range tclCommand.FindAllStringSubmatch(code, -1) {
		words := strings.Fields(m[2])
		for len(words) > 0 && strings.HasPrefix(words[0], "-") {
			words = words[1:]
		}

		if m[1] == "open" && !strings.Contains(m[2], "|") {
			continue
		}

		if strings.ContainsAny(m[2], "$[") || m[1] == "open" {
			return deny(famParse, "cannot read the command %s runs with %s; run the command itself", cmd.args[0].s, m[1])
		}

		sub := cmd.with(nil)
		sub.stdin = &stream{}

		text := strings.NewReplacer("{", "'", "}", "'").Replace(strings.Join(words, " "))
		if err := c.nestedScript("sh", text, nil, sub, st, shellMode{child: true}); err != nil {
			return err
		}
	}

	return nil
}

// interpreterScript checks the script operand of an interpreter, or the
// code it reads from standard input when there is none.
func (c *checker) interpreterScript(name string, rest []field, cmd *command, st *state) error {
	if len(rest) > 0 && (baseName(rest[0].s) == "manage.py" || baseName(rest[0].s) == "artisan") {
		if err := c.database(cmd.with(rest), st); err != nil {
			return err
		}
	}

	if len(rest) > 0 && strings.Contains(rest[0].s, "://") {
		return deny(famRemote, "runs the script %s from the network with %s", rest[0].s, name)
	}

	if len(rest) > 0 && rest[0].s != "-" {
		return c.scriptFile(name, rest[0], nil, cmd, st, nil)
	}

	if cmd.stdin != nil && cmd.stdin.remote {
		return deny(famRemote, "pipes code downloaded from the network into %s", name)
	}

	if cmd.stdin != nil && cmd.stdin.known {
		return c.codeSecret(name, cmd.stdin.text, cmd.dir)
	}

	return nil
}

// execsInput matches code that runs text as code, as exec(sys.stdin.read())
// does.
var execsInput = regexp.MustCompile(`\b(exec|eval|execfile|compile|Function|instance_eval|class_eval|runInThisContext|runInNewContext)\b`)

// quotedText matches the string literals in a line of code.
var quotedText = regexp.MustCompile(`'([^'\n]*)'|"([^"\n]*)"`)

// inlineCode checks the code an interpreter runs from an option such as
// python -c: code from the network, code it cannot read, code that runs
// what it reads from a download, and code that opens a secret file by name.
func (c *checker) inlineCode(name string, f flagArg, cmd *command) error {
	switch {
	case f.f.w != nil && fetches(f.f.w):
		return deny(famRemote, "runs code downloaded from the network with %s %s", name, f.name)
	case isUnresolved(strings.TrimSpace(f.value)):
		return deny(famParse, "cannot read the code %s %s runs: %s", name, f.name, wordText(f.f))
	case cmd.stdin != nil && cmd.stdin.remote && execsInput.MatchString(f.value):
		return deny(famRemote, "pipes code downloaded from the network into %s %s, which runs it", name, f.name)
	}

	return c.codeSecret(name+" "+f.name, f.value, cmd.dir)
}

// codeSecret blocks code that names a secret file in a string literal.
func (c *checker) codeSecret(who, code, dir string) error {
	for _, m := range quotedText.FindAllStringSubmatch(code, -1) {
		if hit, ok := c.secretArg(dir, m[1]+m[2]); ok {
			return deny(famSecrets, "%s reads the secret file %s"+readTemplateInstead, who, hit)
		}
	}

	return nil
}

// denoScript skips deno's subcommand and options to the script it runs.
func denoScript(args []field) []field {
	if len(args) == 0 || !slices.Contains([]string{"run", "install", "compile", "x", "test", "bench"}, args[0].s) {
		return args
	}

	for i, a := range args[1:] {
		if !strings.HasPrefix(a.s, "-") {
			return args[i+1:]
		}
	}

	return nil
}

// isStdin reports whether a path names standard input.
func isStdin(p string) bool {
	return p == "/dev/stdin" || p == "/dev/fd/0" || p == "/proc/self/fd/0"
}

// shellArgs splits a shell's own options from its operands.
func shellArgs(args []field) (hasCommand, fromStdin bool, operands []field) {
	i := 0

	for i < len(args) {
		a := args[i].s

		switch {
		case a == "--" || a == "-":
			return hasCommand, fromStdin, args[i+1:]
		case a == "-o" || a == "+o" || a == "-O" || a == "+O" || a == "--rcfile" || a == "--init-file":
			i += 2

			continue
		case a == "--command":
			hasCommand = true
		case strings.HasPrefix(a, "--command="):
			return true, fromStdin, append([]field{{s: strings.TrimPrefix(a, "--command="), w: args[i].w}}, args[i+1:]...)
		case strings.HasPrefix(a, "--"):
		case len(a) > 1 && (a[0] == '-' || a[0] == '+'):
			hasCommand = hasCommand || strings.ContainsRune(a[1:], 'c')
			fromStdin = fromStdin || strings.ContainsRune(a[1:], 's')
		default:
			return hasCommand, fromStdin, args[i:]
		}

		i++
	}

	return hasCommand, fromStdin, nil
}

// shellCodeIndex returns the index in args of the code a shell runs with
// -c, or -1.
func shellCodeIndex(args []field) int {
	hasCommand, _, operands := shellArgs(args)

	i := len(args) - len(operands)
	if !hasCommand || len(operands) == 0 || i >= len(args) || args[i].s != operands[0].s {
		return -1
	}

	return i
}

// shellTrace returns the trace options a shell's flags turn on: -x, -v,
// -o xtrace, -o verbose, and --verbose.
func shellTrace(args []field) shellMode {
	st := &state{}

	for i := 0; i < len(args); i++ {
		a := args[i].s

		switch {
		case a == "--verbose":
			st.verbose = true
		case a == "--" || a == "-" || len(a) < 2 || a[0] != '-' && a[0] != '+':
			return shellMode{child: true, xtrace: st.xtrace, verbose: st.verbose, autocd: st.autocd}
		case strings.HasPrefix(a, "--"):
		default:
			setOptions(args[i:i+min(2, len(args)-i)], st)
			if strings.ContainsAny(a[1:], "oO") {
				i++
			}
		}
	}

	return shellMode{child: true, xtrace: st.xtrace, verbose: st.verbose, autocd: st.autocd}
}

func (c *checker) shell(name string, cmd *command, st *state) error {
	hasCommand, fromStdin, operands := shellArgs(cmd.args[1:])
	mode := shellTrace(cmd.args[1:])

	if err := c.startupFiles(name, cmd, st, mode); err != nil {
		return err
	}

	if hasCommand {
		if len(operands) == 0 {
			return nil
		}

		code := operands[0]
		if code.w != nil && fetches(code.w) {
			return deny(famRemote, "runs code downloaded from the network with %s -c", name)
		}

		return c.nestedScript(name, code.s, operands[1:], cmd, st, mode)
	}

	if len(operands) > 0 && !fromStdin {
		return c.scriptFile(name, operands[0], operands[1:], cmd, st, &mode)
	}

	in := cmd.stdin
	switch {
	case in == nil:
		return nil
	case in.remote:
		return deny(famRemote, "pipes code downloaded from the network into %s", name)
	case !in.known:
		return deny(famParse, "cannot read the script %s reads from standard input", name)
	}

	sub := cmd.with(cmd.args)
	sub.stdin = nil
	mode.stdin = true

	return c.nestedScript(name, in.text, append([]field{{s: name}}, operands...), sub, st, mode)
}

// startupFiles checks the startup files a shell reads before its script
// that this command wrote: BASH_ENV, ENV, --rcfile, ~/.bashrc and the
// login files for bash and sh, and .zshenv and the files after it in
// ZDOTDIR or ~ for zsh (bash(1) INVOCATION, zsh(1) STARTUP/SHUTDOWN FILES).
// Each is checked whether or not this shell would read it.
func (c *checker) startupFiles(name string, cmd *command, st *state, mode shellMode) error {
	env := func(k string) string {
		if v, ok := cmd.env[k]; ok {
			return v
		}

		return st.vars[k]
	}

	zdot := env("ZDOTDIR")
	if zdot == "" {
		zdot = c.home
	}

	files := []string{env("BASH_ENV"), env("ENV")}
	for _, f := range []string{".zshenv", ".zprofile", ".zshrc", ".zlogin"} {
		files = append(files, filepath.Join(zdot, f))
	}

	for _, f := range []string{".bashrc", ".bash_profile", ".bash_login", ".profile"} {
		files = append(files, filepath.Join(c.home, f))
	}

	for i := 1; i+1 < len(cmd.args); i++ {
		if a := cmd.args[i].s; a == "--rcfile" || a == "--init-file" {
			files = append(files, cmd.args[i+1].s)
		}
	}

	for _, f := range files {
		if f == "" || isUnresolved(f) {
			continue
		}

		if len(c.versions(absPath(cmd.dir, f), st)) > 0 {
			if err := c.scriptFile(name, field{s: f}, nil, cmd.with(nil), st, &mode); err != nil {
				return err
			}
		}
	}

	return nil
}

// scriptFile checks a script an interpreter runs from a file: one that came
// from the network is blocked, and a shell script written earlier in the
// same command is checked. mode is nil for a script that is not a shell's.
func (c *checker) scriptFile(name string, f field, params []field, cmd *command, st *state, mode *shellMode) error {
	if f.w != nil && fetches(f.w) {
		return deny(famRemote, "runs a script downloaded from the network with %s", name)
	}

	if isUnresolved(f.s) {
		return deny(famParse, "cannot read the script %s that %s runs", wordText(f), name)
	}

	p := absPath(cmd.dir, f.s)
	if isStdin(f.s) && cmd.stdin != nil && cmd.stdin.remote {
		return deny(famRemote, "pipes code downloaded from the network into %s", name)
	}

	for _, s := range c.versions(p, st) {
		switch {
		case s.remote:
			return deny(famRemote, "runs %s, which was downloaded from the network", f.s)
		case mode == nil:
		case !s.known:
			return deny(famParse, "cannot read the script %s that %s runs", f.s, name)
		default:
			if err := c.nestedScript(name, s.text, append([]field{{s: f.s}}, params...), cmd, st, *mode); err != nil {
				return err
			}
		}
	}

	return nil
}

// shellMode is how a nested script runs: in a child shell, which does not
// share the functions of its parent, with its own trace options, or in the
// current shell.
type shellMode struct {
	child           bool
	xtrace, verbose bool
	// autocd and stdin mean zsh's AUTO_CD is on and the shell reads its
	// script from standard input.
	autocd, stdin bool
}

// nestedScript checks the script a shell runs. params are $0, $1, ...
func (c *checker) nestedScript(name, text string, params []field, cmd *command, st *state, mode shellMode) error {
	if isUnresolved(text) {
		return deny(famParse, "cannot read the script %s runs: %s", name, text)
	}

	sub := st.clone()
	sub.cwd = cmd.dir
	sub.stdin = cmd.stdin

	if mode.child {
		sub.detached = true
		sub.xtrace, sub.verbose = mode.xtrace, mode.verbose
		sub.zsh, sub.autocd, sub.fromStdin = name == "zsh", mode.autocd, mode.stdin

		for k, fn := range sub.funcs {
			sub.funcs[k] = function{body: fn.body}
		}
	}

	maps.Copy(sub.vars, cmd.env)

	sub.params, sub.paramsKnown = nil, true
	if len(params) > 1 {
		sub.params = strs(params[1:])
	}

	return c.script(text, sub)
}

// eval runs its joined arguments as a script in the current shell.
func (c *checker) eval(cmd *command, st *state) error {
	for _, a := range cmd.args[1:] {
		if a.w != nil && fetches(a.w) {
			return deny(famRemote, "evals code downloaded from the network")
		}
	}

	text := strings.Join(strs(cmd.args[1:]), " ")
	if isUnresolved(text) {
		return deny(famParse, "cannot read the script eval runs: %s", text)
	}

	return c.script(text, st)
}

// source runs a file in the current shell.
func (c *checker) source(cmd *command, st *state) error {
	if len(cmd.args) < 2 {
		return nil
	}

	f := cmd.args[1]
	if f.w != nil && fetches(f.w) {
		return deny(famRemote, "sources a script downloaded from the network")
	}

	if isStdin(f.s) && cmd.stdin != nil && cmd.stdin.remote {
		return deny(famRemote, "sources code downloaded from the network")
	}

	if isUnresolved(f.s) {
		return deny(famParse, "cannot read the script %s that source runs", wordText(f))
	}

	if hit, ok := c.secretArg(cmd.dir, f.s); ok {
		if st.xtrace || st.verbose {
			return deny(famSecrets, "sourcing the secret file %s under set -x or set -v prints its values; turn tracing off first (set +xv), or ask the user", hit)
		}

		st.secretEnv = true
	}

	vs := c.versions(absPath(cmd.dir, f.s), st)
	for _, s := range vs {
		switch {
		case s.remote:
			return deny(famRemote, "sources %s, which was downloaded from the network", f.s)
		case !s.known:
			return deny(famParse, "cannot read the script %s that source runs", f.s)
		}
	}

	// Each version is checked; the one this shell wrote last shapes it.
	for _, s := range vs[min(len(vs), 1):] {
		if err := c.script(s.text, st.clone()); err != nil {
			return err
		}
	}

	if len(vs) == 0 {
		return nil
	}

	return c.script(vs[0].text, st)
}

// embedded checks the commands that trap, alias, and watch run later.
func (c *checker) embedded(cmd *command, st *state) error {
	name := baseName(cmd.args[0].s)

	var scripts []string

	switch name {
	case "trap":
		_, _, rest := leading(cmd.args[1:], optSpec{}, false)
		if len(rest) > 1 && rest[0].s != "-" {
			scripts = append(scripts, rest[0].s)
		}
	case "alias":
		_, _, rest := leading(cmd.args[1:], optSpec{}, false)
		for _, a := range rest {
			if _, value, ok := strings.Cut(a.s, "="); ok {
				scripts = append(scripts, value)
			}
		}
	case "watch":
		opts, _, rest := leading(cmd.args[1:], optSpec{short: "nq", long: []string{"--interval", "--equexit"}}, false)
		if opts.has("-x", "--exec") {
			_, err := c.run(cmd.with(rest), st.clone())

			return err
		}

		scripts = append(scripts, strings.Join(strs(rest), " "))
	}

	// trap and alias run their text in this shell; watch runs sh -c.
	mode := shellMode{child: name == "watch"}

	for _, s := range scripts {
		if err := c.nestedScript(name, s, nil, cmd, st, mode); err != nil {
			return err
		}
	}

	return nil
}

// at checks the job at and batch run later with sh: its standard input, or
// the file -f names (at(1)). -l, -r, -c, and -d list, remove, or print
// jobs.
func (c *checker) at(cmd *command, st *state) error {
	a := parseArgs(cmd.args[1:], optSpec{short: "qft"})
	if a.has("-l", "-r", "-c", "-d") {
		return nil
	}

	args := []field{{s: "sh"}}
	if f, ok := a.value("-f"); ok {
		args = append(args, field{s: f})
	}

	return c.shell("sh", cmd.with(args), st)
}

// makeOptions lists the make options that take a value.
var makeOptions = optSpec{short: "fCIoWjl", long: []string{
	"--file", "--makefile", "--directory", "--include-dir", "--old-file", "--assume-old", "--what-if", "--new-file",
	"--assume-new", "--eval",
}}

// makefile checks the recipes make runs from a makefile it reads from
// standard input, from --eval, or that this command wrote: -f, or else
// GNUmakefile, makefile, and Makefile (make(1)). A makefile on disk is not
// read.
func (c *checker) makefile(cmd *command, st *state) error {
	a := parseArgs(cmd.args[1:], makeOptions)

	dir := cmd.dir
	if d, ok := a.value("-C", "--directory"); ok {
		dir = absPath(dir, d)
	}

	files := vals(a.values("-f", "--file", "--makefile"))
	if len(files) == 0 {
		files = []string{"GNUmakefile", "makefile", "Makefile"}
	}

	var streams []stream

	for _, f := range files {
		switch {
		case f == "-" || isStdin(f):
			if cmd.stdin != nil {
				streams = append(streams, *cmd.stdin)
			}
		case !isUnresolved(f):
			streams = append(streams, c.versions(absPath(dir, f), st)...)
		}
	}

	for _, e := range a.values("--eval") {
		streams = append(streams, stream{text: e.value, known: true})
	}

	sub := cmd.with(nil)
	sub.dir, sub.stdin = dir, nil

	for _, s := range streams {
		switch {
		case s.remote:
			return deny(famRemote, "make runs a makefile downloaded from the network")
		case !s.known:
			return deny(famParse, "cannot read the makefile make runs")
		}

		if err := c.recipes(s.text, sub, st); err != nil {
			return err
		}
	}

	return nil
}

// makeRef matches a make variable or function reference: $(…), ${…}, or
// $ and one character. $$ is a literal $.
var makeRef = regexp.MustCompile(`\$(\([^)]*\)|\{[^}]*\}|[^$])`)

// makeShell matches the make text that runs the shell outside a recipe or
// changes the program that runs recipes: $(shell …), !=, and SHELL.
var makeShell = regexp.MustCompile(`(?m)[$][({]shell\b|!=|^\s*(?:export\s+|override\s+)?(?:SHELL|\.SHELLFLAGS)\s*[:?+]*=`)

// makeVar is the shell variable recipes reads a make reference as. Its
// value is unknown.
const makeVar = "__agent_guard_make"

// recipes checks each recipe line of a makefile, the lines that start with
// a tab, as sh runs it, without its @, -, and + prefixes. A make reference
// is a value the guard cannot read.
func (c *checker) recipes(text string, cmd *command, st *state) error {
	cmd = cmd.with(nil)
	cmd.env = map[string]string{makeVar: unresolved}

	if m := makeShell.FindString(text); m != "" {
		return deny(famParse, "make runs a shell command the guard cannot read with %s; run the command itself", strings.TrimSpace(m))
	}

	for line := range strings.SplitSeq(strings.ReplaceAll(text, "\\\n\t", " "), "\n") {
		rest, ok := strings.CutPrefix(line, "\t")
		if !ok {
			continue
		}

		rest = strings.TrimLeft(rest, "@-+ \t")
		parts := strings.Split(rest, "$$")

		for i, p := range parts {
			parts[i] = makeRef.ReplaceAllString(p, "${"+makeVar+"}")
		}

		if err := c.nestedScript("sh", strings.Join(parts, "$"), nil, cmd, st, shellMode{child: true}); err != nil {
			return err
		}
	}

	return nil
}
