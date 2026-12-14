package guard

import (
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

// unresolved stands in for text the guard cannot read, such as an unset
// variable or the output of an unknown command. It survives concatenation and
// re-parsing, so any word that holds it is known to be partly unreadable.
const unresolved = "\uE000"

func isUnresolved(s string) bool { return strings.Contains(s, unresolved) }

// stream is what a command writes to standard output, or reads from
// standard input.
type stream struct {
	text   string
	known  bool
	remote bool
}

// state is what the shell knows at one point of the command.
type state struct {
	// cwd is the shell's working directory, or "" when it is unknown.
	cwd  string
	vars map[string]string
	// params are the positional parameters; paramsKnown is false at the top
	// level, where the guard cannot see them.
	params      []string
	paramsKnown bool
	funcs       map[string]*syntax.Stmt
	// files holds what this command wrote to files earlier, by absolute path.
	files map[string]stream
	// heads holds the branch a repository was switched to earlier in this
	// command, by the repository's top directory, including repositories
	// that git clone or git init made in this command.
	heads map[string]string
	// born holds, by repository top, whether its branch has a commit, once
	// this command cloned, initialized, or committed to it.
	born map[string]bool
	// stdin is what the command being checked reads, or nil for none.
	stdin *stream
	// dead means the shell exited on this path.
	dead bool
	// dirs is the pushd stack, newest last.
	dirs []string
	// aliases holds the words each alias, or hash -p name, stands for.
	aliases map[string][]field
	// secretEnv means the shell sourced a secret file, so its environment
	// holds secret values.
	secretEnv bool
	// piped means what the command prints goes to the next pipeline stage.
	piped bool
}

func (c *checker) start() *state {
	return &state{
		cwd:     c.cwd,
		vars:    map[string]string{},
		funcs:   map[string]*syntax.Stmt{},
		files:   map[string]stream{},
		heads:   map[string]string{},
		born:    map[string]bool{},
		aliases: map[string][]field{},
	}
}

func (s *state) clone() *state {
	return &state{
		cwd:         s.cwd,
		vars:        maps.Clone(s.vars),
		params:      s.params,
		paramsKnown: s.paramsKnown,
		funcs:       maps.Clone(s.funcs),
		files:       maps.Clone(s.files),
		heads:       maps.Clone(s.heads),
		born:        maps.Clone(s.born),
		stdin:       s.stdin,
		dead:        s.dead,
		dirs:        slices.Clone(s.dirs),
		aliases:     maps.Clone(s.aliases),
		secretEnv:   s.secretEnv,
		piped:       s.piped,
	}
}

// join returns what is certain after either a or b ran: anything they
// disagree on becomes unknown. A path that exited does not count.
func join(a, b *state) *state {
	switch {
	case a.dead && !b.dead:
		return b.clone()
	case b.dead && !a.dead:
		return a.clone()
	}

	out := a.clone()
	out.secretEnv = a.secretEnv || b.secretEnv

	if a.cwd != b.cwd {
		out.cwd = ""
	}

	if !slices.Equal(a.dirs, b.dirs) {
		out.dirs = nil
	}

	joinStrings(out.vars, a.vars, b.vars)
	joinStrings(out.heads, a.heads, b.heads)

	// A repository that has a commit on either path may have one.
	for k, v := range b.born {
		out.born[k] = out.born[k] || v
	}

	for k, v := range b.files {
		if av, ok := a.files[k]; !ok || av != v {
			out.files[k] = stream{remote: av.remote || v.remote}
		}
	}

	maps.Copy(out.funcs, b.funcs)
	maps.Copy(out.aliases, b.aliases)

	return out
}

func joinStrings(out, a, b map[string]string) {
	for k, v := range b {
		if av, ok := a[k]; !ok || av != v {
			out[k] = unresolved
		}
	}

	for k := range a {
		if _, ok := b[k]; !ok {
			out[k] = unresolved
		}
	}
}

// parse reads src as bash, falling back to zsh.
func parse(src string) (*syntax.File, error) {
	f, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(src), "")
	if err == nil {
		return f, nil
	}

	if zf, zerr := syntax.NewParser(syntax.Variant(syntax.LangZsh)).Parse(strings.NewReader(src), ""); zerr == nil {
		return zf, nil
	}

	return nil, err
}

