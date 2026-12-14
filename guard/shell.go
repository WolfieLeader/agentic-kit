package guard

import (
	"errors"
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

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
	funcs       map[string]function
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
	// aliases holds the texts each alias, or hash -p name, may stand for.
	aliases map[string][]string
	// secretEnv means the shell sourced a secret file, so its environment
	// holds secret values.
	secretEnv bool
	// xtrace and verbose mean the shell prints each command it runs, with
	// its words expanded, or each line it reads (set -x and set -v).
	xtrace, verbose bool
	// piped means what the command prints goes to the next pipeline stage.
	piped bool
	// zsh means the code runs in zsh, which reads ${x:r} and $x[1] its own
	// way and, unlike bash, does not evaluate a value it reads as a number
	// as an expression again.
	zsh bool
	// autocd and fromStdin mean zsh's AUTO_CD is on and the shell reads its
	// script from standard input, where a command that is only a directory
	// name changes to it (zshoptions(1), AUTO_CD).
	autocd, fromStdin bool
	// detached means the state is a subshell, pipeline stage, background
	// job, or child shell, whose writes to files the checker keeps.
	detached bool
}

// function is a shell function a command may call.
type function struct {
	// body is what the function runs, or nil once the command removed it.
	body *syntax.Stmt
	// certain means a call by name in this shell runs body: the function was
	// declared on every path to here in this shell, not in a parent shell.
	certain bool
}

// fork copies s for a subshell, whose writes to files outlive it.
func (s *state) fork() *state {
	sub := s.clone()
	sub.detached = true

	return sub
}

