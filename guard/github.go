package guard

import (
	"encoding/json/v2"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const aiTools = `claude|anthropic|codex|openai|chatgpt|copilot|gemini|cursor|aider|devin-ai|windsurf|codeium`

var (
	coAuthor = regexp.MustCompile(`(?i)co-authored-by\s*:\s*([^<\n]*)(<[^>\n]*>)?`)
	// aiName matches a co-author name that is an AI tool, with an optional
	// product or model word, such as Claude Code or Claude Opus 4.
	aiName = regexp.MustCompile(`(?i)^(` + aiTools + `|devin ai|github copilot|gpt[-\w.]*)(\s+(code|cli|agent|assistant|ai|opus|sonnet|haiku|fable|mythos|pro|flash|ultra|swe|max|mini|v?\d[\w.]*))*\s*(\[bot\])?$`)
	// aiEmail matches the addresses AI tools commit as.
	aiEmail = regexp.MustCompile(`(?i)^(noreply@anthropic\.com|noreply@openai\.com|cursoragent@cursor\.com|[\w.+-]*(` + aiTools + `)[\w.+-]*(\[bot\])?@users\.noreply\.github\.com)$`)
	// aiGenerated matches a line that starts with "Generated with" and the
	// name of an AI tool.
	aiGenerated = regexp.MustCompile(`(?im)^\W*generated\s+(with|by)\s+\[?(` + aiTools + `)\b[^\n]*`)
	aiAddress   = regexp.MustCompile(`(?i)noreply@anthropic\.com`)
)

// aiCredit returns the text that credits an AI tool, or "": a co-author
// whose name or address is an AI tool's, a "Generated with" line, or
// Anthropic's noreply address. A person named like a tool, such as Claude
// Dupont, is not one.
func aiCredit(text string) string {
	for _, m := range coAuthor.FindAllStringSubmatch(text, -1) {
		name := strings.Trim(m[1], " \t'\".,;")
		if aiName.MatchString(name) || aiEmail.MatchString(strings.Trim(m[2], "<>")) {
			return strings.TrimSpace(m[0])
		}
	}

	if m := aiGenerated.FindString(text); m != "" {
		return strings.TrimSpace(m)
	}

	return aiAddress.FindString(text)
}

// attribution blocks AI attribution in commit, merge, tag, or PR text: in
// the arguments, in the files named by files, or on standard input.
func (c *checker) attribution(kind string, args []field, files []flagArg, dir string, cmd *command, st *state) error {
	for _, a := range args {
		if isUnresolved(a.s) {
			return deny(famAttrib, "cannot read the %s in %s", kind, wordText(a))
		}

		if credit := aiCredit(a.s); credit != "" {
			return deny(famAttrib, "the %s credits an AI tool (%s)", kind, credit)
		}
	}

	for _, f := range files {
		if hit, ok := c.secretArg(dir, f.value); ok && f.value != "-" {
			return deny(famSecrets, "the %s comes from the secret file %s; keep it out of git or ask the user", kind, hit)
		}

		text, ok := c.textFile(f.value, dir, cmd, st)
		if !ok {
			return deny(famAttrib, "cannot read the %s file %s", kind, f.value)
		}

		if credit := aiCredit(text); credit != "" {
			return deny(famAttrib, "the %s in %s credits an AI tool (%s)", kind, f.value, credit)
		}
	}

	return nil
}

// textFile reads a file a command takes text from; "-" is standard input.
func (c *checker) textFile(name, dir string, cmd *command, st *state) (string, bool) {
	if name == "-" {
		if cmd.stdin != nil && cmd.stdin.known {
			return cmd.stdin.text, true
		}

		return "", false
	}

	if isUnresolved(name) {
		return "", false
	}

	s := c.readStream(absPath(dir, name), st)

	return s.text, s.known && !isUnresolved(s.text)
}

// ghText are the gh commands that post text to GitHub.
var ghText = map[string][]string{
	"pr":    {"create", "edit", "comment", "review"},
	"issue": {"create", "edit", "comment"},
}

var ghBlocked = map[string][]string{
	"workflow":  {"run", "enable", "disable"},
	"run":       {"rerun", "delete"},
	"repo":      {"create", "new", "edit", "delete", "archive", "unarchive", "rename", "transfer", "deploy-key"},
	"issue":     {"delete", "transfer"},
	"extension": {"install", "upgrade", "exec"},
	"ext":       {"install", "upgrade", "exec"},
	"ssh-key":   {"add", "delete"},
	"gpg-key":   {"add", "delete"},
	"secret":    {"set", "delete", "remove"},
	"project":   {"delete", "field-delete", "item-delete"},
	"cache":     {"delete"},
	"codespace": {"delete"},
	"cs":        {"delete"},
	"variable":  {"set", "delete", "remove"},
	"release":   {"create", "delete", "edit", "upload", "delete-asset"},
	"alias":     {"set", "import"},
}

// gh applies the GitHub CLI rules.
func (c *checker) gh(cmd *command, st *state) error {
	return c.ghWith(cmd, st, 0)
}

// maxGHAliases bounds the gh aliases one command expands through.
const maxGHAliases = 8

func (c *checker) ghWith(cmd *command, st *state, depth int) error {
	args := cmd.args[1:]
	a := parseArgs(args, optSpec{short: "R", long: []string{"--repo", "--hostname"}})

	group, sub := a.operand(0), a.operand(1)
	if isUnresolved(group) || (group != "api" && isUnresolved(sub)) {
		return deny(famGitHub, "cannot read the gh subcommand in %s", strings.Join(strs(a.pos[:min(2, len(a.pos))]), " "))
	}

	if err := c.ghAlias(a, args, cmd, st, depth); err != nil {
		return err
	}

	rest := ghRest(args, group, sub)

	if slices.Contains(ghBlocked[group], sub) {
		return deny(famGitHub, "gh %s %s changes the repository, its automation, or the account", group, sub)
	}

	// gh runs the browser, editor, and pager its config names (gh help
	// environment; gh config set --help).
	if key := parseArgs(rest, optSpec{short: "h", long: []string{"--host"}}).operand(0); group == "config" && sub == "set" &&
		slices.Contains([]string{"browser", "editor", "pager"}, key) {
		return deny(famGitHub, "gh config set %s saves a command gh runs later, out of the guard's sight; set GH_%s on the command instead", key, strings.ToUpper(key))
	}

	if group == "repo" && sub == "clone" {
		dir := a.operand(3)
		if dir == "" || strings.HasPrefix(dir, "-") {
			dir = strings.TrimSuffix(urlBase(a.operand(2), true), ".git")
		}

		st.newRepo(absPath(cmd.dir, dir), unresolved, true)
	}

	if group == "repo" && sub == "sync" && a.has("--force") {
		return deny(famGitHub, "gh repo sync --force overwrites the destination branch")
	}

	if group == "config" && sub == "get" && strings.Contains(a.operand(2), "token") {
		return deny(famSecrets, "gh config get %s prints the GitHub token; ask the user", a.operand(2))
	}

	switch group {
	case "pr":
		return c.ghPR(sub, rest, cmd, st)
	case "issue":
		return c.ghIssue(sub, rest, cmd, st)
	case "api":
		return c.ghAPI(args[slices.IndexFunc(args, func(f field) bool { return f.s == "api" })+1:], cmd, st)
	case "ruleset":
		if !slices.Contains([]string{"list", "ls", "view", "check", ""}, sub) {
			return deny(famGitHub, "gh ruleset %s changes branch protection", sub)
		}
	case "auth":
		return ghAuth(sub, rest)
	case "gist":
		return c.ghGist(sub, rest, cmd)
	}

	return nil
}

// ghAlias checks the command a gh alias stands for. gh adds each alias in
// its config.yml as a command, unless it would shadow one of gh's own; the
// rules for the command as written run as well (pkg/cmd/root/root.go and
// alias.go at gh v2.107.0). An alias runs its expansion with $1… replaced
// by the arguments, or with them appended, and an expansion that starts
// with ! runs as sh -c <expansion> -- <arguments>.
func (c *checker) ghAlias(a argv, args []field, cmd *command, st *state, depth int) error {
	dir, err := c.ghConfigDir(cmd, st)
	if err != nil || dir == "" {
		return err
	}

	text, found := readSmall(filepath.Join(dir, "config.yml"))
	if !found {
		return nil
	}

	aliases, ok := ghAliases(text)
	if !ok {
		return deny(famGitHub, "cannot read the gh aliases in %s; run the command an alias stands for", filepath.Join(dir, "config.yml"))
	}

	name, rest := ghAliasCall(aliases, a, args)
	if name == "" {
		return nil
	}

	if depth >= maxGHAliases {
		return deny(famGitHub, "gh %s expands through more than %d aliases", name, maxGHAliases)
	}

	expansion := aliases[name]
	if script, shell := strings.CutPrefix(expansion, "!"); shell {
		params := []field{{s: "sh"}}
		if len(rest) > 0 {
			params = append([]field{{s: "--"}}, rest...)
		}

		return c.nestedScript("gh "+name, script, params, cmd, st, shellMode{child: true})
	}

	if ghLingering.MatchString(ghFill(expansion, rest)) {
		// gh stops: the alias needs more arguments than it was given.
		return nil
	}

	words, read := ghExpand(expansion, rest)
	if !read {
		return deny(famGitHub, "cannot read the command the gh alias %s stands for: %s", name, expansion)
	}

	return c.ghWith(cmd.with(slices.Concat([]field{{s: "gh"}}, words)), st, depth+1)
}

// ghAliasCall returns the alias the command's leading words name, the
// longest when names nest, and the arguments after it, or "".
func ghAliasCall(aliases map[string]string, a argv, args []field) (string, []field) {
	name, n := "", 0

	for k := range aliases {
		words, ok := splitCmdline(strings.TrimSpace(k))
		if ok && len(words) > n && len(words) <= len(a.pos) && slices.EqualFunc(words, a.pos[:len(words)], func(x, y field) bool { return x.s == y.s }) {
			name, n = k, len(words)
		}
	}

	for i, seen := 0, 0; i < len(args) && n > 0; i++ {
		if args[i].s == a.pos[seen].s {
			if seen++; seen == n {
				return name, args[i+1:]
			}
		}
	}

	return name, nil
}

// ghLingering matches a $N an alias's arguments did not fill.
var ghLingering = regexp.MustCompile(`\$\d`)

// ghExpand expands a gh alias as gh's expandAlias does, splitting it into
// words with the quotes and backslashes google/shlex reads; a word that
// starts with # starts a comment.
func ghExpand(expansion string, args []field) ([]field, bool) {
	extra := args[ghFilled(expansion, args):]
	expansion = ghFill(expansion, args)

	words, ok := splitCmdline(strings.TrimSpace(expansion))
	if !ok {
		return nil, false
	}

	if i := slices.IndexFunc(words, func(w field) bool { return strings.HasPrefix(w.s, "#") }); i >= 0 {
		if strings.Contains(expansion, "\n") {
			// The comment ends at the line's end; the guard's split
			// does not see lines, so let the caller refuse it.
			return nil, false
		}

		words = words[:i]
	}

	return slices.Concat(words, extra), true
}

// ghFilled returns how many arguments gh puts into $1… before the
// expansion has no $ left; gh appends the rest.
func ghFilled(expansion string, args []field) int {
	for i, a := range args {
		if !strings.Contains(expansion, "$") {
			return i
		}

		expansion = strings.ReplaceAll(expansion, "$"+strconv.Itoa(i+1), a.s)
	}

	return len(args)
}

// ghFill replaces $1… in a gh alias with its arguments.
func ghFill(expansion string, args []field) string {
	for i, a := range args[:ghFilled(expansion, args)] {
		expansion = strings.ReplaceAll(expansion, "$"+strconv.Itoa(i+1), a.s)
	}

	return expansion
}

// ghConfigDir returns the folder gh reads config.yml from: GH_CONFIG_DIR,
// $XDG_CONFIG_HOME/gh, or ~/.config/gh (go-gh v2.17.1 pkg/config
// ConfigDir). It blocks a folder this command wrote into, whose aliases,
// browser, editor, and pager the guard cannot check, or one it cannot
// read.
func (c *checker) ghConfigDir(cmd *command, st *state) (string, error) {
	look := func(name string) string {
		if v, ok := cmdVar(cmd, st, name); ok {
			return v
		}

		return c.getenv(name)
	}

	dir := ""

	switch {
	case look("GH_CONFIG_DIR") != "":
		dir = look("GH_CONFIG_DIR")
	case look("XDG_CONFIG_HOME") != "":
		dir = filepath.Join(look("XDG_CONFIG_HOME"), "gh")
	case c.home != "":
		dir = filepath.Join(c.home, ".config", "gh")
	}

	if isUnresolved(dir) {
		return "", deny(famGitHub, "cannot read the folder gh reads its config and aliases from")
	}

	dir = absPath(cmd.dir, dir)

	for _, p := range c.writtenFiles(st) {
		if within(p, dir) {
			return "", deny(famGitHub, "gh reads its config and aliases from %s, which this command wrote; ask the user", displayPath(cmd.dir, dir))
		}
	}

	return dir, nil
}

// ghConfigFile reports whether p is a config.yml gh reads its aliases and
// the browser, editor, and pager it runs from.
func (c *checker) ghConfigFile(p string) bool {
	if filepath.Base(p) != "config.yml" {
		return false
	}

	var dirs []string
	if d := c.getenv("GH_CONFIG_DIR"); d != "" {
		dirs = append(dirs, d)
	}

	if x := c.getenv("XDG_CONFIG_HOME"); x != "" {
		dirs = append(dirs, filepath.Join(x, "gh"))
	}

	if c.home != "" {
		dirs = append(dirs, filepath.Join(c.home, ".config", "gh"))
	}

	return slices.ContainsFunc(dirs, func(d string) bool { return filepath.Dir(p) == absPath(c.cwd, d) })
}

// ghAliases reads the aliases map of gh's config.yml in the form gh writes
// it: aliases: at the left edge, then one name: expansion per line, all
// indented alike, plain or quoted. It reports false for YAML it does not
// read, such as a flow map or a block scalar.
func ghAliases(text string) (map[string]string, bool) {
	out := map[string]string{}
	in, indent := false, ""

	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimRight(line, "\r")

		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		lead := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		if lead == "" {
			key, value, _ := strings.Cut(line, ":")
			in = strings.Trim(strings.TrimSpace(key), `'"`) == "aliases"

			if v := strings.TrimSpace(value); in && v != "" && v != "{}" && !strings.HasPrefix(v, "#") {
				return nil, false
			}

			indent = ""

			continue
		}

		if !in {
			continue
		}

		if indent == "" {
			indent = lead
		}

		key, value, ok := yamlKey(trimmed)
		if lead != indent || !ok {
			return nil, false
		}

		v, ok := yamlScalar(value)
		if !ok {
			return nil, false
		}

		out[key] = v
	}

	return out, true
}

