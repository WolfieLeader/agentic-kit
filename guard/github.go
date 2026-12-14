package guard

import (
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
		return ghAPI(a)
	case group == "pr" && sub == "merge":
		return deny(famGitHub, "gh pr merge merges into a shared branch; ask the user to review and merge it")
	case slices.Contains(ghBlocked[group], sub):
		return deny(famGitHub, "gh %s %s changes the repository for everyone; ask the user to do it", group, sub)
	}

	return nil
}

// ghAPI blocks gh api calls that delete, merge, dispatch workflows, move
// a branch, or change branch protection, rulesets, or the repository
// itself. Reads, comments, and labels pass.
func ghAPI(a []word) error {
	method, path, fields := ghAPIArgs(a)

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

// ghAPIArgs returns the HTTP method of a gh api call, its endpoint, and
// the values of its fields.
func ghAPIArgs(a []word) (method string, path *word, fields string) {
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

		if !attached && i+1 < len(a) {
			i++
			val = a[i].s
		}

		switch name {
		case "-X", "--method":
			method = strings.ToUpper(val)
		case "-f", "--raw-field", "-F", "--field", "--input":
			body, fields = true, fields+val+"\n"
		}
	}

	// gh api sends POST when it has fields and no method (gh api --help).
	if method == "" && body {
		method = "POST"
	}

	return method, path, fields
}
