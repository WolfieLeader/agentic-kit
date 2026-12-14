package guard

import (
	"maps"
	"regexp"
	"slices"
	"strings"
)

var shells = []string{"sh", "bash", "zsh", "dash", "ksh", "mksh", "ash", "fish", "yash", "posh"}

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

// interpreterScript checks the script operand of an interpreter, or the
// code it reads from standard input when there is none.
func (c *checker) interpreterScript(name string, rest []field, cmd *command, st *state) error {
	if len(rest) > 0 && baseName(rest[0].s) == "manage.py" {
		if err := c.database(cmd.with(rest), st); err != nil {
			return err
		}
	}

	if len(rest) > 0 && strings.Contains(rest[0].s, "://") {
		return deny(famRemote, "runs the script %s from the network with %s", rest[0].s, name)
	}

	if len(rest) > 0 && rest[0].s != "-" {
		return c.scriptFile(name, rest[0], cmd, st, false)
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

func (c *checker) shell(name string, cmd *command, st *state) error {
	hasCommand, fromStdin, operands := shellArgs(cmd.args[1:])

	if hasCommand {
		if len(operands) == 0 {
			return nil
		}

		code := operands[0]
		if code.w != nil && fetches(code.w) {
			return deny(famRemote, "runs code downloaded from the network with %s -c", name)
		}

		return c.nestedScript(name, code.s, operands[1:], cmd, st)
	}

	if len(operands) > 0 && !fromStdin {
		return c.scriptFile(name, operands[0], cmd, st, true)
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

	return c.nestedScript(name, in.text, append([]field{{s: name}}, operands...), sub, st)
}

// scriptFile checks a script an interpreter runs from a file: one that came
// from the network is blocked, and a shell script written earlier in the
// same command is checked.
func (c *checker) scriptFile(name string, f field, cmd *command, st *state, isShellScript bool) error {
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

	s, written := st.files[p]
	if !written {
		return nil
	}

	if s.remote {
		return deny(famRemote, "runs %s, which was downloaded from the network", f.s)
	}

	if !isShellScript {
		return nil
	}

	if !s.known {
		return deny(famParse, "cannot read the script %s that %s runs", f.s, name)
	}

	return c.nestedScript(name, s.text, []field{{s: f.s}}, cmd, st)
}

// nestedScript checks the script a child shell runs. params are $0, $1, ...
func (c *checker) nestedScript(name, text string, params []field, cmd *command, st *state) error {
	if isUnresolved(text) {
		return deny(famParse, "cannot read the script %s runs: %s", name, text)
	}

	sub := st.clone()
	sub.cwd = cmd.dir
	sub.stdin = cmd.stdin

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

	if _, ok := c.secretArg(cmd.dir, f.s); ok {
		st.secretEnv = true
	}

	s, written := st.files[absPath(cmd.dir, f.s)]
	switch {
	case !written:
		return nil
	case s.remote:
		return deny(famRemote, "sources %s, which was downloaded from the network", f.s)
	case !s.known:
		return deny(famParse, "cannot read the script %s that source runs", f.s)
	}

	return c.script(s.text, st)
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

	for _, s := range scripts {
		if err := c.nestedScript(name, s, nil, cmd, st); err != nil {
			return err
		}
	}

	return nil
}