func (c *checker) start() *state {
	return &state{
		cwd:     c.cwd,
		vars:    map[string]string{},
		funcs:   map[string]function{},
		files:   map[string]stream{},
		heads:   map[string]string{},
		born:    map[string]bool{},
		aliases: map[string][]string{},
		zsh:     !c.startup.bash(),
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
		xtrace:      s.xtrace,
		verbose:     s.verbose,
		piped:       s.piped,
		zsh:         s.zsh,
		autocd:      s.autocd,
		fromStdin:   s.fromStdin,
		detached:    s.detached,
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
	out.xtrace = a.xtrace || b.xtrace
	out.verbose = a.verbose || b.verbose
	out.autocd = a.autocd || b.autocd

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

	joinFuncs(out.funcs, a.funcs, b.funcs)
	joinAliases(out.aliases, b.aliases)

	return out
}

// joinAliases adds b's aliases to out: an alias set on either path may
// stand for any of its texts.
func joinAliases(out, b map[string][]string) {
	for k, v := range b {
		for _, t := range v {
			if !slices.Contains(out[k], t) {
				out[k] = append(slices.Clone(out[k]), t)
			}
		}
	}
}

// joinFuncs keeps a function declared on either path, uncertain unless
// both paths declared the same one; a call checks every body it may run.
func joinFuncs(out, a, b map[string]function) {
	for k, bv := range b {
		av, ok := a[k]

		switch {
		case !ok:
			out[k] = function{body: bv.body}
		case av.body != bv.body:
			out[k] = function{body: either(av.body, bv.body)}
		case av.certain != bv.certain:
			out[k] = function{body: av.body}
		}
	}

	for k, av := range a {
		if _, ok := b[k]; !ok {
			out[k] = function{body: av.body}
		}
	}
}

// either is a statement that runs a or b, so checking it checks both.
func either(a, b *syntax.Stmt) *syntax.Stmt {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}

	return &syntax.Stmt{Cmd: &syntax.IfClause{Then: []*syntax.Stmt{a}, Else: &syntax.IfClause{Then: []*syntax.Stmt{b}}}}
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
		st = st.fork()
	}

	if call, ok := s.Cmd.(*syntax.CallExpr); ok {
		_, err := c.call(call, s.Redirs, st)

		return err
	}

	if err := c.redirects(s.Redirs, st); err != nil {
		return err
	}

	if err := c.hookRedirects(s.Redirs, st, nil); err != nil {
		return err
	}

	if in := c.stdinOf(s.Redirs, st); in != st.stdin {
		saved := st.stdin
		st.stdin = in

		defer func() { st.stdin = saved }()
	}

	if err := c.compound(s.Cmd, st); err != nil {
		return err
	}

	return c.failed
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
		return c.declare(x, st)
	case *syntax.TimeClause:
		if x.Stmt == nil {
			return nil
		}

		return c.stmt(x.Stmt, st)
	case *syntax.CoprocClause:
		return c.stmt(x.Stmt, st.fork())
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

	return c.stmts(stmts, st.fork())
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
		sub := st.fork()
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

	if d, ok := s.Cmd.(*syntax.DeclClause); ok && st.secretEnv && declPrints(d) {
		return &stream{text: unresolved}, nil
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
// the arguments it gets. A zsh anonymous function runs at once, and a
// function the shell calls by itself, such as a trap or a hook, is checked
// where it is declared.
func (c *checker) declare(x *syntax.FuncDecl, st *state) error {
	names := x.Names
	if x.Name != nil {
		names = append(names, x.Name)
	}

	if len(names) == 0 {
		if err := c.nested(x, st); err != nil {
			return err
		}

		return c.callFunction("", x.Body, c.fields(x.Args, st), true, st)
	}

	for _, n := range names {
		st.funcs[n.Value] = function{body: x.Body, certain: true}
		c.grepChanged = c.grepChanged || n.Value == "grep"

		if hookFunction(n.Value) {
			if err := c.callFunction(n.Value, x.Body, nil, false, st.clone()); err != nil {
				return err
			}
		}
	}

	return nil
}

// hookFunction reports whether the shell calls a function of this name by
// itself: zsh's special functions, such as TRAPEXIT, chpwd, and zshexit
// (https://zsh.sourceforge.io/Doc/Release/Functions.html#Special-Functions),
// and bash's command_not_found_handle
// (https://www.gnu.org/software/bash/manual/bash.html#Command-Search-and-Execution).
func hookFunction(name string) bool {
	switch name {
	case "chpwd", "periodic", "precmd", "preexec", "zshaddhistory", "zshexit", "zsh_directory_name",
		"command_not_found_handler", "command_not_found_handle":
		return true
	}

	return strings.HasPrefix(name, "TRAP")
}

// maxCalls bounds how deep a function may call itself.
const maxCalls = 8

// callFunction checks a function's body as a call with args runs it. known
// is false for a function the shell calls by itself, with arguments the
// guard cannot see.
func (c *checker) callFunction(name string, body *syntax.Stmt, args []field, known bool, st *state) error {
	if body == nil {
		return nil
	}

	if c.calls[name] >= maxCalls {
		return deny(famParse, "the function %s calls itself more than %d levels deep, past what the guard checks", name, maxCalls)
	}

	c.calls[name]++
	defer func() { c.calls[name]-- }()

	saved, savedKnown := st.params, st.paramsKnown
	st.params, st.paramsKnown = strs(args), known

	defer func() { st.params, st.paramsKnown = saved, savedKnown }()

	return c.stmt(body, st)
}

func (c *checker) decl(x *syntax.DeclClause, st *state) error {
	if err := c.nested(x, st); err != nil {
		return err
	}

	if st.secretEnv && !st.piped && declPrints(x) {
		return deny(famSecrets, "%s prints values loaded from a secret file"+printSecretInstead, x.Variant.Value)
	}

	if err := c.nameRef(x); err != nil {
		return err
	}

	if err := c.declSubscripts(x, st); err != nil {
		return err
	}

	if err := c.assign(x.Assigns, st); err != nil {
		return err
	}

	return c.assign(x.Args, st)
}

// declPrints reports whether a declaration prints variables and their
// values: with no names it lists them all, -p prints the names given, and
// zsh's typeset and declare print each name given without a value or an
// option, and with -m each name that matches a pattern (zshbuiltins(1),
// typeset). -f and -F list functions instead.
func declPrints(x *syntax.DeclClause) bool {
	var b strings.Builder

	names, bare := 0, true

	for _, a := range x.Args {
		if a.Name == nil && a.Value != nil && strings.HasPrefix(a.Value.Lit(), "-") {
			b.WriteString(a.Value.Lit()[1:])

			continue
		}

		names++
		bare = bare && a.Naked
	}

	opts := b.String()

	switch {
	case strings.Contains(opts, "p"):
		return true
	case strings.ContainsAny(opts, "fF"):
		return false
	case names == 0:
		return true
	case x.Variant.Value == "declare" || x.Variant.Value == "typeset":
		return strings.Contains(opts, "m") || opts == "" && bare
	}

	return false
}

// nameRef refuses typeset -n and declare -n that make a name refer to the
// shell's function, alias, or hook tables, which an assignment to the name
// then changes.
func (c *checker) nameRef(x *syntax.DeclClause) error {
	ref := slices.ContainsFunc(x.Args, func(a *syntax.Assign) bool {
		return a.Name == nil && a.Value != nil && strings.HasPrefix(a.Value.Lit(), "-") && strings.Contains(a.Value.Lit(), "n")
	})

	for _, a := range x.Args {
		if ref && a.Name != nil && a.Value != nil {
			if err := tableVar(a.Value.Lit()); err != nil {
				return err
			}
		}
	}

	return nil
}

// declSubscripts checks the words of declare that bash expands array
// subscripts in: each value under declare -i, which it evaluates as
// arithmetic as (( )) does, and a name built at run time, as in
// declare "$n"=1.
func (c *checker) declSubscripts(x *syntax.DeclClause, st *state) error {
	integer := slices.ContainsFunc(x.Args, func(a *syntax.Assign) bool {
		return a.Name == nil && a.Value != nil && strings.HasPrefix(a.Value.Lit(), "-") && strings.Contains(a.Value.Lit(), "i")
	})

	for _, a := range x.Args {
		var err error

		switch {
		case integer && a.Name != nil && a.Value != nil:
			err = c.arithmText(c.literal(a.Value, st), st)
		case a.Name == nil && a.Value != nil && a.Value.Lit() == "":
			err = c.arithmValue(wordText(field{w: a.Value}), c.literal(a.Value, st), st)
		}

		if err != nil {
			return err
		}
	}

	return nil
}

// assign applies shell variable assignments to st.
func (c *checker) assign(list []*syntax.Assign, st *state) error {
	for _, a := range list {
		if a.Name == nil {
			continue
		}

		value := c.literal(a.Value, st)
		if err := c.setVar(a.Name.Value, value, st.cwd, st); err != nil {
			return err
		}

		switch {
		case a.Naked:
		case a.Array != nil || a.Index != nil || a.Append:
			st.vars[a.Name.Value] = unresolved
		default:
			st.vars[a.Name.Value] = value
		}
	}

	return nil
}

// tableVars are the zsh and bash arrays whose elements are the shell's
// functions, aliases, and hashed commands; hookArrays name functions zsh
// calls by itself.
var (
	tableVars = []string{
		"functions", "functions_source", "dis_functions", "aliases", "galiases", "saliases", "dis_aliases",
		"dis_galiases", "dis_saliases", "commands", "BASH_ALIASES", "BASH_CMDS",
	}
	hookArrays = []string{
		"chpwd_functions", "periodic_functions", "precmd_functions", "preexec_functions", "zshaddhistory_functions",
		"zshexit_functions", "zsh_directory_name_functions",
	}
)

// tableVar refuses a variable, or an element of one, whose value is one of
// the shell's functions, aliases, or hooks.
func tableVar(name string) error {
	name, _, _ = strings.Cut(name, "[")

	switch {
	case slices.Contains(tableVars, name):
		return deny(famParse, "assigning %s changes the shell's functions or aliases; define them with name() { … } or alias", name)
	case slices.Contains(hookArrays, name):
		return deny(famParse, "assigning %s makes zsh call functions by itself; call them by name", name)
	}

	return nil
}

// prompts are the variables an interactive shell expands, running their
// $( ), before it reads each line or traces a command: bash's PS0 to PS4
// (bash(1), PROMPTING) and zsh's prompts (zshparam(1)).
var prompts = []string{"PS0", "PS1", "PS2", "PS3", "PS4", "PROMPT", "PROMPT2", "PROMPT3", "PROMPT4", "RPROMPT", "RPROMPT2", "RPS1", "RPS2", "SPROMPT"}

// setVar checks one variable assignment: the git and editor variables that
// run commands, the arrays that define functions and aliases, a value that
// bash runs when it reads it as arithmetic, a prompt that runs commands,
// and PROMPT_COMMAND, which an interactive bash runs before each prompt.
func (c *checker) setVar(name, value, dir string, st *state) error {
	if err := c.envVar(name, value, dir, st); err != nil {
		return err
	}

	if err := tableVar(name); err != nil {
		return err
	}

	switch {
	case name == "PROMPT_COMMAND":
		return c.nestedScript("bash", value, nil, &command{dir: dir}, st, shellMode{child: true})
	case slices.Contains(prompts, name) && (strings.Contains(value, "$(") || strings.Contains(value, "`")):
		return c.storedCode(value, st)
	}

	return c.subscripts(value, st)
}

// subscriptCode matches an array subscript that holds a command
// substitution, as in a[$(cmd)]. Bash runs it when it reads the text as an
// arithmetic expression, as in (( x )), $(( x )), [[ $x -eq 0 ]], or
// declare -i, or as a variable name, as in ${!x}, read, or declare.
var subscriptCode = regexp.MustCompile("[A-Za-z_][A-Za-z0-9_]*\\[[^\\]]*(\\$\\(|`)")

// subscripts checks the command substitutions in text that bash would read
// as an arithmetic expression or a variable name.
func (c *checker) subscripts(text string, st *state) error {
	if !subscriptCode.MatchString(text) {
		return nil
	}

	return c.storedCode(text, st)
}

// storedCode checks the command substitutions in text that the shell expands
// later, such as a value it reads as arithmetic or a PS4 prompt.
func (c *checker) storedCode(text string, st *state) error {
	w, err := syntax.NewParser().Document(strings.NewReader(text))
	if err != nil {
		return deny(famParse, "cannot read the command in %s, which the shell runs when it expands it", text)
	}

	return c.nested(w, st)
}

// nested checks the commands inside the command and process substitutions
// of node. They run in subshells, so they see st but cannot change it. It
// also checks the values bash reads as arithmetic, whose array subscripts
// may run commands.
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
		case *syntax.ArithmExp:
			err = c.arithm(x.X, st)
		case *syntax.ArithmCmd:
			err = c.arithm(x.X, st)
		case *syntax.LetClause:
			for _, e := range x.Exprs {
				if err == nil {
					err = c.arithm(e, st)
				}
			}
		case *syntax.CStyleLoop:
			err = errors.Join(c.arithm(x.Init, st), c.arithm(x.Cond, st), c.arithm(x.Post, st))
		case *syntax.Assign:
			err = c.arithm(x.Index, st)
		case *syntax.ParamExp:
			err = errors.Join(tableExpansion(x), zshParam(x, st), c.paramArithm(x, st))
		case *syntax.Word:
			err = zshSubscript(x.Parts, st)
		case *syntax.DblQuoted:
			err = zshSubscript(x.Parts, st)
		case *syntax.BinaryTest:
			if slices.Contains(arithmTests, x.Op) {
				err = errors.Join(c.testArithm(x.X, st), c.testArithm(x.Y, st))
			}
		}

		return err == nil
	})

	return err
}

