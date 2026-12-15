package typescript

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// Decisions is the folder of the files the rules files are rendered from:
// decisions/<set>.txt renders rules/<set>.yaml. A decisions file holds one
// line per rule, sorted or not:
//
//	rule-name = base,library: Why the rule is on, for these layers.
//	rule-name - Why the rule is off.
//	    options: ...      (an indented line is copied under the rule above)
//	$NAME := A reason several rules share, written $NAME in a reason.
//	# A comment, copied to the top of the rules file.
//
// $TS:2377 in a reason stands for the compiler reporting the same thing as
// TS2377.
const Decisions = "decisions"

var (
	macroLine = regexp.MustCompile(`^\$(\w+) := (.+)$`)
	ruleLine  = regexp.MustCompile(`^([\w@/-]+) (=|-) (.+)$`)
	tsCode    = regexp.MustCompile(`\$TS:(\d+)`)
	unknown   = regexp.MustCompile(`\$[A-Z]`)
	// needsQuotes matches a reason YAML would not read back as plain text.
	needsQuotes = regexp.MustCompile("^[`'\"@&*!|>%{\\[]|: | #")
)

// decision is one rule of a decisions file.
type decision struct {
	on, why, off string
	extra        []string
}

// RenderDecisions renders the rules file of a set from its decisions file.
func RenderDecisions(set string, src []byte) ([]byte, error) {
	var header []string

	macros := map[string]string{}
	decided := map[string]*decision{}

	var last *decision

	for line := range strings.Lines(string(src)) {
		line = strings.TrimRight(line, "\n")

		switch m, r := macroLine.FindStringSubmatch(line), ruleLine.FindStringSubmatch(line); {
		case strings.TrimSpace(line) == "":
		case strings.HasPrefix(line, "#"):
			header = append(header, line)
		case strings.HasPrefix(line, "    ") && last != nil:
			last.extra = append(last.extra, line)
		case m != nil:
			macros[m[1]] = m[2]
		case r == nil:
			return nil, fmt.Errorf("%s.txt: not a decision: %s", set, line)
		case decided[r[1]] != nil:
			return nil, fmt.Errorf("%s.txt: %s is decided twice", set, r[1])
		case r[2] == "=":
			layers, why, _ := strings.Cut(r[3], ": ")
			last = &decision{on: strings.ReplaceAll(layers, ",", ", "), why: why}
			decided[r[1]] = last
		default:
			last = &decision{off: r[3]}
			decided[r[1]] = last
		}
	}

	tool := ToolOxlint
	if set == "effect-tsgo" {
		tool = ToolEffect
	}

	lines := slices.Concat(header, []string{"plugin: " + set, `tool: "` + tool + `"`, "rules:"})
	expand := expander(macros)

	for _, name := range slices.Sorted(maps.Keys(decided)) {
		d := decided[name]
		lines = append(lines, "  "+name+":")

		var reason string

		var err error
		if d.off != "" {
			reason, err = expand(d.off)
			lines = append(lines, "    off: "+quote(reason))
		} else {
			reason, err = expand(d.why)
			lines = append(lines, "    on: ["+d.on+"]", "    why: "+quote(reason))
		}

		if err != nil {
			return nil, fmt.Errorf("%s.txt: %s: %w", set, name, err)
		}

		for _, extra := range d.extra {
			if extra, err = expand(extra); err != nil {
				return nil, fmt.Errorf("%s.txt: %s: %w", set, name, err)
			}

			lines = append(lines, extra)
		}
	}

	return []byte(strings.Join(lines, "\n") + "\n"), nil
}

// expander replaces $TS codes and the file's shared reasons, longest name
// first, so $TASTE is not read as $TAS.
func expander(macros map[string]string) func(string) (string, error) {
	names := slices.SortedFunc(maps.Keys(macros), func(a, b string) int {
		return cmp.Or(len(b)-len(a), strings.Compare(a, b))
	})

	return func(s string) (string, error) {
		s = tsCode.ReplaceAllString(s, "TypeScript reports it as TS$1 under the kit's compiler options, so the rule only repeats the compiler.")
		for _, name := range names {
			s = strings.ReplaceAll(s, "$"+name, macros[name])
		}

		if unknown.MatchString(s) {
			return "", fmt.Errorf("no shared reason for %s", unknown.FindString(s))
		}

		return s, nil
	}
}

// quote writes a reason as YAML text: single-quoted when plain text would
// not read back the same. A reason already in single quotes is unquoted
// first.
func quote(s string) string {
	if len(s) > 1 && s[0] == '\'' && s[len(s)-1] == '\'' {
		s = strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}

	if needsQuotes.MatchString(s) {
		return "'" + strings.ReplaceAll(s, "'", "''") + "'"
	}

	return s
}
