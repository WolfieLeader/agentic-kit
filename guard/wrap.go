package guard

import (
	"maps"
	"regexp"
	"slices"
	"strings"
)

// flagArg is one option of a command line.
type flagArg struct {
	name     string
	value    string
	hasValue bool
	f        field
}

// optSpec says which options take a value.
type optSpec struct {
	// short lists the single-letter options that take a value.
	short string
	// long lists the long options, with their dashes, that take a value.
	long []string
	// single means options are whole words like -name, not letter clusters.
	single bool
}

// argv is a command line split into options and operands.
type argv struct {
	flags []flagArg
	pos   []field
	// dashdash is the index in pos of the first operand after "--", or -1.
	dashdash int
}

// parseArgs splits args into options and operands. Options may follow
// operands, as with GNU getopt.
func parseArgs(args []field, spec optSpec) argv {
	out := argv{dashdash: -1}

	for i := 0; i < len(args); i++ {
		a := args[i]

		switch {
		case a.s == "--" && out.dashdash < 0:
			out.dashdash = len(out.pos)
			out.pos = append(out.pos, args[i+1:]...)

			return out
		case len(a.s) < 2 || a.s[0] != '-' || out.dashdash >= 0:
			out.pos = append(out.pos, a)
		case strings.HasPrefix(a.s, "--") || spec.single:
			i += parseLong(&out, args, i, spec)
		default:
			i += parseCluster(&out, args, i, spec)
		}
	}

	return out
}

func parseLong(out *argv, args []field, i int, spec optSpec) int {
	a := args[i]
	if name, value, ok := strings.Cut(a.s, "="); ok {
		out.flags = append(out.flags, flagArg{name: name, value: value, hasValue: true, f: a})

		return 0
	}

	if slices.Contains(spec.long, a.s) && i+1 < len(args) {
		out.flags = append(out.flags, flagArg{name: a.s, value: args[i+1].s, hasValue: true, f: args[i+1]})

		return 1
	}

	out.flags = append(out.flags, flagArg{name: a.s, f: a})

	return 0
}

func parseCluster(out *argv, args []field, i int, spec optSpec) int {
	a := args[i]

	for j := 1; j < len(a.s); j++ {
		name := "-" + a.s[j:j+1]
		if !strings.Contains(spec.short, a.s[j:j+1]) {
			out.flags = append(out.flags, flagArg{name: name, f: a})

			continue
		}

		if j+1 < len(a.s) {
			out.flags = append(out.flags, flagArg{name: name, value: a.s[j+1:], hasValue: true, f: a})

			return 0
		}

		if i+1 < len(args) {
			out.flags = append(out.flags, flagArg{name: name, value: args[i+1].s, hasValue: true, f: args[i+1]})

			return 1
		}

		out.flags = append(out.flags, flagArg{name: name, f: a})
	}

	return 0
}

// has reports whether any of names was given.
func (a argv) has(names ...string) bool {
	for _, f := range a.flags {
		if slices.Contains(names, f.name) {
			return true
		}
	}

	return false
}

// values returns the values given to any of names.
func (a argv) values(names ...string) []flagArg {
	var out []flagArg

	for _, f := range a.flags {
		if f.hasValue && slices.Contains(names, f.name) {
			out = append(out, f)
		}
	}

	return out
}

// value returns the last value given to any of names.
func (a argv) value(names ...string) (string, bool) {
	vs := a.values(names...)
	if len(vs) == 0 {
		return "", false
	}

	return vs[len(vs)-1].value, true
}

// operand returns the i-th operand, or "".
func (a argv) operand(i int) string {
	if i >= 0 && i < len(a.pos) {
		return a.pos[i].s
	}

	return ""
}

// longPrefix reports whether arg is full or a prefix of it at least min
// bytes long, the way git accepts abbreviated long options.
func longPrefix(arg, full string, minLen int) bool {
	return len(arg) >= minLen && strings.HasPrefix(full, arg)
}

