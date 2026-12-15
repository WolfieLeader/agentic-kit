package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// A suppression is a comment that turns a tool's finding off inside the file it
// is in, where a review of the tool's configuration never sees it. Where the
// configuration can hold an exception for one file, the comment is refused and
// the message names that place. Where it cannot, the comment must name what it
// turns off and say why. gitleaks and hadolint are told to read none of theirs,
// and hadolint's other comments are refused too.

// A judge returns the problem with each line of a file, by index, that holds a
// suppression the kit refuses.
type judge func(lines []string) map[int]string

// eachLine judges every line alone.
func eachLine(problem func(line string) string) judge {
	return func(lines []string) map[int]string {
		found := map[int]string{}

		for i, line := range lines {
			if p := problem(line); p != "" {
				found[i] = p
			}
		}

		return found
	}
}

// refused refuses every comment pattern matches and names the place for the
// exception instead.
func refused(pattern *regexp.Regexp, what, instead string) func(string) string {
	return func(line string) string {
		if pattern.MatchString(line) {
			return "inline " + what + " comment: move the exception to " + instead
		}

		return ""
	}
}

var (
	zizmorIgnore = eachLine(refused(regexp.MustCompile(`(?i)#\s*zizmor:\s*ignore\b`),
		"zizmor ignore", "the exceptions of the github-actions section of agentic-kit.yaml"))

	bufIgnore = eachLine(refused(regexp.MustCompile(`buf:lint:ignore\b`),
		"buf lint ignore", "lint.ignore_only in buf.yaml"))

	// --disable-ignore-pragma leaves hadolint reading `# hadolint shell=`,
	// which turns every ShellCheck rule off for a shell it does not check
	// (src/Hadolint/Pragma.hs, Rule/Shellcheck.hs at v2.16.1). A check
	// directive turns BuildKit's checks off, or makes them errors, for the
	// file (frontend/dockerfile/dockerfile2llb/convert.go at v0.35.2).
	dockerComment = eachLine(refused(regexp.MustCompile(`(?i)^\s*#\s*(hadolint\s|check\s*=)`),
		"hadolint or check", "agentic-kit.yaml under docker.exceptions"))

	// rumdl reads markdownlint's comments and prettier-ignore as well as its
	// own (src/inline_config.rs at v0.4.1).
	markdownDirective = regexp.MustCompile(`^(?:(?:rumdl|markdownlint)-(?:disable|configure-file)|prettier-ignore)`)
)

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
var shellcheckIgnore = eachLine(func(line string) string {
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

var (
	squawkComment = regexp.MustCompile(`squawk-ignore(-file)?\b(.*)$`)
	squawkRules   = regexp.MustCompile(`^\s+[a-z0-9-]+(?:\s*,\s*[a-z0-9-]+)*\s+--\s*\S`)
)

// squawkIgnore holds an ignore comment to the statement after it, the rules it
// turns off and a reason. squawk's configuration can only turn a rule off for
// every migration, so the exception for one statement stays in the file.
var squawkIgnore = eachLine(func(line string) string {
	// In any comment, it reads every statement of the file as if no
	// transaction held it (has_disable_assume_in_transaction in
	// crates/squawk_linter/src/ignore.rs).
	if strings.Contains(line, "squawk-disable-assume-in-transaction") {
		return "squawk-disable-assume-in-transaction: kit check reads each migration as goose runs it; " +
			"a migration that must run outside a transaction says so with -- +goose NO TRANSACTION"
	}

	m := squawkComment.FindStringSubmatch(line)
	if m == nil {
		return ""
	}

	if m[1] != "" {
		return "file-wide squawk ignore: ignore each statement instead, as in -- squawk-ignore ban-drop-column -- why"
	}

	if !squawkRules.MatchString(m[2]) {
		return "squawk ignore: name the rules and the reason, as in -- squawk-ignore ban-drop-column -- why"
	}

	return ""
})

// judgeLines returns each line of the files that judge finds wrong.
func (c *checker) judgeLines(files []string, judge judge) error {
	root, err := os.OpenRoot(c.repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	var found []string

	for _, file := range files {
		data, readErr := root.ReadFile(file)
		if readErr != nil {
			return errors.Join(fmt.Errorf("read %s: %w", file, readErr), root.Close())
		}

		problems := judge(strings.Split(string(data), "\n"))
		for _, i := range slices.Sorted(maps.Keys(problems)) {
			found = append(found, fmt.Sprintf("%s:%d: %s", file, i+1, problems[i]))
		}
	}

	closeErr := root.Close()
	if len(found) > 0 {
		return errors.Join(errors.New(strings.Join(found, "\n")), closeErr)
	}

	return closeErr
}

// overJudged judges the lines of the files that match, then runs the tool on
// them, or skips when no file matches.
func (c *checker) overJudged(ctx context.Context, what string, match func(string) bool, judge judge, name string, args ...string) error {
	files := c.matched(match)
	if len(files) == 0 {
		return inapplicable("the repository has no " + what)
	}

	return errors.Join(c.judgeLines(files, judge), c.over(ctx, what, match, name, args...))
}
