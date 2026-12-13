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
)

// A suppression is a comment that turns a tool's finding off inside the file it
// is in, where a review of the tool's configuration never sees it. Where the
// configuration can hold an exception for one file, the comment is refused and
// the message names that place. Where it cannot, the comment must name what it
// turns off and say why. gitleaks and hadolint are told to read none of theirs.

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
		"zizmor ignore", "zizmor.yml"))

	bufIgnore = eachLine(refused(regexp.MustCompile(`buf:lint:ignore\b`),
		"buf lint ignore", "lint.ignore_only in buf.yaml"))

	// rumdl reads markdownlint's comments as well as its own.
	markdownIgnore = outsideCode(refused(regexp.MustCompile(`<!--\s*(?:rumdl|markdownlint)-(?:disable|configure-file)`),
		"Markdown lint ignore", "per-file-ignores in .rumdl.toml"))
)

var (
	codeFence = regexp.MustCompile("^\\s*(```|~~~)")
	codeSpan  = regexp.MustCompile("`[^`]*`")
)

// outsideCode judges the lines of a Markdown file outside its code blocks and
// code spans, where a comment is text and turns nothing off.
func outsideCode(problem func(line string) string) judge {
	return func(lines []string) map[int]string {
		found := map[int]string{}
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

			if fence != "" {
				continue
			}

			if p := problem(codeSpan.ReplaceAllString(line, "")); p != "" {
				found[i] = p
			}
		}

		return found
	}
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

	d := shellcheckDisable.FindStringSubmatch(directive)
	if d == nil {
		return ""
	}

	if !shellcheckCodes.MatchString(d[1]) || strings.TrimSpace(reason) == "" {
		return "shellcheck disable directive: name the codes and the reason, as in # shellcheck disable=SC2086 # why"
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