// zshParam refuses, in zsh code, a parameter expansion that zsh reads
// otherwise than bash, which the guard expands with: ${x:r} applies the
// modifier r where bash takes a substring from offset r, and ${x[1,4]}
// takes characters 1 to 4 of a string where bash takes an element of an
// array (zshexpn(1), Modifiers and Subscripts). ${x[@]} and ${x[*]} mean the
// same in both.
func zshParam(x *syntax.ParamExp, st *state) error {
	if !st.zsh || x.Param == nil {
		return nil
	}

	if x.Slice != nil {
		if w, ok := x.Slice.Offset.(*syntax.Word); ok && strings.IndexFunc(w.Lit(), unicode.IsLetter) == 0 {
			return deny(famParse, "zsh reads ${%s:%s} as a modifier, which the guard does not evaluate; write the word out instead", x.Param.Value, w.Lit())
		}
	}

	if x.Index != nil {
		if w, ok := x.Index.(*syntax.Word); !ok || (w.Lit() != "@" && w.Lit() != "*") {
			return deny(famParse, "zsh reads the subscript of %s its own way, which the guard does not evaluate; write the value out instead", x.Param.Value)
		}
	}

	return nil
}

// zshSubscript refuses, in zsh code, a $x followed by [ in the same word,
// which zsh reads as a subscript of x and bash as text.
func zshSubscript(parts []syntax.WordPart, st *state) error {
	if !st.zsh {
		return nil
	}

	for i, p := range parts[:max(len(parts)-1, 0)] {
		pe, ok := p.(*syntax.ParamExp)
		if lit, isLit := parts[i+1].(*syntax.Lit); ok && pe.Short && isLit && strings.HasPrefix(lit.Value, "[") {
			return deny(famParse, "zsh reads $%s%s as a subscript of %s, which the guard does not evaluate; write the value out instead", pe.Param.Value, lit.Value, pe.Param.Value)
		}
	}

	return nil
}

