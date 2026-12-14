package guard

import (
	"path/filepath"
	"slices"
	"strings"
)

// optionCommand is an option whose value is a program, or a shell command,
// that the program it is given to runs.
type optionCommand struct {
	name string
	// program means the value is one program to run, not a command line.
	program bool
}

// commandOptions are, by program, the options that run what their value
// names, and the specs that tell their values from operands:
//   - rg --hostname-bin (rg --help, ripgrep 16.0.0);
//   - GNU tar -I and --use-compress-program, --to-command, -F,
//     --info-script and --new-volume-script, --rsh-command, --rmt-command,
//     and --checkpoint-action=exec= (GNU tar manual, Option Summary), and
//     bsdtar --use-compress-program (tar(1));
//   - rsync -e and --rsh, and --rsync-path, which the remote shell runs
//     (rsync(1));
//   - scp -S and -D (scp(1)), and scp and sftp -o ProxyCommand,
//     LocalCommand, and KnownHostsCommand (ssh_config(5));
//   - zip -TT and --unzip-command (zip(1));
//   - GNU install --strip-program (GNU coreutils manual).
var commandOptions = map[string][]optionCommand{
	"rg":      {{name: "--hostname-bin", program: true}},
	"tar":     {{name: "-I"}, {name: "--use-compress-program"}, {name: "--to-command"}, {name: "-F"}, {name: "--info-script"}, {name: "--new-volume-script"}, {name: "--rsh-command"}, {name: "--rmt-command"}},
	"rsync":   {{name: "-e"}, {name: "--rsh"}, {name: "--rsync-path"}},
	"scp":     {{name: "-S", program: true}, {name: "-D", program: true}},
	"zip":     {{name: "-TT"}, {name: "--unzip-command"}},
	"install": {{name: "--strip-program", program: true}},
}

// optionSpecs are the options that take a value, by program, so values are
// not read as operands or option clusters.
var optionSpecs = map[string]optSpec{
	"rg":  rgValues,
	"tar": tarValues,
	"rsync": {short: "eBTfM", long: []string{
		"--rsh", "--rsync-path", "--backup-dir", "--suffix", "--temp-dir", "--partial-dir", "--log-file", "--log-file-format",
		"--write-batch", "--only-write-batch", "--read-batch", "--filter", "--exclude", "--include", "--exclude-from",
		"--include-from", "--files-from", "--compare-dest", "--copy-dest", "--link-dest", "--chmod", "--chown",
		"--usermap", "--groupmap", "--max-size", "--min-size", "--max-delete", "--bwlimit", "--timeout", "--port",
		"--password-file", "--out-format", "--block-size", "--modify-window", "--iconv", "--remote-option",
	}},
	"scp":     {short: "cDFiJloPSX"},
	"sftp":    {short: "BbcDFiJloPRSs"},
	"zip":     {long: []string{"-TT", "--unzip-command"}, single: true},
	"install": {short: "gmoSt", long: []string{"--group", "--mode", "--owner", "--suffix", "--target-directory", "--strip-program"}},
}

// tarValues are the tar options that take a value: GNU tar's (Option
// Summary) and bsdtar's (tar(1)).
var tarValues = optSpec{short: "bCfFgHIKLNsTVX", long: []string{
	"--file", "--directory", "--files-from", "--exclude", "--exclude-from", "--format", "--use-compress-program",
	"--to-command", "--info-script", "--new-volume-script", "--rsh-command", "--rmt-command", "--index-file",
	"--listed-incremental", "--volno-file", "--checkpoint-action", "--newer", "--after-date", "--newer-mtime",
	"--label", "--owner", "--group", "--mode", "--mtime", "--transform", "--xform", "--strip-components",
	"--blocking-factor", "--record-size", "--tape-length", "--starting-file", "--suffix", "--exclude-tag",
	"--exclude-tag-all", "--exclude-tag-under", "--exclude-vcs-ignores", "--occurrence", "--sparse-version",
}}

// sshCommandKeys are the ssh_config(5) keys whose value is a command ssh
// runs on this machine.
var sshCommandKeys = []string{"proxycommand", "localcommand", "knownhostscommand"}

// optionCommands checks the programs and shell commands a program's
// options run, in the command's own state, so a script the command wrote
// earlier is checked as it runs.
func (c *checker) optionCommands(name string, cmd *command, st *state) error {
	prog := name
	if strings.HasSuffix(name, "tar") {
		prog = "tar"
	}

	args := cmd.args[1:]
	if prog == "tar" {
		args = tarArgs(args)
	}

	a := parseArgs(args, optionSpecs[prog])

	for _, o := range commandOptions[prog] {
		for _, f := range a.values(o.name) {
			if err := c.optionCommand(name+" "+o.name, f.value, o.program, cmd, st); err != nil {
				return err
			}
		}
	}

	if prog == "sed" {
		return c.sedCommands(cmd, st)
	}

	for _, run := range valueCommands(prog, a) {
		if err := c.optionCommand(name+" "+run[0], run[1], false, cmd, st); err != nil {
			return err
		}
	}

	return nil
}