// leading splits off the options before the first operand, the way a
// wrapper such as sudo or timeout reads its own options before the command
// it runs.
func leading(args []field, spec optSpec, assigns bool) (argv, map[string]string, []field) {
	out := argv{dashdash: -1}
	env := map[string]string{}

	i := 0
	for i < len(args) {
		a := args[i]

		switch {
		case a.s == "--":
			return out, env, args[i+1:]
		case len(a.s) > 1 && a.s[0] == '-':
			if strings.HasPrefix(a.s, "--") || spec.single {
				i += parseLong(&out, args, i, spec)
			} else {
				i += parseCluster(&out, args, i, spec)
			}
		case assigns && isAssignment(a.s):
			name, value, _ := strings.Cut(a.s, "=")
			env[name] = value
		default:
			return out, env, args[i:]
		}

		i++
	}

	return out, env, nil
}

func isAssignment(s string) bool {
	name, _, ok := strings.Cut(s, "=")
	if !ok || name == "" {
		return false
	}

	for i, r := range name {
		letter := r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		if !letter && (i == 0 || r < '0' || r > '9') {
			return false
		}
	}

	return true
}

// wrapSpecs are the programs that run another program given as their
// operands.
var wrapSpecs = map[string]optSpec{
	"env":        {short: "uCSP", long: []string{"--unset", "--chdir", "--split-string"}},
	"command":    {},
	"builtin":    {},
	"exec":       {short: "a"},
	"time":       {short: "of", long: []string{"--output", "--format"}},
	"nice":       {short: "n", long: []string{"--adjustment"}},
	"nohup":      {},
	"setsid":     {},
	"unbuffer":   {},
	"sudo":       {short: "ugCDhprtTUR", long: []string{"--user", "--group", "--chdir", "--host", "--prompt", "--role", "--type", "--close-from", "--other-user", "--chroot", "--command-timeout"}},
	"doas":       {short: "uC"},
	"timeout":    {short: "sk", long: []string{"--signal", "--kill-after"}},
	"gtimeout":   {short: "sk", long: []string{"--signal", "--kill-after"}},
	"stdbuf":     {short: "ioe", long: []string{"--input", "--output", "--error"}},
	"ionice":     {short: "cnp", long: []string{"--class", "--classdata", "--pid"}},
	"caffeinate": {short: "wt"},
	"!":          {},
	"noglob":     {},
	"nocorrect":  {},
	"arch":       {single: true, long: []string{"-arch", "-e", "-d"}},
	"xcrun":      {single: true, long: []string{"--sdk", "-sdk", "--toolchain", "-toolchain"}},
	"flock":      {short: "wEc", long: []string{"--timeout", "--wait", "--conflict-exit-code", "--command"}},
	"script":     {short: "BcEFIOoTt", long: []string{"--command", "--echo", "--log-in", "--log-out", "--log-io", "--log-timing", "--logging-format", "--output-limit", "--timing"}},
	"parallel": {short: "jSaIdEnNlLsCPX", long: []string{
		"--jobs", "--sshlogin", "--arg-file", "--delimiter", "--colsep", "--results", "--joblog", "--tmpdir", "--workdir",
		"--timeout", "--max-args", "--max-replace-args", "--replace",
	}},
	"xargs": {short: "IiLlnPsdEea", long: []string{
		"--arg-file", "--delimiter", "--max-lines", "--max-args", "--max-procs", "--max-chars", "--process-slot-var",
	}},
	// zsh's - precommand modifier runs the command with a dash before
	// argv[0] (zshmisc(1), PRECOMMAND MODIFIERS).
	"-": {},
	"strace": {short: "abeEIoOpPsSuUX", long: []string{
		"--output", "--trace", "--signal", "--status", "--string-limit", "--columns", "--attach", "--user", "--env",
		"--trace-path", "--summary-sort-by", "--decode-fds", "--quiet",
	}},
	"ltrace":       {short: "aADeFlnopsuwx", long: []string{"--output", "--library", "--align", "--indent"}},
	"fakeroot":     {short: "lisb", long: []string{"--lib", "--faked", "--fd-base"}},
	"unshare":      {short: "SGRwl", long: []string{"--setuid", "--setgid", "--root", "--wd", "--propagation", "--setgroups", "--map-user", "--map-group", "--map-users", "--map-groups", "--monotonic", "--boottime", "--load-interp"}},
	"sandbox-exec": {short: "fnpD"},
	"chronic":      {},
	"valgrind":     {},
	"taskset":      {},
	"chrt":         {short: "TPD", long: []string{"--sched-runtime", "--sched-period", "--sched-deadline"}},
	"systemd-run": {short: "upEHM", long: []string{
		"--unit", "--property", "--description", "--slice", "--setenv", "--uid", "--gid", "--nice", "--working-directory",
		"--host", "--machine", "--on-active", "--on-boot", "--on-startup", "--on-unit-active", "--on-unit-inactive",
		"--on-calendar", "--timer-property", "--path-property", "--socket-property", "--service-type",
	}},
}