// tableExpansion refuses ${functions[f]:=…} and its kin, which assign to
// the shell's function, alias, or hook tables while they expand.
func tableExpansion(x *syntax.ParamExp) error {
	if x.Param == nil || x.Exp == nil || (x.Exp.Op != syntax.AssignUnset && x.Exp.Op != syntax.AssignUnsetOrNull) {
		return nil
	}

	return tableVar(x.Param.Value)
}

// arithmTests are the [[ ]] operators whose operands bash evaluates as
// arithmetic.
var arithmTests = []syntax.BinTestOperator{
	syntax.TsEql, syntax.TsNeq, syntax.TsLeq, syntax.TsGeq, syntax.TsLss, syntax.TsGtr,
}

// testArithm checks an operand of a [[ ]] arithmetic comparison.
func (c *checker) testArithm(x syntax.TestExpr, st *state) error {
	if w, ok := x.(*syntax.Word); ok {
		return c.arithm(w, st)
	}

	return nil
}

// paramArithm checks the arithmetic in a parameter expansion: its index,
// its slice offsets, and the name an indirect ${!x} reads.
func (c *checker) paramArithm(x *syntax.ParamExp, st *state) error {
	var errs []error

	if x.Index != nil {
		errs = append(errs, c.arithm(x.Index, st))
	}

	if x.Slice != nil {
		errs = append(errs, c.arithm(x.Slice.Offset, st), c.arithm(x.Slice.Length, st))
	}

	if x.Excl && x.Param != nil && x.Index == nil && x.Names == 0 {
		if v, ok := st.vars[x.Param.Value]; ok {
			errs = append(errs, c.arithmValue("${!"+x.Param.Value+"}", v, st))
		}
	}

	return errors.Join(errs...)
}