// yamlKey splits a name: value line whose name may be quoted.
func yamlKey(line string) (string, string, bool) {
	if q := line[0]; q == '\'' || q == '"' {
		end := strings.IndexByte(line[1:], q)
		if end < 0 || !strings.HasPrefix(line[end+2:], ":") || q == '"' && strings.Contains(line[1:end+1], `\`) {
			return "", "", false
		}

		return line[1 : end+1], line[end+3:], true
	}

	key, value, ok := strings.Cut(line, ": ")
	if !ok {
		key, ok = strings.CutSuffix(line, ":")
	}

	return strings.TrimSpace(key), value, ok
}

// yamlScalar reads a one-line YAML value: plain, up to a comment, or in
// single or double quotes.
func yamlScalar(v string) (string, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", true
	}

	switch v[0] {
	case '\'':
		var b strings.Builder

		for i := 1; i < len(v); i++ {
			switch {
			case v[i] != '\'':
				b.WriteByte(v[i])
			case i+1 < len(v) && v[i+1] == '\'':
				b.WriteByte('\'')
				i++
			default:
				return b.String(), yamlRest(v[i+1:])
			}
		}

		return "", false
	case '"':
		var b strings.Builder

		for i := 1; i < len(v); i++ {
			switch ch := v[i]; {
			case ch == '"':
				return b.String(), yamlRest(v[i+1:])
			case ch != '\\':
				b.WriteByte(ch)
			case i+1 < len(v) && strings.IndexByte(`"\/`, v[i+1]) >= 0:
				b.WriteByte(v[i+1])
				i++
			default:
				return "", false
			}
		}

		return "", false
	case '|', '>', '[', '{', '!', '&', '*', '%', '@', '`':
		return "", false
	}

	if i := strings.Index(v, " #"); i >= 0 {
		v = v[:i]
	}

	return strings.TrimSpace(v), true
}