// script parses src and checks every command in it.
func (c *checker) script(src string, st *state) error {
	if c.depth >= maxDepth {
		return deny(famParse, "commands nest deeper than %d shells", maxDepth)
	}

	f, err := parse(src)
	if err != nil {
		return deny(famParse, "cannot parse the command: %v", err)
	}

	if runsZshCode(f) {
		return deny(famParse, "a zsh glob qualifier or (e) parameter flag runs code the guard cannot check")
	}

	c.depth++
	defer func() { c.depth-- }()

	return c.stmts(f.Stmts, st)
}

func (c *checker) stmts(list []*syntax.Stmt, st *state) error {
	for _, s := range list {
		if err := c.stmt(s, st); err != nil {
			return err
		}
	}

	return nil
}

func (c *checker) stmt(s *syntax.Stmt, st *state) error {
	c.steps++
	if c.steps > maxSteps {
		return deny(famParse, "the command is too large to check")
	}

	if s.Background || s.Coprocess || s.Disown {
		st = st.clone()
	}

	if call, ok := s.Cmd.(*syntax.CallExpr); ok {
		_, err := c.call(call, s.Redirs, st)

		return err
	}

	if err := c.redirects(s.Redirs, st); err != nil {
		return err
	}

	if in := c.stdinOf(s.Redirs, st); in != st.stdin {
		saved := st.stdin
		st.stdin = in

		defer func() { st.stdin = saved }()
	}

	return c.compound(s.Cmd, st)
}

func (c *checker) compound(cmd syntax.Command, st *state) error {
	switch x := cmd.(type) {
	case nil:
		return nil
	case *syntax.Block:
		return c.stmts(x.Stmts, st)
	case *syntax.Subshell:
		return c.subshell(x.Stmts, st)
	case *syntax.BinaryCmd:
		return c.binary(x, st)
	case *syntax.IfClause:
		return c.ifClause(x, st)
	case *syntax.WhileClause:
		return c.loop(x.Cond, x.Do, st)
	case *syntax.ForClause:
		return c.forClause(x, st)
	case *syntax.RepeatClause:
		if err := c.nested(x.Count, st); err != nil {
			return err
		}

		return c.loop(nil, x.Do, st)
	case *syntax.CaseClause:
		return c.caseClause(x, st)
	case *syntax.FuncDecl:
		c.declare(x, st)

		return nil
	case *syntax.TimeClause:
		if x.Stmt == nil {
			return nil
		}

		return c.stmt(x.Stmt, st)
	case *syntax.CoprocClause:
		return c.stmt(x.Stmt, st.clone())
	case *syntax.TryClause:
		if err := c.stmts(x.Try.Stmts, st); err != nil {
			return err
		}

		return c.stmts(x.Always.Stmts, st)
	case *syntax.DeclClause:
		return c.decl(x, st)
	case *syntax.ArithmCmd, *syntax.LetClause, *syntax.TestClause:
		return c.nested(x, st)
	case *syntax.TestDecl:
		return c.stmt(x.Body, st.clone())
	default:
		return deny(famParse, "cannot check a %T", cmd)
	}
}

// subshell checks stmts in a copy of st, as a subshell or substitution runs.
func (c *checker) subshell(stmts []*syntax.Stmt, st *state) error {
	if c.nest >= maxNest {
		return deny(famParse, "commands nest deeper than %d levels", maxNest)
	}

	c.nest++
	defer func() { c.nest-- }()

	return c.stmts(stmts, st.clone())
}

func (c *checker) binary(b *syntax.BinaryCmd, st *state) error {
	if b.Op == syntax.Pipe || b.Op == syntax.PipeAll {
		return c.pipeline(b, st)
	}

	// In a && b && c, c runs only after a and b both ran, so each command
	// sees the state the ones before it left; the chain may stop after any
	// of them, so what follows sees the join.
	cur := st.clone()

	var stops []*state

	parts := chain(b)
	for i, s := range parts {
		if err := c.stmt(s, cur); err != nil {
			return err
		}

		if i < len(parts)-1 && !(b.Op == syntax.AndStmt && constant(s) == "true" || b.Op == syntax.OrStmt && constant(s) == "false") {
			stops = append(stops, cur.clone())
		}
	}

	for _, s := range stops {
		cur = join(cur, s)
	}

	*st = *cur

	return nil
}

// chain flattens a list of commands joined by the same && or || operator.
func chain(b *syntax.BinaryCmd) []*syntax.Stmt {
	x := b.X
	if inner, ok := x.Cmd.(*syntax.BinaryCmd); ok && inner.Op == b.Op && !x.Negated && !x.Background && len(x.Redirs) == 0 {
		return append(chain(inner), b.Y)
	}

	return []*syntax.Stmt{x, b.Y}
}

