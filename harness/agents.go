package harness

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)

const (
	agentsFile = "AGENTS.md"
	claudeMD   = "CLAUDE.md"

	// claudeImport is the line of a CLAUDE.md that loads AGENTS.md. Claude
	// Code reads AGENTS.md on its own only when there is no CLAUDE.md, and
	// not in every session; an import works in all of them, and Claude Code
	// reads the file once (code.claude.com/docs/en/memory#agents-md).
	claudeImport = "@" + agentsFile

	sectionBegin = "<!-- agentic-kit:begin. " + Marker + " -->"
	sectionEnd   = "<!-- agentic-kit:end -->"
	// beginPrefix finds the section that any version of the kit wrote.
	beginPrefix = "<!-- agentic-kit:begin"
)

// agentsSection renders the kit's section of AGENTS.md, markers included:
// what every agent reads on every turn, so only what it needs.
func agentsSection(p *Project, owned []string) []byte {
	var b strings.Builder

	line := func(s string) { b.WriteString(s + "\n") }

	line(sectionBegin)
	line("## Agentic kit")
	line("")
	line("### Commands")
	line("")
	line("- `go tool kit check -fast -quiet`: the offline checks that read files. Run it after each change.")
	line("- `go tool kit check`: every offline check, the tests too. The pre-push hook runs it.")
	line("- `go tool kit fix`: the safe mechanical fixes.")
	line("- `go tool kit sync`: rewrite the kit's files after a change to `" + ProjectFile + "`.")
	line("- `go tool kit hooks`: write the git hooks, and install the kit that the agent hooks run, once per clone.")
	line("")
	line("### Rules")
	line("")
	line("- The kit writes " + codeList(owned) + ", the section of this file between the `agentic-kit` markers, " +
		"and the entries of `" + claudeSettingsFile + "` and `" + mcpFile + "` that their `" + manifestKey + "` key counts and names. " +
		"Do not edit them: change `" + ProjectFile + "` and run `go tool kit sync`. `kit check` fails when one differs. " +
		"Add the project's own entries after the kit's.")
	line("- Claude Code v2.1.332 or later. Before v2.1.295 a guard that fails to run lets the call through " +
		"(code.claude.com/docs/en/hooks#block-the-action-when-a-hook-fails), and before v2.1.332 a skill's injected commands skip it " +
		"(code.claude.com/docs/en/hooks#preskillshellcommand).")
	line("- No comment turns a check off. An exception goes in `" + ProjectFile + "`, names what it lifts, and says why.")
	line("- When `agent-guard` blocks a command, do what its message says instead. Rewording a command until the guard lets it pass is not a fix.")
	line("- When a stop hands back a failing `kit check`, fix the cause, or say plainly that the check is red and why you stop.")
	line("- Commits: Conventional Commits, no AI attribution, never on `main`. The `commit-msg` hook checks them.")
	line("- Pull requests: one that changes a workflow, the agents' settings, `" + ProjectFile + "`, a lockfile or a migration needs the `" + CriticalLabel + "` label, which the owner adds after reading it.")

	for _, k := range p.Kits {
		if len(k.Picks) == 0 {
			continue
		}

		line("")
		line("### " + k.Name + " picks")
		line("")
		line("One pick per job. The linter refuses what a pick replaces, and its message names the pick.")
		line("")

		for _, pick := range k.Picks {
			line("- " + pick.Job + ": " + pick.Use + ".")
		}
	}

	line("")
	line("### Codex")
	line("")
	line("Codex runs the guard only before shell commands, and runs the command when the guard fails to start. " +
		"Do not read secret files (`.env`, keys, credentials) with any tool, and do not edit files under `.git`.")
	line(sectionEnd)

	return []byte(b.String())
}

func codeList(paths []string) string {
	quoted := make([]string, len(paths))
	for i, p := range paths {
		quoted[i] = "`" + p + "`"
	}

	return strings.Join(quoted, ", ")
}

// errNoSection says that AGENTS.md has no kit section.
var errNoSection = errors.New("no section")

// splitSection finds the kit's section in an AGENTS.md: the text before it,
// the section with its markers and the newline after the end marker, and the
// text after. It refuses markers out of order or more than one section.
func splitSection(text []byte) (before, section, after []byte, err error) {
	begins, ends := bytes.Count(text, []byte(beginPrefix)), bytes.Count(text, []byte(sectionEnd))

	switch {
	case begins == 0 && ends == 0:
		return text, nil, nil, errNoSection
	case begins != 1 || ends != 1:
		return nil, nil, nil, fmt.Errorf("%s has %d begin and %d end markers of the kit's section, and needs one of each: remove the extra ones",
			agentsFile, begins, ends)
	}

	start := bytes.Index(text, []byte(beginPrefix))
	stop := bytes.Index(text, []byte(sectionEnd)) + len(sectionEnd)

	if stop < start {
		return nil, nil, nil, fmt.Errorf("%s has the end marker of the kit's section before its begin marker", agentsFile)
	}

	if start > 0 && text[start-1] != '\n' {
		return nil, nil, nil, fmt.Errorf("%s: the kit's begin marker must start a line", agentsFile)
	}

	if stop < len(text) && text[stop] == '\n' {
		stop++
	}

	return text[:start], text[start:stop], text[stop:], nil
}

// withSection returns the AGENTS.md with the kit's section in place: where
// it was, or after the project's text.
func withSection(have, section []byte) ([]byte, error) {
	before, _, after, err := splitSection(have)

	switch {
	case errors.Is(err, errNoSection) && len(bytes.TrimSpace(have)) == 0:
		return section, nil
	case errors.Is(err, errNoSection):
		return append(append(bytes.TrimRight(before, "\n"), "\n\n"...), section...), nil
	case err != nil:
		return nil, err
	}

	return append(append(bytes.Clone(before), section...), after...), nil
}

// importsAgents reports whether a CLAUDE.md loads AGENTS.md: a line that is
// the import alone.
func importsAgents(text []byte) bool {
	for line := range strings.Lines(string(text)) {
		if strings.TrimSpace(line) == claudeImport {
			return true
		}
	}

	return false
}