// sameShell are the wrappers that run a command in the shell itself, so it
// may call a shell function; the others run a separate program.
var sameShell = []string{"time", "!", "noglob", "nocorrect", "-"}

func isWrapper(name string) bool {
	_, ok := wrapSpecs[name]

	return ok
}

// unwrap returns the command a wrapper runs, or nil when name is not a
// wrapper.
func (c *checker) unwrap(name string, cmd *command) (*command, bool, error) {
	if inner := c.runner(name, cmd); inner != nil {
		return inner, true, nil
	}

	spec, ok := wrapSpecs[name]
	if !ok {
		return nil, false, nil
	}

	opts, env, rest := leading(cmd.args[1:], spec, name == "env" || name == "sudo")

	inner := cmd.with(rest)
	inner.env = maps.Clone(cmd.env)
	inner.external = cmd.external || !slices.Contains(sameShell, name)
	maps.Copy(inner.env, env)

	for _, k := range slices.Sorted(maps.Keys(env)) {
		if err := c.setVar(k, env[k], cmd.dir, c.start()); err != nil {
			return nil, false, err
		}
	}

	switch name {
	case "env":
		return envCommand(opts, inner), true, nil
	case "command":
		if opts.has("-v", "-V") {
			return inner.with(nil), true, nil
		}
	case "sudo":
		return c.sudoCommand(opts, inner), true, nil
	case "timeout", "gtimeout", "taskset", "chrt":
		// The first operand is a duration, a CPU mask, or a priority; with
		// -p, taskset and chrt change a running process instead.
		switch {
		case name != "timeout" && name != "gtimeout" && opts.has("-p", "--pid", "-m", "--max"):
			inner.args = nil
		case len(rest) > 0:
			inner.args = rest[1:]
		}
	case "xargs":
		return xargsCommand(opts, inner), true, nil
	case "flock", "script":
		// Both take a file before the command, or the command as -c text,
		// which flock reads after the file.
		code, ok := opts.value("-c", "--command")
		if !ok && len(rest) > 2 && (rest[1].s == "-c" || rest[1].s == "--command") {
			code, ok = rest[2].s, true
		}

		switch {
		case ok:
			inner.args = []field{{s: "sh"}, {s: "-c"}, {s: code}}
		case len(rest) > 0:
			inner.args = rest[1:]
		}
	case "parallel":
		return parallelCommand(inner), true, nil
	}

	return inner, true, nil
}

