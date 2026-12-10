package guard

import (
	"path"
	"regexp"
	"slices"
	"strings"
)

var (
	aiTrailerPattern = regexp.MustCompile(`(?i)(co-authored-by\s*:[^\n]*(claude|anthropic|codex|openai|copilot|gemini|cursor)|generated\s+with\s+\[?claude)`)
	secretFileExts   = []string{".pem", ".key", ".p12", ".p8", ".tfvars", ".tfstate"}
	safeEnvSuffixes  = []string{".example", ".sample", ".template", ".dist"}
	protectedBranch  = []string{"main", "master"}
)

func checkRedir(r redir, cwd string) Verdict {
	target := resolvePath(cwd, r.target)
	if isSecretPath(target) {
		return block("secret-file", "redirection touches protected secret file: "+r.target)
	}

	if strings.Contains(r.op, ">") && isProtectedConfigPath(target) {
		return block("hook-tampering", "redirection modifies protected hook or guard configuration: "+r.target)
	}

	return Verdict{Allowed: true}
}

func checkCommand(words []string, cwd string) Verdict {
	cmd := baseCommand(words[0])
	args := words[1:]

	if v := checkPaths(cmd, args, cwd); !v.Allowed {
		return v
	}

	switch cmd {
	case "git":
		return checkGit(args)
	case "gh":
		return checkGH(args)
	case "rm":
		return checkRM(args, cwd)
	default:
		return Verdict{Allowed: true}
	}
}

func checkPaths(cmd string, args []string, cwd string) Verdict {
	// Skip path scanning on git commit messages or echo-only commands unless writing.
	isWriteCmd := slices.Contains([]string{
		"cp", "mv", "rm", "chmod", "chown", "ln", "tee", "install", "touch", "truncate", "sed", "perl", "python", "python3", "ruby",
	}, cmd)

	for _, arg := range args {
		if arg == "" || strings.HasPrefix(arg, "-") {
			continue
		}

		// Do not treat commit/PR prose arguments as file paths.
		if (cmd == "git" || cmd == "gh") && strings.ContainsAny(arg, " \t\n") {
			continue
		}

		resolved := resolvePath(cwd, arg)
		if isSecretPath(resolved) {
			return block("secret-file", "command accesses protected secret file: "+arg)
		}

		if isWriteCmd && isProtectedConfigPath(resolved) {
			return block("hook-tampering", "command modifies protected hook or guard configuration: "+arg)
		}
	}

	return Verdict{Allowed: true}
}

func resolvePath(cwd, target string) string {
	clean := strings.ReplaceAll(target, "\\", "/")
	if strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, "~") {
		return path.Clean(clean)
	}

	if cwd == "." || cwd == "" {
		return path.Clean(clean)
	}

	return path.Clean(strings.TrimRight(cwd, "/") + "/" + clean)
}

func isSecretPath(p string) bool {
	base := path.Base(p)
	lower := strings.ToLower(p)
	lowerBase := strings.ToLower(base)

	if lowerBase == ".env" || strings.HasPrefix(lowerBase, ".env.") {
		return !slices.ContainsFunc(safeEnvSuffixes, func(sfx string) bool {
			return strings.HasSuffix(lowerBase, sfx)
		})
	}

	if hasPathSegment(lower, ".secrets") {
		return true
	}

	if slices.ContainsFunc(secretFileExts, func(ext string) bool {
		return strings.HasSuffix(lowerBase, ext)
	}) {
		return true
	}

	if strings.HasSuffix(lower, "/.aws/credentials") || lower == ".aws/credentials" ||
		lowerBase == ".netrc" || lowerBase == ".git-credentials" {
		return true
	}

	if hasPathSegment(lower, ".ssh") && strings.HasPrefix(lowerBase, "id_") && !strings.HasSuffix(lowerBase, ".pub") {
		return true
	}

	return false
}

func isProtectedConfigPath(p string) bool {
	lower := strings.ToLower(p)
	if hasPathSegment(lower, ".githooks") {
		return true
	}

	if strings.Contains(lower, ".git/hooks") || strings.HasSuffix(lower, "/.git/config") || lower == ".git/config" {
		return true
	}

	return strings.HasSuffix(lower, ".claude/settings.json") || strings.HasSuffix(lower, ".claude/settings.local.json")
}

func hasPathSegment(p, seg string) bool {
	return slices.Contains(strings.Split(p, "/"), seg)
}

