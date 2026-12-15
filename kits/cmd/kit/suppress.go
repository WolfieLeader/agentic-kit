package main

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// A suppression is a comment that turns a tool's finding off inside the file it
// is in, where a review of the tool's configuration never sees it. Where the
// configuration can hold an exception for one file, the comment is refused and
// the message names that place. Where it cannot, the comment must name what it
// turns off and say why. gitleaks and hadolint are told to read none of theirs,
// and hadolint's other comments are refused too.

var (
	codeFence = regexp.MustCompile("^\\s*(```|~~~)")
	codeSpan  = regexp.MustCompile("`[^`]*`")
)

// outsideCodeLines returns the lines of a Markdown file with its code blocks
// and code spans blanked, where a comment is text and turns nothing off.
func outsideCodeLines(lines []string) []string {
	prose := make([]string, len(lines))
	fence := ""

	for i, line := range lines {
		if m := codeFence.FindStringSubmatch(line); m != nil {
			switch fence {
			case "":
				fence = m[1]
			case m[1]:
				fence = ""
			}

			continue
		}

		if fence == "" {
			prose[i] = codeSpan.ReplaceAllString(line, "")
		}
	}

	return prose
}

// markdownIgnore refuses the comments that turn rumdl's rules off. rumdl
// reads a comment's directive after `<!--` and any white space, line breaks and
// a blockquote's `>` included (comment_body in src/inline_config.rs), so a
// comment is read across lines.
func markdownIgnore(lines []string) map[int]string {
	found := map[int]string{}
	prose := outsideCodeLines(lines)

	for i, line := range prose {
		for rest := line; ; {
			_, after, ok := strings.Cut(rest, "<!--")
			if !ok {
				break
			}

			if markdownDirective.MatchString(directiveText(after, prose[i+1:])) {
				found[i] = "inline Markdown lint ignore comment: move the exception to per-file-ignores in .rumdl.toml"
			}

			rest = after
		}
	}

	return found
}

// directiveText is a comment's text from its first character that is not white
// space, on the line it opens or on the lines after it.
func directiveText(after string, next []string) string {
	if body := strings.TrimLeftFunc(after, commentSpace); body != "" {
		return body
	}

	for _, line := range next {
		if body := strings.TrimLeftFunc(line, func(r rune) bool { return commentSpace(r) || r == '>' }); body != "" {
			return body
		}
	}

	return ""
}

// commentSpace is white space inside a comment to rumdl: Unicode White_Space
// and U+FEFF (is_comment_space in src/inline_config.rs).
func commentSpace(r rune) bool {
	return unicode.Is(unicode.White_Space, r) || r == '\uFEFF'
}

var (
	shellcheckDirective = regexp.MustCompile(`^\s*#\s*shellcheck\s+(.*)$`)
	shellcheckDisable   = regexp.MustCompile(`\bdisable=(\S*)`)
	shellcheckCodes     = regexp.MustCompile(`^SC\d{4}(?:,SC\d{4})*$`)
)

// shellcheckIgnore holds a disable directive to the codes it turns off and a
// reason after them. .shellcheckrc applies to a whole folder, so an exception
// for one command stays in the script.
var shellcheckIgnore = step.EachLine(func(line string) string {
	m := shellcheckDirective.FindStringSubmatch(line)
	if m == nil {
		return ""
	}

	directive, reason, _ := strings.Cut(m[1], "#")

	// One directive can hold several disable= keys, and each counts.
	for _, d := range shellcheckDisable.FindAllStringSubmatch(directive, -1) {
		if !shellcheckCodes.MatchString(d[1]) || strings.TrimSpace(reason) == "" {
			return "shellcheck disable directive: name the codes and the reason, as in # shellcheck disable=SC2086 # why"
		}
	}

	return ""
})

// squawkIgnore refuses every squawk-ignore comment: an exception lifts a
// rule for one migration in agentic-kit.yaml, where a review sees it, and a
// migration is one change, so a file is as narrow as a statement.
var squawkIgnore = step.EachLine(func(line string) string {
	// In any comment, it reads every statement of the file as if no
	// transaction held it (has_disable_assume_in_transaction in
	// crates/squawk_linter/src/ignore.rs).
	if strings.Contains(line, "squawk-disable-assume-in-transaction") {
		return "squawk-disable-assume-in-transaction: kit check reads each migration as goose runs it; " +
			"a migration that must run outside a transaction says so with -- +goose NO TRANSACTION"
	}

	return squawkIgnoreComment(line)
})

var squawkIgnoreComment = step.Refused(regexp.MustCompile(`squawk-ignore`),
	"squawk-ignore", "agentic-kit.yaml under sql.exceptions, with the rule, the file and why")

var (
	bufIgnore = step.EachLine(step.Refused(regexp.MustCompile(`buf:lint:ignore\b`),
		"buf lint ignore", "lint.ignore_only in buf.yaml"))

	// rumdl reads markdownlint's comments and prettier-ignore as well as its
	// own (src/inline_config.rs at v0.4.1).
	markdownDirective = regexp.MustCompile(`^(?:(?:rumdl|markdownlint)-(?:disable|configure-file)|prettier-ignore)`)
)