// yamlRest reports whether only a comment follows a quoted YAML value.
func yamlRest(s string) bool {
	s = strings.TrimSpace(s)

	return s == "" || strings.HasPrefix(s, "#")
}

// ghRest returns the arguments after gh's group and subcommand words.
func ghRest(args []field, group, sub string) []field {
	i := slices.IndexFunc(args, func(f field) bool { return f.s == group })
	if i < 0 {
		return nil
	}

	rest := args[i+1:]
	if j := slices.IndexFunc(rest, func(f field) bool { return f.s == sub }); j >= 0 && sub != "" {
		return append(slices.Clone(rest[:j]), rest[j+1:]...)
	}

	return rest
}

func ghAuth(sub string, rest []field) error {
	if sub == "token" || sub == "git-credential" {
		return deny(famSecrets, "gh auth %s prints the GitHub token", sub)
	}

	if sub == "status" && slices.ContainsFunc(rest, func(f field) bool { return strings.HasPrefix(f.s, "--show-token") || f.s == "-t" }) {
		return deny(famSecrets, "gh auth status --show-token prints the GitHub token")
	}

	return nil
}

var ghTextSpec = optSpec{short: "tbFBHRrlamAp", long: []string{
	"--title", "--body", "--body-file", "--base", "--head", "--repo", "--reviewer", "--label", "--assignee",
	"--milestone", "--project", "--template", "--add-label", "--remove-label", "--add-reviewer", "--remove-reviewer",
	"--add-assignee", "--remove-assignee", "--add-project", "--remove-project", "--recover", "--edit-last",
}}

