package guard

import (
	"os"
	"regexp"
	"slices"
	"strings"
)

// ghBlocked are the gh subcommands that change a shared repository, its
// settings, releases, or secrets (cli.github.com/manual/gh). Every gh repo
// edit flag changes a setting; gh ruleset only reads.
var ghBlocked = map[string][]string{
	"repo":     {"delete", "archive", "rename", "edit"},
	"workflow": {"run", "enable", "disable"},
	"release":  {"create", "edit", "delete", "upload"},
	"secret":   {"set", "delete", "remove"},
	"variable": {"set", "delete", "remove"},
}

// ghAPIValues are the gh api options whose value is the next word
// (gh api --help).
var ghAPIValues = []string{
	"-X", "--method", "-f", "--raw-field", "-F", "--field", "--input", "-H", "--header", "-q", "--jq", "-t",
	"--template", "--cache", "-p", "--preview", "--hostname",
}

// ghMutations are the GraphQL mutations that merge, move or delete a
// branch, or change a repository or its rules
// (docs.github.com/en/graphql/reference/mutations).
var ghMutations = []string{
	"mergePullRequest", "enablePullRequestAutoMerge", "updateRefs", "updateRef", "deleteRef", "BranchProtectionRule", "Ruleset",
	"deleteRepository", "updateRepository", "archiveRepository",
}

// gh checks the GitHub CLI. Its help is --help: -h is --hostname in gh
// auth (gh auth token --help).
func (c *checker) gh(k *call) error {
	a := k.args()
	ops := operands(a, toolValues["gh"])

	if len(ops) == 0 || !ops[0].known || hasWord(a, "--help") {
		return nil
	}

	if err := c.table(k); err != nil {
		return err
	}

	group, sub := ops[0].s, ""
	if len(ops) > 1 {
		sub = ops[1].s
	}

	switch {
	case group == "api":
		return c.ghAPI(k)
	case group == "pr" && sub == "review" && flag(a, "a", "bFcrR", "--approve"):
		// pkg/cmd/pr/review/review.go:182 at gh v2.107.0.
		return deny(famGitHub, "gh pr review --approve %s; review with --comment, and let the user approve", approvesAs)
	case slices.Contains([]string{"pr", "issue", "discussion"}, group) && slices.Contains(ghPosts, sub):
		return c.ghText(k, "gh "+group+" "+sub)
	case group == "pr" && sub == "merge":
		return deny(famGitHub, "gh pr merge merges into a shared branch; ask the user to review and merge it")
	case slices.Contains(ghBlocked[group], sub):
		return deny(famGitHub, "gh %s %s changes the repository for everyone; ask the user to do it", group, sub)
	}

	return nil
}

// approvesAs ends the denial of an approval.
const approvesAs = "approves as the user, which counts as their review"

// aiAttribution matches an AI attribution line: a Co-Authored-By trailer
// that names an AI tool, or a "Generated with Claude" footer. It is the
// pattern of the kit's commit-msg hook (cmd/kit/hooks.go), which a test
// keeps equal; the guard applies it to the text gh posts.
var aiAttribution = regexp.MustCompile(`(?i)(co-authored-by\s*:[^\n]*(claude|anthropic|codex|openai|copilot|gemini|cursor)|generated\s+with\s+\[?claude)`)

// ghPosts are the gh pr, issue, and discussion subcommands that post text
// with -t, -b, and -F (pkg/cmd/pr/create/create.go:393-395 at gh v2.107.0,
// and the same flags in edit, comment, review, and revert).
var ghPosts = []string{"create", "edit", "comment", "review", "revert"}

// maxBody bounds a file the guard reads for text gh posts; GitHub holds at
// most 65,536 characters in a body.
const maxBody = 1 << 20