// parallelCommand returns the command GNU parallel runs: its template with
// the arguments after :::, or with lines it reads, which the guard cannot
// see, when there are none. A template that is missing runs each line as a
// command.
func parallelCommand(inner *command) *command {
	args := inner.args
	items := []field{{s: unresolved}}

	if i := slices.IndexFunc(args, func(a field) bool { return strings.HasPrefix(a.s, ":::") }); i >= 0 {
		items = slices.DeleteFunc(slices.Clone(args[i+1:]), func(a field) bool { return strings.HasPrefix(a.s, ":::") })
		args = args[:i]
	}

	switch {
	case len(args) == 0:
		inner.args = []field{{s: "sh"}, {s: "-c"}, {s: unresolved}}
	case slices.ContainsFunc(args, func(a field) bool { return strings.Contains(a.s, "{") }):
		inner.args = slices.Clone(args)
		for i, a := range inner.args {
			if strings.Contains(a.s, "{") && len(items) > 0 {
				inner.args[i] = field{s: strings.ReplaceAll(a.s, "{}", items[0].s)}
			}
		}
	default:
		inner.args = append(slices.Clone(args), items...)
	}

	inner.stdin = nil

	return inner
}

func envCommand(opts argv, inner *command) *command {
	if dir, ok := opts.value("-C", "--chdir"); ok {
		inner.dir = absPath(inner.dir, dir)
	}

	if split, ok := opts.value("-S", "--split-string"); ok {
		var words []field
		for w := range strings.FieldsSeq(split) {
			words = append(words, field{s: w})
		}

		inner.args = append(words, inner.args...)
	}

	return inner
}

func (c *checker) sudoCommand(opts argv, inner *command) *command {
	if dir, ok := opts.value("-D", "--chdir"); ok {
		inner.dir = absPath(inner.dir, dir)
	}

	switch {
	case opts.has("-e", "--edit"):
		inner.args = append([]field{{s: "sudoedit"}}, inner.args...)
	case opts.has("-s", "--shell", "-i", "--login") && len(inner.args) > 0:
		script := strings.Join(strs(inner.args), " ")
		inner.args = []field{{s: "sh"}, {s: "-c"}, {s: script}}
	}

	return inner
}

// xargsCommand appends the items xargs reads from standard input: the words
// of a known input, or an unresolved word.
func xargsCommand(opts argv, inner *command) *command {
	var items []field

	if in := inner.stdin; in != nil && in.known && !opts.has("-0", "--null", "-d", "--delimiter", "-a", "--arg-file") {
		for w := range strings.FieldsSeq(in.text) {
			items = append(items, field{s: w})
		}
	} else {
		items = []field{{s: unresolved}}
	}

	if repl, ok := opts.value("-I", "-i", "--replace"); ok || opts.has("-i", "--replace") {
		if !ok {
			repl = "{}"
		}

		args := slices.Clone(inner.args)
		for i, a := range args {
			if strings.Contains(a.s, repl) {
				args[i] = field{s: strings.ReplaceAll(a.s, repl, unresolved)}
			}
		}

		inner.args = args
		inner.stdin = nil

		return inner
	}

	if len(inner.args) == 0 {
		inner.args = []field{{s: "echo"}}
	}

	inner.args = append(slices.Clone(inner.args), items...)
	inner.stdin = nil

	return inner
}

// runners are the programs runner sees through.
var runners = []string{
	"corepack", "npx", "bunx", "pnpx", "uvx", "npm", "pnpm", "yarn", "bun", "uv", "poetry", "pipenv", "pdm", "hatch",
	"bundle", "aws-vault", "doppler", "infisical", "mise", "rtx", "dotenv", "dotenvx", "cross-env", "cross-env-shell",
	"direnv", "nix", "nix-shell", "tmux", "ssh", "su", "runuser", "sg", "busybox", "launchctl", "hyperfine", "watchexec",
	"gdb", "entr", "nodemon", "watchman-make",
}

func isRunner(name string) bool { return slices.Contains(runners, name) }

// runner sees through package runners such as npx and pnpm dlx, which run
// the program named by their first operand, and programs that run a
// command as another user, on another host, or repeatedly.
func (c *checker) runner(name string, cmd *command) *command {
	inner := c.runnerCommand(name, cmd)
	if inner != nil {
		inner.external = true
	}

	return inner
}