// valueCommands returns the option and the command line of the options
// that hold one in a key=value: tar's --checkpoint-action=exec=, and the
// -o keys of scp and sftp. ssh's own are checked where ssh is seen through.
func valueCommands(prog string, a argv) [][2]string {
	var out [][2]string

	switch prog {
	case "tar":
		for _, f := range a.values("--checkpoint-action") {
			if run, ok := strings.CutPrefix(f.value, "exec="); ok {
				out = append(out, [2]string{"--checkpoint-action", run})
			}
		}
	case "scp", "sftp":
		for _, f := range a.values("-o") {
			key, value := sshOption(f.value)
			if slices.Contains(sshCommandKeys, strings.ToLower(key)) && value != "none" {
				out = append(out, [2]string{"-o " + key, value})
			}
		}
	}

	return out
}

// sshOption splits an ssh -o option into its key and value, which
// whitespace or one = separates (ssh_config(5)).
func sshOption(s string) (string, string) {
	s = strings.TrimSpace(s)

	end := strings.IndexAny(s, " \t=")
	if end < 0 {
		return s, ""
	}

	rest := strings.TrimLeft(s[end:], " \t")
	rest = strings.TrimPrefix(rest, "=")

	return s[:end], strings.TrimSpace(rest)
}

// optionCommand checks what an option runs, as a program or a command line.
func (c *checker) optionCommand(what, value string, program bool, cmd *command, st *state) error {
	if isUnresolved(value) {
		return deny(famParse, "cannot read the command %s runs", what)
	}

	if strings.TrimSpace(value) == "" {
		return nil
	}

	if program {
		value = quoteWord(value)
	}

	sub := st.clone()
	sub.cwd = cmd.dir
	sub.stdin = nil

	return c.script(value, sub)
}

// tarArgs turns tar's traditional first word, a cluster of letters without
// a dash, into options: each letter that takes a value takes the next word,
// in order (GNU tar manual, Old Options).
func tarArgs(args []field) []field {
	if len(args) == 0 || strings.HasPrefix(args[0].s, "-") {
		return args
	}

	out := []field{}
	rest := args[1:]

	for _, r := range args[0].s {
		out = append(out, field{s: "-" + string(r)})
		if strings.ContainsRune(tarValues.short, r) && len(rest) > 0 {
			out = append(out, rest[0])
			rest = rest[1:]
		}
	}

	return append(out, rest...)
}

// sedScript is what a sed script does besides editing text: the files its
// w and W commands and the w flag of s write, the commands its e commands
// run, and whether an e without a command or the e flag of s runs the text
// being edited (GNU sed manual: 3.2 sed commands summary, 3.3 The s
// Command, 3.7 Commands Specific to GNU sed, 3.8 Multiple commands syntax).
type sedScript struct {
	writes    []string
	runs      []string
	runsInput bool
	// unread means the guard could not follow the script to its end.
	unread bool
}

// sedCommands checks the commands a sed script runs with e and the e flag
// of s. --sandbox refuses them.
func (c *checker) sedCommands(cmd *command, st *state) error {
	if slices.ContainsFunc(cmd.args[1:], func(a field) bool { return a.s == "--sandbox" }) {
		return nil
	}

	text, known := c.sedText(cmd, st)
	if !known {
		return deny(famParse, "cannot read the sed script, which may run commands with e")
	}

	sc := parseSed(text)

	switch {
	case sc.unread && strings.ContainsRune(text, 'e'):
		return deny(famParse, "cannot read the sed script, which may run commands with e")
	case sc.runsInput:
		return deny(famParse, "sed e runs the text it edits as a shell command, which the guard cannot read; run the commands yourself")
	}

	for _, r := range sc.runs {
		if err := c.optionCommand("sed e", r, false, cmd, st); err != nil {
			return err
		}
	}

	return nil
}

// sedValues are the sed options that take a value.
var sedValues = optSpec{short: "efl", long: []string{"--expression", "--file", "--line-length"}}

// sedText returns a sed command's script: its -e scripts and -f files
// joined by newlines, as sed joins them, or its first operand.
func (c *checker) sedText(cmd *command, st *state) (string, bool) {
	a := parseArgs(cmd.args[1:], sedValues)

	var parts []string

	for _, f := range a.flags {
		switch f.name {
		case "-e", "--expression":
			parts = append(parts, f.value)
		case "-f", "--file":
			s := c.readStream(absPath(cmd.dir, f.value), st)
			if !s.known {
				return "", false
			}

			parts = append(parts, s.text)
		}
	}

	if len(parts) == 0 && len(a.pos) > 0 {
		parts = []string{a.pos[0].s}
	}

	text := strings.Join(parts, "\n")

	return text, !isUnresolved(text)
}

// parseSed reads a sed script far enough to find what its commands write
// and run.
func parseSed(script string) sedScript {
	var out sedScript

	p := &sedParser{s: script}

	for {
		p.skip(" \t\n;")

		if p.done() {
			return out
		}

		if !p.address() {
			out.unread = true

			return out
		}

		p.skip(" \t")

		if p.done() {
			return out
		}

		if !p.command(&out) {
			out.unread = true

			return out
		}
	}
}