func (c *checker) ghPR(sub string, rest []field, cmd *command, st *state) error {
	if sub == "merge" {
		return deny(famGitHub, "gh pr merge merges a pull request; a person merges")
	}

	a := parseArgs(rest, ghTextSpec)
	if sub == "review" && (a.has("--approve") || a.has("-a")) {
		return deny(famGitHub, "gh pr review --approve approves a pull request; a person approves")
	}

	if slices.Contains(ghText["pr"], sub) {
		return c.ghBody("pull request text", rest, a, cmd, st)
	}

	return nil
}

func (c *checker) ghIssue(sub string, rest []field, cmd *command, st *state) error {
	if !slices.Contains(ghText["issue"], sub) {
		return nil
	}

	return c.ghBody("issue text", rest, parseArgs(rest, ghTextSpec), cmd, st)
}

func (c *checker) ghBody(kind string, rest []field, a argv, cmd *command, st *state) error {
	files := a.values("-F", "--body-file")
	for _, f := range files {
		if f.value != "-" {
			if hit, ok := c.secretArg(cmd.dir, f.value); ok {
				return deny(famSecrets, "gh posts the secret file %s; ask the user", hit)
			}
		}
	}

	return c.attribution(kind, rest, files, cmd.dir, cmd, st)
}

func (c *checker) ghGist(sub string, rest []field, cmd *command) error {
	if sub != "create" && sub != "new" && sub != "edit" {
		return nil
	}

	for _, f := range parseArgs(rest, optSpec{short: "dfa", long: []string{"--desc", "--filename", "--add"}}).pos {
		if hit, ok := c.secretArg(cmd.dir, f.s); ok {
			return deny(famSecrets, "gh gist uploads the secret file %s; ask the user", hit)
		}
	}

	return nil
}