func checkGit(args []string) Verdict {
	sub, rest := gitSubcommand(args)
	if sub == "" {
		return Verdict{Allowed: true}
	}

	if v := checkGitCommon(sub, rest); !v.Allowed {
		return v
	}

	switch sub {
	case "push":
		return checkGitPush(rest)
	case "commit":
		return checkGitCommit(rest)
	case "reset":
		return checkGitReset(rest)
	case "clean":
		return checkGitClean(rest)
	case "checkout":
		return checkGitCheckout(rest)
	case "restore":
		return checkGitRestore(rest)
	case "stash":
		return checkGitStash(rest)
	case "branch":
		return checkGitBranch(rest)
	case "config":
		return checkGitConfig(rest)
	case "credential":
		return block("credential-access", "git credential access is blocked")
	default:
		return Verdict{Allowed: true}
	}
}

func gitSubcommand(args []string) (string, []string) {
	takesVal := []string{"-C", "-c", "--git-dir", "--work-tree", "--namespace", "--config-env"}
	i := 0
	for i < len(args) {
		a := args[i]
		if slices.Contains(takesVal, a) {
			i += 2

			continue
		}

		if strings.HasPrefix(a, "-") {
			i++

			continue
		}

		return a, args[i+1:]
	}

	return "", nil
}

func checkGitCommon(sub string, args []string) Verdict {
	for _, a := range args {
		if a == "--no-verify" {
			return block("no-verify", "bypassing git hooks with --no-verify is blocked")
		}

		if slices.Contains([]string{"commit", "push", "merge", "cherry-pick"}, sub) && hasShortFlag(a, 'n') {
			return block("no-verify", "bypassing git hooks with -n is blocked")
		}
	}

	return Verdict{Allowed: true}
}

type pushFlags struct {
	force          bool
	forceWithLease bool
	isDelete       bool
	positionals    []string
}

func parseGitPush(args []string) (pushFlags, Verdict) {
	var pf pushFlags

	skipNext := false
	for _, a := range args {
		if skipNext {
			skipNext = false

			continue
		}

		switch {
		case a == "--all" || a == "--mirror":
			return pf, block("git-push-all", "git push "+a+" is blocked; push one explicit branch")
		case a == "--force" || hasShortFlag(a, 'f'):
			pf.force = true
		case a == "--force-with-lease" || strings.HasPrefix(a, "--force-with-lease="):
			pf.forceWithLease = true
		case a == "--delete" || a == "-d":
			pf.isDelete = true
		case a == "-o" || a == "--push-option" || a == "--repo" || a == "--receive-pack" || a == "--exec":
			skipNext = true
		case strings.HasPrefix(a, "-"):
		default:
			pf.positionals = append(pf.positionals, a)
		}
	}

	return pf, Verdict{Allowed: true}
}

func checkGitPush(args []string) Verdict {
	pf, v := parseGitPush(args)
	if !v.Allowed {
		return v
	}

	if len(pf.positionals) >= 2 {
		for _, ref := range pf.positionals[1:] {
			if strings.HasPrefix(ref, "+") {
				pf.force = true
			}

			if !targetsProtectedBranch(ref) {
				continue
			}

			if pf.isDelete || strings.HasPrefix(ref, ":") {
				return block("protected-branch", "deleting protected branch is blocked: "+ref)
			}

			return block("protected-branch", "direct push to protected branch is blocked: "+ref)
		}
	}

	if pf.force && !pf.forceWithLease {
		return block("force-push", "force push without --force-with-lease is blocked")
	}

	return Verdict{Allowed: true}
}

func targetsProtectedBranch(refspec string) bool {
	s := strings.TrimPrefix(refspec, "+")
	if _, dst, hasColon := strings.Cut(s, ":"); hasColon {
		s = dst
	}

	s = strings.TrimPrefix(s, "refs/heads/")

	return slices.Contains(protectedBranch, s)
}

func checkGitCommit(args []string) Verdict {
	if slices.ContainsFunc(args, aiTrailerPattern.MatchString) {
		return block("ai-attribution", "AI attribution trailers are not allowed in commit messages")
	}

	return Verdict{Allowed: true}
}

func checkGitReset(args []string) Verdict {
	if slices.Contains(args, "--hard") {
		return block("destructive-git", "git reset --hard discards uncommitted work and is blocked")
	}

	return Verdict{Allowed: true}
}

func checkGitClean(args []string) Verdict {
	dryRun := slices.ContainsFunc(args, func(a string) bool {
		return a == "--dry-run" || hasShortFlag(a, 'n')
	})
	if !dryRun {
		return block("destructive-git", "git clean without -n/--dry-run deletes untracked files and is blocked")
	}

	return Verdict{Allowed: true}
}