func (c *checker) runnerCommand(name string, cmd *command) *command {
	args := cmd.args[1:]

	switch name {
	case "corepack":
		if len(args) > 0 && !slices.Contains([]string{"enable", "disable", "prepare", "install", "use", "up", "pack", "cache", "help"}, args[0].s) && !strings.HasPrefix(args[0].s, "-") {
			return cmd.with(args)
		}
	case "npx", "bunx", "pnpx", "uvx":
		return runnerBin(cmd, args, optSpec{short: "pc", long: []string{"--package", "--call", "--from", "--with", "--python"}})
	case "npm", "pnpm", "yarn", "bun", "uv", "poetry", "pipenv", "pdm", "hatch", "bundle":
		return packageRunner(name, cmd)
	case "aws-vault", "doppler", "infisical", "mise", "rtx", "dotenv", "dotenvx":
		return secretsRunner(cmd, args)
	case "cross-env", "cross-env-shell":
		_, _, rest := leading(args, optSpec{}, true)

		return cmd.with(rest)
	case "direnv":
		if len(args) > 2 && args[0].s == "exec" {
			return cmd.with(args[2:])
		}
	case "nix", "nix-shell":
		return nixCommand(name, cmd, args)
	case "tmux":
		return tmuxCommand(cmd, args)
	case "ssh":
		return sshCommand(cmd, args)
	case "su", "runuser":
		return suCommand(cmd, args)
	case "sg":
		return sgCommand(cmd, args)
	case "busybox":
		if len(args) > 0 && !strings.HasPrefix(args[0].s, "-") {
			return cmd.with(args)
		}
	case "launchctl":
		return launchctlCommand(cmd, args)
	case "hyperfine":
		return hyperfineCommand(cmd, args)
	case "watchexec":
		return watchexecCommand(cmd, args)
	case "entr", "nodemon", "watchman-make":
		return watcherCommand(name, cmd, args)
	case "gdb":
		// gdb --args runs the program after it, with its arguments.
		if i := slices.IndexFunc(args, func(a field) bool { return a.s == "--args" }); i >= 0 {
			return cmd.with(args[i+1:])
		}
	}

	return nil
}

// watcherCommand returns what a file watcher runs on each change. entr
// runs its operands, and with -s its first operand through $SHELL
// (entr(1), -s). nodemon runs sh -c with the -x or --exec program, node by
// default, and its operands (nodemon lib/monitor/run.js:61-101 at df00a4e).
// watchman-make runs --run, and --make with each target, through the shell
// (watchman website/docs/watchman-make.md at 4f9eb56).
func watcherCommand(name string, cmd *command, args []field) *command {
	switch name {
	case "entr":
		opts, _, rest := leading(args, optSpec{}, false)
		if opts.has("-s") {
			return shellText(cmd, rest[:min(len(rest), 1)])
		}

		return cmd.with(rest)
	case "nodemon":
		a := parseArgs(args, optSpec{short: "iwxedP", long: []string{
			"--config", "--ignore", "--signal", "--watch", "--cwd", "--ext", "--exec", "--delay", "--polling-interval",
		}})

		program, ok := a.value("-x", "--exec")
		if !ok {
			program = "node"
		}

		return shellText(cmd, append([]field{{s: program}}, a.pos...))
	}

	a := parseArgs(args, optSpec{short: "prt", long: []string{"--pattern", "--run", "--target", "--make", "--root", "--settle", "--connect-timeout"}})

	var code []field
	for _, f := range a.values("-r", "--run") {
		code = append(code, field{s: f.value})
	}

	if t := a.values("-t", "--target"); len(t) > 0 {
		program, ok := a.value("--make")
		if !ok {
			program = "make"
		}

		code = append(code, field{s: program + " " + strings.Join(vals(t), " ")})
	}

	return shellLines(cmd, code)
}