var (
	ghAPISpec = optSpec{short: "XfFHqtp", long: []string{
		"--method", "--raw-field", "--field", "--header", "--jq", "--template", "--preview", "--input", "--cache", "--hostname",
	}}
	// ghAPIAllowed are the write endpoints an agent may use: comments,
	// review comments, and labels.
	ghAPIAllowed = regexp.MustCompile(`^(repos/[^/]+/[^/]+/(issues|pulls)/[^/]+/comments(/[0-9]+/replies)?|repos/[^/]+/[^/]+/(issues|pulls)/comments/[0-9]+|repos/[^/]+/[^/]+/commits/[^/]+/comments|repos/[^/]+/[^/]+/issues/[^/]+/labels(/[^/]+)?|repos/[^/]+/[^/]+/labels(/[^/]+)?)/?$`)
	ghLabels     = regexp.MustCompile(`/labels(/[^/]+)?/?$`)
	graphQLWrite = regexp.MustCompile(`\bmutation\b`)
	// graphQLNoise matches GraphQL strings and comments.
	graphQLNoise = regexp.MustCompile(`"""[\s\S]*?"""|"(\\.|[^"\\])*"|#[^\n]*`)
)

func (c *checker) ghAPI(args []field, cmd *command, st *state) error {
	a := parseArgs(args, ghAPISpec)

	method, explicit := a.value("-X", "--method")
	if isUnresolved(method) {
		return deny(famGitHub, "cannot read the HTTP method of gh api")
	}

	fields := a.values("-f", "--raw-field", "-F", "--field")
	inputs := a.values("--input")

	texts, err := c.ghAPITexts(fields, inputs, cmd, st)
	if err != nil {
		return err
	}

	for _, t := range texts {
		if credit := aiCredit(t); credit != "" {
			return deny(famAttrib, "the text gh api posts credits an AI tool (%s)", credit)
		}
	}

	endpoint := strings.TrimPrefix(a.operand(0), "/")
	endpoint = strings.TrimPrefix(endpoint, "https://api.github.com/")

	if endpoint == "graphql" {
		return ghGraphQL(texts)
	}

	write := (explicit && !strings.EqualFold(method, "GET")) || (!explicit && (len(fields) > 0 || len(inputs) > 0))
	if !write {
		return nil
	}

	if isUnresolved(endpoint) || len(a.pos) > 1 {
		return deny(famGitHub, "cannot read the endpoint gh api writes to")
	}

	if ghAPIAllowed.MatchString(endpoint) && (!strings.EqualFold(method, "DELETE") || ghLabels.MatchString(endpoint)) {
		return nil
	}

	if !explicit {
		method = "POST"
	}

	return deny(famGitHub, "gh api %s %s writes to GitHub; only comments and labels are allowed", strings.ToUpper(method), endpoint)
}