func checkGitCheckout(args []string) Verdict {
	if idx := slices.Index(args, "--"); idx >= 0 {
		for _, target := range args[idx+1:] {
			if target == "." || target == "./" {
				return block("destructive-git", "git checkout -- . discards all working-tree changes and is blocked")
			}
		}
	}

	return Verdict{Allowed: true}
}

func checkGitRestore(args []string) Verdict {
	for _, a := range args {
		if a == "." || a == "./" {
			return block("destructive-git", "git restore . discards all working-tree changes and is blocked")
		}
	}

	return Verdict{Allowed: true}
}

func checkGitStash(args []string) Verdict {
	if len(args) > 0 && (args[0] == "drop" || args[0] == "clear") {
		return block("destructive-git", "git stash "+args[0]+" permanently discards stashed work and is blocked")
	}

	return Verdict{Allowed: true}
}

func checkGitBranch(args []string) Verdict {
	if slices.ContainsFunc(args, func(a string) bool { return a == "-D" || a == "--delete" && slices.Contains(args, "--force") }) {
		return block("destructive-git", "force-deleting a branch with git branch -D is blocked; use -d after merging")
	}

	return Verdict{Allowed: true}
}

func checkGitConfig(args []string) Verdict {
	for _, a := range args {
		lower := strings.ToLower(a)
		if lower == "core.hookspath" || strings.HasPrefix(lower, "alias.") ||
			lower == "credential.helper" || lower == "commit.gpgsign" {
			return block("hook-tampering", "modifying git config key "+a+" is blocked")
		}
	}

	return Verdict{Allowed: true}
}

func checkGH(args []string) Verdict {
	if len(args) == 0 {
		return Verdict{Allowed: true}
	}

	if slices.ContainsFunc(args, aiTrailerPattern.MatchString) {
		return block("ai-attribution", "AI attribution text is not allowed in GitHub PR metadata")
	}

	return checkGHSubcommand(args[0], args[1:])
}

func checkGHSubcommand(sub string, rest []string) Verdict {
	switch sub {
	case "pr":
		if len(rest) >= 1 && rest[0] == "merge" &&
			(slices.Contains(rest[1:], "--admin") || slices.Contains(rest[1:], "--auto")) {
			return block("gh-dangerous", "gh pr merge --admin/--auto is blocked")
		}
	case "repo":
		if len(rest) >= 1 && (rest[0] == "delete" || rest[0] == "archive") {
			return block("gh-dangerous", "gh repo "+rest[0]+" is blocked")
		}
	case "secret", "variable":
		return block("gh-dangerous", "gh "+sub+" access/mutation is blocked")
	case "auth":
		if len(rest) >= 1 && rest[0] == "token" {
			return block("credential-access", "gh auth token leaks credentials and is blocked")
		}
	case "api":
		if isGHAPIDelete(rest) {
			return block("gh-dangerous", "gh api DELETE requests are blocked")
		}
	}

	return Verdict{Allowed: true}
}

func isGHAPIDelete(args []string) bool {
	for i, a := range args {
		if strings.EqualFold(a, "-XDELETE") || strings.EqualFold(a, "--method=DELETE") {
			return true
		}

		if (a == "-X" || a == "--method") && i+1 < len(args) && strings.EqualFold(args[i+1], "DELETE") {
			return true
		}
	}

	return false
}

func checkRM(args []string, cwd string) Verdict {
	recursive := slices.ContainsFunc(args, func(a string) bool {
		return a == "--recursive" || hasShortFlag(a, 'r') || hasShortFlag(a, 'R')
	})
	if !recursive {
		return Verdict{Allowed: true}
	}

	for _, a := range args {
		if a == "" || strings.HasPrefix(a, "-") {
			continue
		}

		cleaned := path.Clean(strings.ReplaceAll(a, "\\", "/"))
		if cleaned == "/" || cleaned == "~" || cleaned == "." || cleaned == ".." ||
			cleaned == ".git" || strings.HasSuffix(resolvePath(cwd, a), "/.git") {
			return block("destructive-rm", "recursive removal of "+a+" is blocked")
		}
	}

	return Verdict{Allowed: true}
}

func hasShortFlag(arg string, flag byte) bool {
	if len(arg) < 2 || arg[0] != '-' || arg[1] == '-' {
		return false
	}

	return strings.IndexByte(arg[1:], flag) >= 0
}