// ghText blocks a gh command whose title or body holds an AI attribution
// line. -F reads a file, or standard input when it is - (gh help:
// "Read body text from file (use "-" to read from standard input)").
func (c *checker) ghText(k *call, verb string) error {
	var text strings.Builder

	for _, opt := range [][2]string{{"-t", "--title"}, {"-b", "--body"}} {
		for _, v := range optValues(k.args(), opt[0], opt[1]) {
			text.WriteString(v.s + "\n") // an unknown word's source, as a here-document in $( )
		}
	}

	for _, v := range optValues(k.args(), "-F", "--body-file") {
		body, err := c.postedFile(k, v)
		if err != nil {
			return err
		}

		text.WriteString(body)
	}

	return attribution(verb, text.String())
}

func attribution(verb, text string) error {
	if aiAttribution.MatchString(text) {
		return deny(famGitHub, "%s posts an AI attribution line, such as a Co-Authored-By trailer or a Generated with footer; remove it", verb)
	}

	return nil
}

// postedFile returns the text of a file gh posts: a regular file it can
// read, or the text a here-document or echo gives standard input for -.
// Any other blocks, since the guard cannot check it. A file the command
// writes is checked at its end, in bodyChanged.
func (c *checker) postedFile(k *call, w word) (string, error) {
	const unread = "cannot read the text gh posts from %s to check it for AI attribution; write it to a file in a command of its own and pass that"

	switch {
	case !w.known:
		return "", deny(famGitHub, unread, w.s)
	case w.s == "-" && k.input == "":
		return "", deny(famGitHub, unread, "standard input")
	case w.s == "-":
		return k.input, nil
	case c.isSecret(k.dir, w.s):
		return "", deny(famSecrets, "gh posts %s, a secret file, to GitHub; post a file that holds no secret", w.s)
	}

	p := abs(k.dir, w.s)
	if fi, err := os.Stat(p); p == "" || err != nil || !fi.Mode().IsRegular() || fi.Size() > maxBody {
		return "", deny(famGitHub, unread, w.s)
	}

	text, ok := readFile(p, maxBody)
	if !ok {
		return "", deny(famGitHub, unread, w.s)
	}

	c.posted = append(c.posted, posted{shown: w.s, path: p})

	return text, nil
}

// posted is a file gh posts, as the command names it and its path.
type posted struct{ shown, path string }

// bodyChanged blocks a gh command that posts a file the same command
// writes first, or after a write to a file the guard cannot name: the
// guard read the file as it was before the command ran.
func (c *checker) bodyChanged() error {
	for _, b := range c.posted {
		if slices.ContainsFunc(c.written, func(p string) bool { return p == "" || p == b.path || realPath(p) == realPath(b.path) }) {
			return deny(famGitHub, "the command writes %s before gh posts it, so the guard cannot check it for AI attribution; write it in a command of its own", b.shown)
		}
	}

	return nil
}

// optValues returns every value of an option: -x v, -xv, --long v, and
// --long=v (pflag, which gh uses).
func optValues(a []word, short, long string) []word {
	var out []word

	for i := 0; i < len(a); i++ {
		s := a[i].s

		switch {
		case s == "--":
			return out
		case (s == short || s == long) && i+1 < len(a):
			i++
			out = append(out, a[i])
		case strings.HasPrefix(s, long+"="):
			out = append(out, word{s: s[len(long)+1:], known: a[i].known})
		case strings.HasPrefix(s, short) && len(s) > len(short) && !strings.HasPrefix(s, "--"):
			out = append(out, word{s: s[len(short):], known: a[i].known})
		}
	}

	return out
}

// ghApprovals are the GraphQL mutations that can approve a pull request
// with event: APPROVE (docs.github.com/en/graphql/reference/mutations).
var ghApprovals = []string{"addPullRequestReview", "submitPullRequestReview"}

// approveEvent matches the APPROVE review event of the REST and GraphQL
// APIs (docs.github.com/en/rest/pulls/reviews).
var approveEvent = regexp.MustCompile(`\bAPPROVE\b`)