// shellText is a command that runs code as sh -c does.
func shellText(cmd *command, code []field) *command {
	return cmd.with([]field{{s: "sh"}, {s: "-c"}, {s: strings.Join(strs(code), " ")}})
}

// sshCommand returns the commands ssh runs: the words after the host, which
// the remote shell runs as one line, and the local commands ProxyCommand,
// LocalCommand, and KnownHostsCommand run (ssh_config(5)).
func sshCommand(cmd *command, args []field) *command {
	opts, _, rest := leading(args, optSpec{short: "BbcDEeFIiJLlmOoPpQRSWw"}, false)

	var code []field

	for _, o := range opts.values("-o") {
		key, value, ok := strings.Cut(o.value, "=")
		if !ok {
			key, value, _ = strings.Cut(o.value, " ")
		}

		switch strings.ToLower(strings.TrimSpace(key)) {
		case "proxycommand", "localcommand", "remotecommand", "knownhostscommand":
			code = append(code, field{s: value})
		}
	}

	if len(rest) > 1 && !opts.has("-s", "-N") {
		code = append(code, field{s: strings.Join(strs(rest[1:]), " ")})
	}

	if len(code) == 0 {
		return cmd.with(nil)
	}

	return shellLines(cmd, code)
}

// suCommand returns what su or runuser runs: the code of -c, or the command
// after runuser -u user.
func suCommand(cmd *command, args []field) *command {
	a := parseArgs(args, optSpec{short: "cgGsuw", long: []string{
		"--command", "--session-command", "--group", "--supp-group", "--shell", "--user", "--whitelist-environment",
	}})

	if code, ok := a.value("-c", "--command", "--session-command"); ok {
		return shellText(cmd, []field{{s: code}})
	}

	if _, ok := a.value("-u", "--user"); ok {
		return cmd.with(a.pos)
	}

	// Words after the user go to the user's shell, as in su root -c cmd.
	if len(a.pos) > 1 {
		return cmd.with(append([]field{{s: "sh"}}, a.pos[1:]...))
	}

	return cmd.with(nil)
}

// sgCommand returns what sg group [-c] command runs with /bin/sh -c.
func sgCommand(cmd *command, args []field) *command {
	if len(args) > 0 && args[0].s == "-" {
		args = args[1:]
	}

	switch {
	case len(args) > 2 && args[1].s == "-c":
		return shellText(cmd, args[2:])
	case len(args) > 1:
		return shellText(cmd, args[1:])
	}

	return cmd.with(nil)
}

// launchctlCommand returns what launchctl asuser, bsexec, or submit runs.
func launchctlCommand(cmd *command, args []field) *command {
	if len(args) == 0 {
		return nil
	}

	switch args[0].s {
	case "asuser", "bsexec":
		if len(args) > 2 {
			return cmd.with(args[2:])
		}
	case "submit":
		if i := slices.IndexFunc(args, func(a field) bool { return a.s == "--" }); i >= 0 {
			return cmd.with(args[i+1:])
		}
	}

	return nil
}

// hyperfineCommand returns the shell code hyperfine runs: each benchmark
// command and the --setup, --prepare, --conclude, and --cleanup commands
// (hyperfine(1)).
func hyperfineCommand(cmd *command, args []field) *command {
	takes := map[string]int{
		"-w": 1, "--warmup": 1, "-m": 1, "--min-runs": 1, "-M": 1, "--max-runs": 1, "-r": 1, "--runs": 1, "--env": 1,
		"--shell": 1, "--style": 1, "--metrics": 1, "--export-asciidoc": 1, "--export-csv": 1, "--export-json": 1,
		"--export-markdown": 1, "--export-orgmode": 1, "--output": 1, "--input": 1, "-n": 1, "--command-name": 1,
		"-D": 1, "--parameter-step-size": 1, "-P": 3, "--parameter-scan": 3, "-L": 2, "--parameter-list": 2,
	}
	commands := []string{"-s", "--setup", "-p", "--prepare", "-C", "--conclude", "-c", "--cleanup"}

	var code []field

	for i := 0; i < len(args); i++ {
		a := args[i].s

		switch {
		case slices.Contains(commands, a) && i+1 < len(args):
			i++
			code = append(code, args[i])
		case takes[a] > 0:
			i += takes[a]
		case strings.HasPrefix(a, "-"):
			if name, value, ok := strings.Cut(a, "="); ok && slices.Contains(commands, name) {
				code = append(code, field{s: value})
			}
		default:
			code = append(code, args[i])
		}
	}

	return shellLines(cmd, code)
}

