package guard

import (
	"encoding/json/v2"
	"regexp"
	"slices"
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
	args := cmd.args[1:]
	a := parseArgs(args, optSpec{short: "R", long: []string{"--repo", "--hostname"}})

	group, sub := a.operand(0), a.operand(1)
	if isUnresolved(group) || (group != "api" && isUnresolved(sub)) {
		return deny(famGitHub, "cannot read the gh subcommand in %s", strings.Join(strs(a.pos[:min(2, len(a.pos))]), " "))
	}

	rest := ghRest(args, group, sub)

	if slices.Contains(ghBlocked[group], sub) {
		return deny(famGitHub, "gh %s %s changes the repository, its automation, or the account", group, sub)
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
	}

	return texts, nil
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