// arithm checks the operands of an arithmetic expression: bash reads the
// value of each variable, and the text each word expands to, as arithmetic
// again, so a value such as a[$(cmd)] runs cmd. The name a plain = assigns
// is not read.
func (c *checker) arithm(expr syntax.ArithmExpr, st *state) error {
	var err error

	var visit func(syntax.ArithmExpr)

	visit = func(e syntax.ArithmExpr) {
		switch x := e.(type) {
		case *syntax.BinaryArithm:
			if w, ok := x.X.(*syntax.Word); !ok || x.Op != syntax.Assgn || !syntax.ValidName(w.Lit()) {
				visit(x.X)
			}

			visit(x.Y)
		case *syntax.UnaryArithm:
			visit(x.X)
		case *syntax.ParenArithm:
			visit(x.X)
		case *syntax.Word:
			text := c.literal(x, st)
			if name := x.Lit(); syntax.ValidName(name) {
				text = c.numberValue(name, st)
			}

			err = errors.Join(err, c.arithmValue(wordText(field{w: x}), text, st))
		}
	}

	if expr != nil {
		visit(expr)
	}

	return err
}

// numberValue is the text the shell reads for a variable used as a number:
// its value, followed through values that name other variables, as bash
// does. A variable this command did not set reads as "", which the guard
// trusts: it comes from the environment the command starts in.
func (c *checker) numberValue(name string, st *state) string {
	text := st.vars[name]

	for range maxDepth {
		next, ok := st.vars[text]
		if !syntax.ValidName(text) || !ok {
			break
		}

		text = next
	}

	return text
}