// shellLines is a command that runs each of code as its own line of sh.
func shellLines(cmd *command, code []field) *command {
	lines := make([]string, len(code))
	for i, f := range code {
		lines[i] = f.s
	}

	return cmd.with([]field{{s: "sh"}, {s: "-c"}, {s: strings.Join(lines, "\n")}})
}

// watchexecCommand returns the command watchexec runs, through a shell by
// default: the words after --, or after its options (watchexec(1)).
func watchexecCommand(cmd *command, args []field) *command {
	if i := slices.IndexFunc(args, func(a field) bool { return a.s == "--" }); i >= 0 {
		return shellText(cmd, args[i+1:])
	}

	_, _, rest := leading(args, optSpec{short: "dEosefjiwWF", long: []string{
		"--debounce", "--env", "--on-busy-update", "--signal", "--exts", "--filter", "--filter-prog", "--ignore",
		"--watch", "--watch-non-recursive", "--watch-file", "--completions", "--delay-run", "--socket", "--shell",
		"--stop-signal", "--stop-timeout", "--timeout", "--workdir", "--wrap-process", "--emit-events-to",
		"--initial-events", "--map-signal", "--filter-file", "--fs-events", "--ignore-file", "--project-origin", "--color",
	}}, false)

	return shellText(cmd, rest)
}

// packageRunner sees through a package manager that runs a program:
// npm exec, pnpm dlx, yarn workspace <name> <command>, uv tool run, bundle
// exec, and a bin given as the command, such as pnpm prisma.
func packageRunner(name string, cmd *command) *command {
	spec := optSpec{short: "CF", long: []string{"--workspace", "--dir", "--filter", "--prefix", "--cwd"}}
	if name != "pnpm" {
		// pnpm -w is --workspace-root, which takes no value.
		spec.short += "w"
	}

	_, _, rest := leading(cmd.args[1:], spec, false)
	if len(rest) == 0 {
		return nil
	}

	sub := rest[0].s
	bin := optSpec{short: "pc", long: []string{"--package", "--call", "--from", "--with"}}

	switch {
	case slices.Contains(runnerVerbs[name], sub):
		return runnerBin(cmd, rest[1:], bin)
	case name == "uv" && sub == "tool" && len(rest) > 1 && rest[1].s == "run":
		return runnerBin(cmd, rest[2:], bin)
	case name == "yarn" && sub == "workspace" && len(rest) > 2:
		return cmd.with(append([]field{cmd.args[0]}, rest[2:]...))
	case (name == "yarn" || name == "bun") && sub == "run" && len(rest) > 1:
		return cmd.with(append([]field{cmd.args[0]}, rest[1:]...))
	case (name == "pnpm" || name == "yarn" || name == "bun") && !slices.Contains(pmCommands, sub):
		return cmd.with(rest)
	}

	return nil
}

// secretsRunner sees through programs that load secrets or tools and then
// run the command after --, such as doppler run -- cmd, or the shell text
// of --command.
func secretsRunner(cmd *command, args []field) *command {
	if i := slices.IndexFunc(args, func(a field) bool { return a.s == "--" }); i >= 0 {
		return cmd.with(args[i+1:])
	}

	for i, a := range args {
		if a.s == "--command" && i+1 < len(args) {
			return cmd.with([]field{{s: "sh"}, {s: "-c"}, args[i+1]})
		}
	}

	return nil
}