// constant returns "true" or "false" for a statement that always succeeds
// or always fails, such as true, :, false, or ! true, and "" otherwise.
func constant(s *syntax.Stmt) string {
	call, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(call.Assigns) > 0 || len(call.Args) != 1 || len(s.Redirs) > 0 || s.Background {
		return ""
	}

	result := ""

	switch call.Args[0].Lit() {
	case "true", ":":
		result = "true"
	case "false":
		result = "false"
	default:
		return ""
	}

	if s.Negated {
		return map[string]string{"true": "false", "false": "true"}[result]
	}

	return result
}

func pipeStages(s *syntax.Stmt, out []*syntax.Stmt) []*syntax.Stmt {
	if b, ok := s.Cmd.(*syntax.BinaryCmd); ok && (b.Op == syntax.Pipe || b.Op == syntax.PipeAll) && len(s.Redirs) == 0 {
		return pipeStages(b.Y, pipeStages(b.X, out))
	}

	return append(out, s)
}

// pipeline checks each stage in its own subshell, feeding each stage what
// the one before it writes.
func (c *checker) pipeline(b *syntax.BinaryCmd, st *state) error {
	stages := pipeStages(b.Y, pipeStages(b.X, nil))
	in := st.stdin

	for i, s := range stages {
		sub := st.clone()
		sub.stdin = in
		sub.piped = st.piped || i < len(stages)-1

		out, err := c.stage(s, sub)
		if err != nil {
			return err
		}

		in = out
	}

	return nil
}

func (c *checker) stage(s *syntax.Stmt, st *state) (*stream, error) {
	c.steps++

	if call, ok := s.Cmd.(*syntax.CallExpr); ok && !s.Background {
		return c.call(call, s.Redirs, st)
	}

	if err := c.stmt(s, st); err != nil {
		return nil, err
	}

	return &stream{remote: (st.stdin != nil && st.stdin.remote) || fetches(s)}, nil
}

func (c *checker) ifClause(x *syntax.IfClause, st *state) error {
	if err := c.stmts(x.Cond, st); err != nil {
		return err
	}

	then := st.clone()
	if err := c.stmts(x.Then, then); err != nil {
		return err
	}

	other := st.clone()
	if x.Else != nil {
		if err := c.ifClause(x.Else, other); err != nil {
			return err
		}
	}

	// Both branches are checked; only the one that runs shapes the state.
	cond := ""
	if len(x.Cond) == 1 {
		cond = constant(x.Cond[0])
	}

	switch cond {
	case "true":
		*st = *then
	case "false":
		*st = *other
	default:
		*st = *join(then, other)
	}

	return nil
}

func (c *checker) loop(cond, body []*syntax.Stmt, st *state) error {
	if err := c.stmts(cond, st); err != nil {
		return err
	}

	again := st.clone()
	if err := c.stmts(body, again); err != nil {
		return err
	}

	*st = *join(st, again)

	return nil
}

const maxLoopItems = 32

func (c *checker) forClause(x *syntax.ForClause, st *state) error {
	iter, ok := x.Loop.(*syntax.WordIter)
	if !ok {
		if err := c.nested(x.Loop, st); err != nil {
			return err
		}

		return c.loop(nil, x.Do, st)
	}

	if err := c.nested(iter, st); err != nil {
		return err
	}

	names := iter.Names
	if iter.Name != nil {
		names = append(names, iter.Name)
	}

	items := c.fields(iter.Items, st)
	if len(items) == 0 || len(items) > maxLoopItems || len(names) != 1 {
		items = []field{{s: unresolved}}
	}

	result := st.clone()

	for _, item := range items {
		body := st.clone()
		body.vars[names[0].Value] = item.s

		if err := c.stmts(x.Do, body); err != nil {
			return err
		}

		result = join(result, body)
	}

	*st = *result

	return nil
}

func (c *checker) caseClause(x *syntax.CaseClause, st *state) error {
	if err := c.nested(x.Word, st); err != nil {
		return err
	}

	result := st.clone()

	for _, item := range x.Items {
		for _, p := range item.Patterns {
			if err := c.nested(p, st); err != nil {
				return err
			}
		}

		body := st.clone()
		if err := c.stmts(item.Stmts, body); err != nil {
			return err
		}

		result = join(result, body)
	}

	*st = *result

	return nil
}

// declare records a function. Its body is checked where it is called, with
// the arguments it gets.
func (c *checker) declare(x *syntax.FuncDecl, st *state) {
	names := x.Names
	if x.Name != nil {
		names = append(names, x.Name)
	}

	for _, n := range names {
		st.funcs[n.Value] = x.Body
	}
}