// arithmValue checks text that the shell reads as a number or a variable
// name. Bash evaluates it as an expression, where an array subscript runs
// $( ) (bash(1), ARITHMETIC EVALUATION), so text the guard cannot read is
// refused in bash code; zsh reads it as a number only.
func (c *checker) arithmValue(what, text string, st *state) error {
	if isUnresolved(text) && !st.zsh {
		return deny(famParse, "bash evaluates the value of %s as arithmetic, where an array subscript runs $( ), and the guard cannot read that value; compare it as text with [[ $x == … ]], or run the command in zsh", what)
	}

	return c.subscripts(text, st)
}

// arithmText checks text the shell evaluates as an arithmetic expression,
// such as an operand of let or a value under declare -i.
func (c *checker) arithmText(text string, st *state) error {
	if isUnresolved(text) {
		return c.arithmValue(text, text, st)
	}

	expr, err := syntax.NewParser().Arithmetic(strings.NewReader(text))
	if err != nil {
		return c.subscripts(text, st)
	}

	return errors.Join(c.subscripts(text, st), c.arithm(expr, st))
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
			c.expandFailed(w, err, st, func(cfg *expand.Config, w *syntax.Word) error {
				_, err := expand.Fields(cfg, w)

				return err
			})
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
		c.expandFailed(w, err, st, func(cfg *expand.Config, w *syntax.Word) error {
			_, err := expand.Literal(cfg, w)

			return err
		})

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
		c.expandFailed(w, err, st, func(cfg *expand.Config, w *syntax.Word) error {
			_, err := expand.Document(cfg, w)

			return err
		})

		return unresolved
	}

	return s
}

// expandFailed records a word the guard cannot expand even with every
// value it cannot read set to 1, such as zsh's ${:-x}, which mvdan.cc/sh
// does not support (expand/param.go unsupportedParam, v3.15.0). The shell
// expands it to text the guard cannot see, so the command is blocked. A
// word that fails only for a value it cannot read, as $((n + 1)) does,
// stays unreadable.
func (c *checker) expandFailed(w *syntax.Word, err error, st *state, again func(*expand.Config, *syntax.Word) error) {
	if c.failed != nil {
		return
	}

	// A glob is left as written, as the guard leaves every glob, so an
	// extended glob such as !(x) is not a failure.
	cfg := c.config(st)
	cfg.Env = shellEnv{c: c, st: st, ones: true}
	cfg.ExtGlob = true
	cfg.CmdSubst = func(out io.Writer, _ *syntax.CmdSubst) error {
		_, werr := io.WriteString(out, "1")

		return werr
	}

	if again(cfg, w) != nil {
		c.failed = deny(famParse, "cannot expand %s: %v", wordText(field{w: w}), err)
	}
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
// variable reads as unresolved, or as 1 with ones set.
type shellEnv struct {
	c    *checker
	st   *state
	ones bool
}

func strVar(s string) expand.Variable {
	return expand.Variable{Set: true, Exported: true, Kind: expand.String, Str: s}
}

func (e shellEnv) Get(name string) expand.Variable {
	v := e.get(name)
	if !e.ones {
		return v
	}

	if v.Kind == expand.Indexed && slices.ContainsFunc(v.List, isUnresolved) || isUnresolved(v.Str) {
		return strVar("1")
	}

	return v
}

func (e shellEnv) get(name string) expand.Variable {
	if v, ok := e.st.vars[name]; ok {
		return strVar(v)
	}

	if v, ok := e.special(name); ok {
		return v
	}

	return strVar(unresolved)
}

// Set records a value an expansion assigns, as $((i += 1)) and
// ${x:=default} do.
func (e shellEnv) Set(name string, vr expand.Variable) error {
	if e.ones {
		return nil
	}

	switch {
	case !vr.IsSet():
		e.st.vars[name] = ""
	case vr.Kind == expand.String:
		e.st.vars[name] = vr.Str
	default:
		e.st.vars[name] = unresolved
	}

	return nil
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

		return expand.Variable{Set: true, Kind: expand.Indexed, List: []string{unresolved}}, true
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

	// The substitution runs in a subshell: what its words assign stays there.
	st = st.fork()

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