// nixCommand returns what nix develop -c, nix shell --command, or
// nix-shell --run runs.
func nixCommand(name string, cmd *command, args []field) *command {
	for i, a := range args[:max(len(args)-1, 0)] {
		switch {
		case name == "nix" && (a.s == "-c" || a.s == "--command"):
			return cmd.with(args[i+1:])
		case name == "nix-shell" && (a.s == "--run" || a.s == "--command"):
			return cmd.with([]field{{s: "sh"}, {s: "-c"}, args[i+1]})
		}
	}

	return nil
}

// tmuxKey matches a tmux key name, such as Enter or C-c, that send-keys
// presses rather than types.
var tmuxKey = regexp.MustCompile(`^(Enter|KPEnter|Escape|Tab|Space|BSpace|[CMS]-.+)$`)

// tmuxCommand returns the shell command a tmux command starts, or the text
// send-keys types into a shell.
func tmuxCommand(cmd *command, args []field) *command {
	_, _, rest := leading(args, optSpec{short: "LSf"}, false)
	if len(rest) == 0 {
		return nil
	}

	sub := rest[0].s
	spec := optSpec{short: "ceFfnstxyNl"}

	switch sub {
	case "run-shell", "run":
		spec = optSpec{short: "cdt"}
	case "send-keys", "send", "new-session", "new", "new-window", "neww", "split-window", "splitw", "respawn-pane",
		"respawnp", "respawn-window", "respawnw", "display-popup", "popup":
	default:
		return nil
	}

	_, _, ops := leading(rest[1:], spec, false)
	if sub == "send-keys" || sub == "send" {
		ops = slices.DeleteFunc(slices.Clone(ops), func(a field) bool { return tmuxKey.MatchString(a.s) })
	}

	if len(ops) == 0 {
		return cmd.with(nil)
	}

	return cmd.with([]field{{s: "sh"}, {s: "-c"}, {s: strings.Join(strs(ops), " ")}})
}

var (
	runnerVerbs = map[string][]string{
		"npm":    {"exec", "x"},
		"pnpm":   {"exec", "dlx"},
		"yarn":   {"exec", "dlx"},
		"bun":    {"x"},
		"uv":     {"run"},
		"poetry": {"run"},
		"pipenv": {"run"},
		"pdm":    {"run"},
		"hatch":  {"run"},
		"bundle": {"exec"},
	}
	pmCommands = []string{
		"add", "audit", "bin", "build", "cache", "ci", "config", "create", "dedupe", "deploy", "dlx", "env", "exec", "fetch",
		"help", "import", "info", "init", "install", "i", "link", "list", "ls", "npm", "outdated", "pack", "patch", "patch-commit",
		"prune", "publish", "rebuild", "remove", "rm", "root", "run", "server", "setup", "store", "test", "t", "unlink", "update",
		"up", "upgrade", "version", "why", "workspace", "workspaces", "x",
	}
)

// runnerBin returns the program a package runner runs: the shell text of
// -c or --call, or its first operand without a version.
func runnerBin(cmd *command, args []field, spec optSpec) *command {
	opts, _, rest := leading(args, spec, false)
	if code, ok := opts.value("-c", "--call"); ok {
		return cmd.with([]field{{s: "sh"}, {s: "-c"}, {s: code}})
	}

	if len(rest) == 0 {
		return cmd.with(nil)
	}

	bin := rest[0].s
	if strings.Contains(bin, "://") {
		return cmd.with(rest)
	}

	if at := strings.LastIndexByte(bin, '@'); at > 0 {
		bin = bin[:at]
	}

	if b, ok := packageBins[bin]; ok {
		bin = b
	}

	rest = slices.Clone(rest)
	rest[0] = field{s: baseName(bin), w: rest[0].w}

	return cmd.with(rest)
}