// callFunction checks a function's body as a call with args runs it.
func (c *checker) callFunction(name string, body *syntax.Stmt, args []field, st *state) error {
	if c.active[name] {
		return nil
	}

	c.active[name] = true
	defer delete(c.active, name)

	saved, savedKnown := st.params, st.paramsKnown
	st.params, st.paramsKnown = strs(args), true

	defer func() { st.params, st.paramsKnown = saved, savedKnown }()

	return c.stmt(body, st)
}

func (c *checker) decl(x *syntax.DeclClause, st *state) error {
	if err := c.nested(x, st); err != nil {
		return err
	}

	lists := x.Variant.Value != "local" && !slices.ContainsFunc(x.Args, func(a *syntax.Assign) bool {
		return a.Name != nil || a.Value == nil || a.Value.Lit() != "-p"
	})
	if st.secretEnv && lists && !st.piped {
		return deny(famSecrets, "%s prints values loaded from a secret file"+printSecretInstead, x.Variant.Value)
	}

	if err := c.assign(x.Assigns, st); err != nil {
		return err
	}

	return c.assign(x.Args, st)
}

// assign applies shell variable assignments to st.
func (c *checker) assign(list []*syntax.Assign, st *state) error {
	for _, a := range list {
		if a.Name == nil {
			continue
		}

		if err := c.envVar(a.Name.Value, c.literal(a.Value, st), st.cwd); err != nil {
			return err
		}

		switch {
		case a.Naked:
		case a.Array != nil || a.Index != nil || a.Append:
			st.vars[a.Name.Value] = unresolved
		default:
			st.vars[a.Name.Value] = c.literal(a.Value, st)
		}
	}

	return nil
}

// nested checks the commands inside the command and process substitutions
// of node. They run in subshells, so they see st but cannot change it.
func (c *checker) nested(node syntax.Node, st *state) error {
	if node == nil {
		return nil
	}

	var err error

	syntax.Walk(node, func(n syntax.Node) bool {
		if err != nil {
			return false
		}

		switch x := n.(type) {
		case *syntax.CmdSubst:
			err = c.subshell(x.Stmts, st)

			return false
		case *syntax.ProcSubst:
			err = c.subshell(x.Stmts, st)

			return false
		}

		return true
	})

	return err
}

// field is one argument after expansion, with the word it came from.
type field struct {
	s string
	w *syntax.Word
}

func strs(fs []field) []string {
	out := make([]string, len(fs))
	for i, f := range fs {
		out[i] = f.s
	}

	return out
}

func (c *checker) fields(words []*syntax.Word, st *state) []field {
	cfg := c.config(st)

	var out []field

	for _, w := range words {
		fs, err := expand.Fields(cfg, w)
		if err != nil {
			out = append(out, field{s: unresolved, w: w})

			continue
		}

		for _, f := range fs {
			out = append(out, field{s: f, w: w})
		}
	}

	return out
}

// literal expands w as one string, the way assignments and redirect targets
// expand.
func (c *checker) literal(w *syntax.Word, st *state) string {
	if w == nil {
		return ""
	}

	s, err := expand.Literal(c.config(st), w)
	if err != nil {
		return unresolved
	}

	return s
}

// document expands a here-document body.
func (c *checker) document(w *syntax.Word, st *state) string {
	if w == nil {
		return ""
	}

	s, err := expand.Document(c.config(st), w)
	if err != nil {
		return unresolved
	}

	return s
}

func (c *checker) config(st *state) *expand.Config {
	return &expand.Config{
		Env: shellEnv{c: c, st: st},
		CmdSubst: func(w io.Writer, cs *syntax.CmdSubst) error {
			_, err := io.WriteString(w, c.substText(cs, st))

			return err
		},
		ProcSubst: func(*syntax.ProcSubst) (string, error) { return "/dev/fd/63", nil },
	}
}

// shellEnv gives expansions the variables the guard knows. Any other
// variable reads as unresolved.
type shellEnv struct {
	c  *checker
	st *state
}

func strVar(s string) expand.Variable {
	return expand.Variable{Set: true, Exported: true, Kind: expand.String, Str: s}
}

func (e shellEnv) Get(name string) expand.Variable {
	if v, ok := e.st.vars[name]; ok {
		return strVar(v)
	}

	if v, ok := e.special(name); ok {
		return v
	}

	return strVar(unresolved)
}