type sedParser struct {
	s string
	i int
}

func (p *sedParser) done() bool { return p.i >= len(p.s) }

func (p *sedParser) skip(set string) {
	for !p.done() && strings.IndexByte(set, p.s[p.i]) >= 0 {
		p.i++
	}
}

// address skips an optional address or range and any !.
func (p *sedParser) address() bool {
	if !p.one() {
		return false
	}

	p.skip(" \t")

	if !p.done() && p.s[p.i] == ',' {
		p.i++
		p.skip(" \t")

		if !p.done() && (p.s[p.i] == '+' || p.s[p.i] == '~') {
			p.i++
		}

		if !p.one() {
			return false
		}
	}

	p.skip(" \t!")

	return true
}

// one skips one address: a line number, first~step, $, or a regex.
func (p *sedParser) one() bool {
	switch {
	case p.done():
	case p.s[p.i] >= '0' && p.s[p.i] <= '9':
		p.skip("0123456789~")
	case p.s[p.i] == '$':
		p.i++
	case p.s[p.i] == '/' || p.s[p.i] == '\\':
		if p.s[p.i] == '\\' {
			p.i++
		}

		if p.done() {
			return false
		}

		delim := p.s[p.i]
		p.i++

		if !p.delimited(delim) {
			return false
		}

		p.skip("IM")
	}

	return true
}

// delimited skips to the unescaped delimiter that ends a regex or
// replacement, and past it.
func (p *sedParser) delimited(delim byte) bool {
	for ; !p.done(); p.i++ {
		switch p.s[p.i] {
		case '\\':
			p.i++
		case delim:
			p.i++

			return true
		}
	}

	return false
}

// rest returns the rest of the line, with lines that end in a backslash
// joined, and moves past it.
func (p *sedParser) rest() string {
	var b strings.Builder

	for ; !p.done() && p.s[p.i] != '\n'; p.i++ {
		if p.s[p.i] == '\\' && p.i+1 < len(p.s) {
			p.i++
		}

		b.WriteByte(p.s[p.i])
	}

	return strings.TrimSpace(b.String())
}

// command reads one command after its address.
func (p *sedParser) command(out *sedScript) bool {
	c := p.s[p.i]
	p.i++

	switch c {
	case '{', '}', '=', 'd', 'D', 'g', 'G', 'h', 'H', 'n', 'N', 'p', 'P', 'x', 'z', 'F':
	case 'l', 'L', 'q', 'Q':
		p.skip(" \t0123456789")
	case '#', 'a', 'i', 'c', 'r', 'R':
		p.rest()
	case ':', 'b', 't', 'T', 'v':
		for !p.done() && p.s[p.i] != ';' && p.s[p.i] != '\n' {
			p.i++
		}
	case 'w', 'W':
		out.writes = append(out.writes, p.rest())
	case 'e':
		if run := p.rest(); run != "" {
			out.runs = append(out.runs, run)
		} else {
			out.runsInput = true
		}
	case 's', 'y':
		return p.substitute(c, out)
	default:
		return false
	}

	return true
}

// substitute reads an s or y command: a delimiter, two delimited parts,
// and for s its flags.
func (p *sedParser) substitute(c byte, out *sedScript) bool {
	if p.done() || p.s[p.i] == '\n' || p.s[p.i] == '\\' {
		return false
	}

	delim := p.s[p.i]
	p.i++

	// The pattern, then the replacement.
	for range 2 {
		if !p.delimited(delim) {
			return false
		}
	}

	if c == 'y' {
		return true
	}

	for !p.done() {
		switch f := p.s[p.i]; {
		case f == 'w':
			p.i++
			out.writes = append(out.writes, p.rest())

			return true
		case f == 'e':
			out.runsInput = true
			p.i++
		case strings.IndexByte("gpiImM0123456789", f) >= 0:
			p.i++
		default:
			return true
		}
	}

	return true
}

// sedBackups lists the backup files sed -i writes when its suffix holds a
// *, which GNU sed replaces with each file's name, so the backup can go to
// another folder; a suffix without one only extends the name (GNU sed
// manual, -i[SUFFIX]).
func sedBackups(args []field, files []string) []string {
	var suffixes []string

	for _, a := range args {
		switch {
		case strings.HasPrefix(a.s, "--in-place="):
			suffixes = append(suffixes, a.s[len("--in-place="):])
		case strings.HasPrefix(a.s, "-") && !strings.HasPrefix(a.s, "--"):
			if i := strings.IndexByte(a.s, 'i'); i > 0 && !strings.ContainsAny(a.s[1:i], "efl") {
				suffixes = append(suffixes, a.s[i+1:])
			}
		}
	}

	var out []string

	for _, sfx := range suffixes {
		if !strings.Contains(sfx, "*") {
			continue
		}

		for _, f := range files {
			name := strings.ReplaceAll(sfx, "*", filepath.Base(f))
			out = append(out, name, filepath.Join(filepath.Dir(f), name))
		}
	}

	return out
}
