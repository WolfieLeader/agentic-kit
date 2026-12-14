package guard

import (
	"bytes"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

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

		c.recordWrites(redirs, st, &stream{known: true})

		return &stream{known: true}, nil
	}

	env, err := c.prefixEnv(x.Assigns, st)
	if err != nil {
		return nil, err
	}

	cmd := &command{args: c.fields(x.Args, st), env: env, dir: st.cwd, stdin: c.stdinOf(redirs, st)}

	out, err := c.run(cmd, st)
	if err != nil {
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
		if err := c.envVar(a.Name.Value, value, st.cwd); err != nil {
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

		st.files[p] = written
	}
}

// readStream returns the contents of a file: what this command wrote to it
// earlier, or what is on disk.
func (c *checker) readStream(p string, st *state) stream {
	if p == "" {
		return stream{}
	}

	if s, ok := st.files[p]; ok {
		return s
	}

	text, ok := readSmall(p)
	if !ok {
		return stream{}
	}

	return stream{text: text, known: true}
}

const maxRead = 1 << 20

// readSmall reads a file of at most maxRead bytes.
func readSmall(p string) (string, bool) {
	f, err := os.Open(filepath.Clean(p))
	if err != nil {
		return "", false
	}

	defer func() {
		if cerr := f.Close(); cerr != nil {
			return
		}
	}()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, io.LimitReader(f, maxRead+1)); err != nil || buf.Len() > maxRead {
		return "", false
	}

	return buf.String(), true
}

const maxWrappers = 16

// run sees through wrapper programs such as env, sudo, and xargs, then
// checks the program they run.
func (c *checker) run(cmd *command, st *state) (*stream, error) {
	for range maxWrappers {
		if len(cmd.args) == 0 {
			return &stream{remote: cmd.stdin != nil && cmd.stdin.remote}, nil
		}

		name, err := c.program(cmd)
		if err != nil {
			return nil, err
		}

		if st.secretEnv && !st.piped && printsEnv(name, cmd) {
			return nil, deny(famSecrets, "%s prints values loaded from a secret file"+printSecretInstead, name)
		}

		if words, ok := st.aliases[name]; ok && !strings.Contains(cmd.args[0].s, "/") {
			cmd = cmd.with(append(slices.Clone(words), cmd.args[1:]...))

			continue
		}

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

// printsEnv reports whether cmd prints the environment, or a variable the
// guard cannot read.
func printsEnv(name string, cmd *command) bool {
	args := cmd.args[1:]

	switch name {
	case "printenv":
		return true
	case "env":
		_, _, rest := leading(args, wrapSpecs["env"], true)

		return len(rest) == 0
	case "set":
		return len(args) == 0
	case "export", "declare", "typeset":
		return len(args) == 0 || len(args) == 1 && args[0].s == "-p"
	case "echo", "printf":
		return slices.ContainsFunc(args, func(a field) bool { return strings.Contains(a.s, unresolved) })
	}

	return false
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
	if body, ok := st.funcs[name]; ok && !strings.Contains(cmd.args[0].s, "/") {
		return &stream{}, c.callFunction(name, body, cmd.args[1:], st)
	}

	if strings.Contains(cmd.args[0].s, "/") {
		if s := c.readStream(absPath(cmd.dir, cmd.args[0].s), st); s.remote {
			return nil, deny(famRemote, "runs %s, which was downloaded from the network", cmd.args[0].s)
		}
	}

	checks := []func(string, *command, *state) error{c.rule, c.secretReads, c.recursiveReads, c.protectedWrites}
	for _, check := range checks {
		if err := check(name, cmd, st); err != nil {
			return nil, err
		}
	}

	c.track(name, cmd, st)

	out := c.predict(cmd, st)

	return &out, nil
}

// rule applies the rules for one program.
func (c *checker) rule(name string, cmd *command, st *state) error {
	if f := programRule(name); f != nil {
		return f(c, cmd, st)
	}

	if isInterpreter(name) {
		return c.interpreter(name, cmd, st)
	}

	return nil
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
	}

	if f := opsRule(name); f != nil {
		return f
	}

	return nil
}

// exportArgs checks the variables export and its kin set when a wrapper
// such as env runs them as programs.
func (c *checker) exportArgs(cmd *command, _ *state) error {
	for _, a := range cmd.args[1:] {
		if name, value, ok := strings.Cut(a.s, "="); ok {
			if err := c.envVar(name, value, cmd.dir); err != nil {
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
	if len(args) == 0 || args[0].s == "-v" {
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
	case "shift", "set":
		st.params, st.paramsKnown = nil, false
	case "alias", "hash":
		trackAlias(cmd, st)
	case "read", "mapfile", "readarray", "getopts", "unset":
		for _, a := range cmd.args[1:] {
			if !strings.HasPrefix(a.s, "-") {
				st.vars[a.s] = unresolved
			}
		}
	case "curl", "wget", "tee":
		trackFiles(name, cmd, st)
	}
}

// trackFiles remembers the files a download or tee wrote.
func trackFiles(name string, cmd *command, st *state) {
	if name != "tee" {
		if out := downloadTarget(name, cmd.args[1:]); out != "" && out != "-" {
			if p := absPath(cmd.dir, out); p != "" {
				st.files[p] = stream{remote: true}
			}
		}

		return
	}

	for _, a := range cmd.args[1:] {
		if p := absPath(cmd.dir, a.s); p != "" && !strings.HasPrefix(a.s, "-") && cmd.stdin != nil {
			st.files[p] = *cmd.stdin
		}
	}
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
// command it stands for.
func trackAlias(cmd *command, st *state) {
	if a := cmd.args[1:]; baseName(cmd.args[0].s) == "hash" {
		if len(a) == 3 && a[0].s == "-p" {
			st.aliases[a[2].s] = []field{a[1]}
		}

		return
	}

	for _, a := range cmd.args[1:] {
		name, value, ok := strings.Cut(a.s, "=")
		if !ok || strings.HasPrefix(name, "-") {
			continue
		}

		var words []field
		for w := range strings.FieldsSeq(value) {
			words = append(words, field{s: w})
		}

		if len(words) > 0 {
			st.aliases[name] = words
		}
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

	if cdpath := st.vars["CDPATH"]; cdpath != "" && !filepath.IsAbs(target) && !strings.HasPrefix(target, ".") {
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