// ghAPI blocks gh api calls that delete, merge, dispatch workflows, move
// a branch, approve, or change branch protection, rulesets, or the
// repository itself, and text that holds an AI attribution line. Reads,
// comments, and labels pass.
func (c *checker) ghAPI(k *call) error {
	method, path, fields, files := ghAPIArgs(k.args())

	switch method {
	case "", "GET", "HEAD":
		return nil
	case "DELETE":
		return deny(famGitHub, "gh api -X DELETE deletes on GitHub; ask the user to do it")
	}

	if path == nil || !path.known {
		return deny(famGitHub, "cannot read the endpoint gh api %s writes to; name it", method)
	}

	p, _, _ := strings.Cut(path.s, "?")
	p = strings.Trim(p, "/")

	if err := ghEndpoint(method, p, fields); err != nil {
		return err
	}

	for _, f := range files {
		text, err := c.postedFile(k, f)
		if err != nil {
			return err
		}

		fields += text + "\n"
	}

	// A review with event APPROVE, an approved workflow run of a fork's
	// pull request, and a reviewed deployment
	// (docs.github.com/en/rest/actions/workflow-runs).
	review := strings.Contains(p, "/reviews") || p == "graphql" && slices.ContainsFunc(ghApprovals, func(m string) bool { return strings.Contains(fields, m) })
	if review && approveEvent.MatchString(fields) || strings.HasSuffix(p, "/approve") || strings.HasSuffix(p, "/pending_deployments") {
		return deny(famGitHub, "gh api %s %s %s; ask the user to approve it", method, p, approvesAs)
	}

	if err := attribution("gh api", fields); err != nil {
		return err
	}

	return ghEndpoint(method, p, fields) // a mutation in an --input file
}

// ghEndpoint blocks a gh api write that merges, dispatches, moves a
// branch, or changes the repository or its rules.
func ghEndpoint(method, p, fields string) error {
	segs := strings.Split(p, "/")

	if p == "graphql" && strings.Contains(fields, "mutation") {
		if i := slices.IndexFunc(ghMutations, func(m string) bool { return strings.Contains(fields, m) }); i >= 0 {
			p = "graphql " + ghMutations[i]
		}
	}

	if strings.HasSuffix(p, "/merge") || strings.HasSuffix(p, "/merges") || strings.Contains(p, "/protection") ||
		strings.Contains(p, "/rulesets") || strings.HasSuffix(p, "/dispatches") || strings.Contains(p, "/git/refs") ||
		len(segs) == 3 && segs[0] == "repos" && method == "PATCH" || strings.HasPrefix(p, "graphql ") {
		return deny(famGitHub, "gh api %s %s merges, dispatches, moves a branch, or changes the repository's rules; ask the user to do it", method, p)
	}

	return nil
}

// ghAPIArgs returns the HTTP method of a gh api call, its endpoint, the
// values of its fields, and the files it sends: -F's @file, and --input's
// file, - for standard input (pkg/cmd/api/fields.go:161 and
// pkg/cmd/api/api.go:649 at gh v2.107.0).
func ghAPIArgs(a []word) (method string, path *word, fields string, files []word) {
	body := false

	for i := 0; i < len(a); i++ {
		s := a[i].s
		name, val, attached := strings.Cut(s, "=")

		if !strings.HasPrefix(s, "--") && len(s) > 2 && s[0] == '-' {
			name, val, attached = s[:2], s[2:], true
		}

		if !slices.Contains(ghAPIValues, name) {
			if !strings.HasPrefix(s, "-") && s != "api" && path == nil {
				path = &a[i]
			}

			continue
		}

		known := a[i].known
		if !attached && i+1 < len(a) {
			i++
			val, known = a[i].s, a[i].known
		}

		_, v, _ := strings.Cut(val, "=")

		switch name {
		case "-X", "--method":
			method = strings.ToUpper(val)
		case "--input":
			body, files = true, append(files, word{s: val, known: known})
		case "-F", "--field":
			if f, ok := strings.CutPrefix(v, "@"); ok {
				files = append(files, word{s: f, known: known})
			}

			fallthrough
		case "-f", "--raw-field":
			body, fields = true, fields+val+"\n"
		}
	}

	// gh api sends POST when it has fields and no method (gh api --help).
	if method == "" && body {
		method = "POST"
	}

	return method, path, fields, files
}