// ghAPITexts returns the values gh api sends, reading @file values and
// --input files.
func (c *checker) ghAPITexts(fields, inputs []flagArg, cmd *command, st *state) ([]string, error) {
	var texts []string

	for _, f := range fields {
		_, value, _ := strings.Cut(f.value, "=")
		if file, ok := strings.CutPrefix(value, "@"); ok && (f.name == "-F" || f.name == "--field") {
			inputs = append(inputs, flagArg{name: f.name, value: file})

			continue
		}

		if isUnresolved(value) {
			return nil, deny(famGitHub, "cannot read the field %s that gh api sends", f.value)
		}

		texts = append(texts, value)
	}

	for _, in := range inputs {
		if hit, ok := c.secretArg(cmd.dir, in.value); ok && in.value != "-" {
			return nil, deny(famSecrets, "gh api sends the secret file %s; ask the user", hit)
		}

		text, ok := c.textFile(in.value, cmd.dir, cmd, st)
		if !ok {
			return nil, deny(famGitHub, "cannot read the file %s that gh api sends", in.value)
		}

		texts = append(texts, text)
		texts = append(texts, jsonStrings(text)...)
	}

	return texts, nil
}

// jsonStrings returns the strings in a JSON document, decoded, so that a
// body's escaped newlines and quotes read as text.
func jsonStrings(text string) []string {
	var doc any
	if err := json.Unmarshal([]byte(text), &doc); err != nil {
		return nil
	}

	var out []string

	var walk func(any)
	walk = func(v any) {
		switch v := v.(type) {
		case string:
			out = append(out, v)
		case []any:
			for _, e := range v {
				walk(e)
			}
		case map[string]any:
			for _, e := range v {
				walk(e)
			}
		}
	}

	walk(doc)

	return out
}

func ghGraphQL(texts []string) error {
	if slices.ContainsFunc(texts, func(t string) bool { return graphQLWrite.MatchString(graphQLCode(t)) }) {
		return deny(famGitHub, "gh api graphql runs a mutation, which writes to GitHub")
	}

	return nil
}

// graphQLCode returns the GraphQL a gh api body holds: the query of a JSON
// body, with strings and comments removed and commas, which GraphQL ignores,
// made spaces.
func graphQLCode(text string) string {
	var body struct {
		Query string `json:"query"`
	}

	if err := json.Unmarshal([]byte(text), &body); err == nil && body.Query != "" {
		text = body.Query
	}

	text = graphQLNoise.ReplaceAllString(text, " ")

	return strings.ReplaceAll(text, ",", " ")
}