func (e shellEnv) special(name string) (expand.Variable, bool) {
	switch name {
	case "IFS":
		return strVar(" \t\n"), true
	case "HOME":
		return strVar(e.c.home), e.c.home != ""
	case "PWD":
		return strVar(e.st.cwd), e.st.cwd != ""
	case "TMPDIR":
		return strVar(e.c.tmp), e.c.tmp != ""
	case "@", "*":
		if e.st.paramsKnown {
			return expand.Variable{Set: true, Kind: expand.Indexed, List: e.st.params}, true
		}
	case "#":
		if e.st.paramsKnown {
			return strVar(strconv.Itoa(len(e.st.params))), true
		}
	}

	if n, err := strconv.Atoi(name); err == nil && n > 0 && e.st.paramsKnown {
		if n <= len(e.st.params) {
			return strVar(e.st.params[n-1]), true
		}

		return strVar(""), true
	}

	return expand.Variable{}, false
}

func (e shellEnv) Each(fn func(string, expand.Variable) bool) {
	for k, v := range e.st.vars {
		if !fn(k, strVar(v)) {
			return
		}
	}
}

// substText is the output of a command substitution the guard can predict,
// such as a here-document fed to cat or the current branch. Any other
// command's output is unresolved.
func (c *checker) substText(cs *syntax.CmdSubst, st *state) string {
	if len(cs.Stmts) != 1 {
		return unresolved
	}

	s := cs.Stmts[0]

	call, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(call.Args) == 0 || len(call.Assigns) > 0 {
		return unresolved
	}

	args := c.fields(call.Args, st)
	if len(args) == 0 {
		return ""
	}

	cmd := &command{args: args, dir: st.cwd, stdin: c.stdinOf(s.Redirs, st)}

	if out := c.predict(cmd, st); out.known && !out.remote {
		return out.text
	}

	return unresolved
}

// fetches reports whether node runs a program that downloads or decodes
// data, such as curl or base64 -d.
func fetches(node syntax.Node) bool {
	found := false

	syntax.Walk(node, func(n syntax.Node) bool {
		if found {
			return false
		}

		if call, ok := n.(*syntax.CallExpr); ok {
			literals := make([]string, 0, len(call.Args))
			for _, w := range call.Args {
				literals = append(literals, w.Lit())
			}

			found = fetchesLiterals(literals)
		}

		return !found
	})

	return found
}

// fetchesLiterals reports whether a command's words run a fetcher or a
// decoder as the program, directly or through wrappers such as sudo. A word
// after an option may be its value, so it is skipped.
func fetchesLiterals(literals []string) bool {
	afterFlag := false

	for i, l := range literals {
		name := baseName(l)

		switch {
		case isFetcher(name):
			return true
		case isDecoderName(name):
			return decodes(name, literals[i+1:])
		case strings.HasPrefix(l, "-"):
			afterFlag = true

			continue
		case afterFlag || isAssignment(l) || strings.Trim(l, "0123456789.smhd") == "":
		case !isWrapper(name):
			return false
		}

		afterFlag = false
	}

	return false
}

// zshQualifier matches a zsh glob qualifier at the end of a word that runs
// code: e followed by a delimiter, or + followed by a function name.
var zshQualifier = regexp.MustCompile(`\([^()]*(e[^\w\s)]|\+[A-Za-z_])[^()]*\)$`)

// runsZshCode reports whether node holds a zsh glob qualifier or a
// parameter expansion flag that runs code. Here-document bodies are text,
// which zsh does not glob.
func runsZshCode(node syntax.Node) bool {
	found := false

	var visit func(syntax.Node) bool

	visit = func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.Redirect:
			if n.Word != nil {
				syntax.Walk(n.Word, visit)
			}

			return false
		case *syntax.Word:
			found = found || zshQualified(n)
		case *syntax.ParamExp:
			found = found || n.Flags != nil && strings.Contains(n.Flags.Value, "e")
		}

		return !found
	}

	syntax.Walk(node, visit)

	return found
}

// zshQualified reports whether a word ends in a glob qualifier that runs
// code, as an unquoted *(e:...:) or file(+fn) does.
func zshQualified(w *syntax.Word) bool {
	if len(w.Parts) == 0 {
		return false
	}

	switch p := w.Parts[len(w.Parts)-1].(type) {
	case *syntax.ExtGlob:
		return zshQualifier.MatchString("(" + p.Pattern.Value + ")")
	case *syntax.Lit:
		return zshQualifier.MatchString(p.Value)
	}

	return false
}
