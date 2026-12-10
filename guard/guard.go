// Package guard evaluates shell commands before a coding agent executes them,
// blocking destructive git/GitHub mutations, secret-file access, hook tampering,
// and AI attribution trailers.
package guard

import (
	"slices"
	"strings"
)

// Verdict is the outcome of checking a shell command.
type Verdict struct {
	Allowed bool
	Rule    string
	Reason  string
}

// Check parses cmd (including compound commands, pipelines, subshells,
// command substitutions, shell -c strings, and eval) and returns a Verdict.
func Check(cmd string) Verdict {
	if strings.TrimSpace(cmd) == "" {
		return Verdict{Allowed: true}
	}

	return checkScript(cmd, ".", 0)
}

const maxParseDepth = 8

func checkScript(script, cwd string, depth int) Verdict {
	if depth > maxParseDepth {
		return block("parse-depth", "command nesting exceeds safety limit")
	}

	units, subs := splitScript(script)
	for _, sub := range subs {
		if v := checkScript(sub, cwd, depth+1); !v.Allowed {
			return v
		}
	}

	curDir := cwd
	for _, unit := range units {
		v, nextDir := checkUnit(unit, curDir, depth)
		if !v.Allowed {
			return v
		}

		curDir = nextDir
	}

	return Verdict{Allowed: true}
}

func checkUnit(unit cmdUnit, curDir string, depth int) (Verdict, string) {
	for _, redir := range unit.redirs {
		if v := checkRedir(redir, curDir); !v.Allowed {
			return v, curDir
		}
	}

	words := unwrapWrappers(unit.words)
	if len(words) == 0 {
		return Verdict{Allowed: true}, curDir
	}

	if words[0] == "cd" {
		return Verdict{Allowed: true}, updateDir(curDir, words[1:])
	}

	if nested, ok := extractNestedShell(words); ok {
		return checkScript(nested, curDir, depth+1), curDir
	}

	return checkCommand(words, curDir), curDir
}

func block(rule, reason string) Verdict {
	return Verdict{Allowed: false, Rule: rule, Reason: reason}
}

type redir struct {
	op     string
	target string
}

type cmdUnit struct {
	words  []string
	redirs []redir
}

// unwrapWrappers strips leading env assignments and common wrapper commands
// (env, command, builtin, nohup, nice, sudo, timeout, xargs) so rules inspect
// the actual target executable.
func unwrapWrappers(words []string) []string {
	cur := words
	for len(cur) > 0 {
		// Skip leading VAR=val assignments.
		if isEnvAssign(cur[0]) {
			cur = cur[1:]

			continue
		}

		name := baseCommand(cur[0])
		switch name {
		case "command", "builtin", "nohup":
			cur = skipFlags(cur[1:], nil)
		case "env":
			cur = skipEnvArgs(cur[1:])
		case "sudo":
			cur = skipFlags(cur[1:], []string{"-u", "-g", "-C", "-h", "-p", "-r", "-t"})
		case "nice":
			cur = skipFlags(cur[1:], []string{"-n"})
		case "timeout":
			rest := skipFlags(cur[1:], []string{"-k", "-s", "--kill-after", "--signal"})
			if len(rest) > 0 {
				// Skip duration argument.
				cur = rest[1:]
			} else {
				return nil
			}
		case "xargs":
			cur = skipFlags(cur[1:], []string{"-I", "-J", "-L", "-n", "-P", "-s", "-d", "-E", "-a", "--max-args", "--max-procs", "--replace"})
		default:
			return cur
		}
	}

	return cur
}

func skipEnvArgs(args []string) []string {
	i := 0
	for i < len(args) {
		a := args[i]
		if a == "--" {
			return args[i+1:]
		}

		if a == "-u" || a == "-C" || a == "-S" {
			i += 2

			continue
		}

		if strings.HasPrefix(a, "-") || isEnvAssign(a) {
			i++

			continue
		}

		break
	}

	return args[i:]
}

func skipFlags(args, takesVal []string) []string {
	i := 0
	for i < len(args) {
		a := args[i]
		if a == "--" {
			return args[i+1:]
		}

		if !strings.HasPrefix(a, "-") || a == "-" {
			break
		}

		if slices.Contains(takesVal, a) {
			i += 2

			continue
		}

		i++
	}

	return args[i:]
}

func isEnvAssign(word string) bool {
	eq := strings.IndexByte(word, '=')
	if eq <= 0 {
		return false
	}

	name := word[:eq]
	for i, r := range name {
		if i == 0 && (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') && r != '_' {
			return false
		}

		if (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' {
			return false
		}
	}

	return true
}

func baseCommand(word string) string {
	if _, after, ok := strings.CutLast(word, "/"); ok {
		return after
	}

	return word
}

// extractNestedShell extracts the inner script passed to sh/bash/zsh/dash -c
// or eval so it can be parsed and checked recursively.
func extractNestedShell(words []string) (string, bool) {
	if len(words) < 2 {
		return "", false
	}

	name := baseCommand(words[0])
	if name == "eval" {
		return strings.Join(words[1:], " "), true
	}

	if !slices.Contains([]string{"sh", "bash", "zsh", "dash", "ksh"}, name) {
		return "", false
	}

	for i := 1; i < len(words); i++ {
		arg := words[i]
		if arg == "--" {
			return "", false
		}

		if !strings.HasPrefix(arg, "-") {
			return "", false
		}

		if arg == "-c" || (len(arg) > 1 && !strings.HasPrefix(arg, "--") && strings.ContainsRune(arg[1:], 'c')) {
			if i+1 < len(words) {
				return words[i+1], true
			}
		}
	}

	return "", false
}

func updateDir(cwd string, args []string) string {
	for _, a := range args {
		if strings.HasPrefix(a, "-") && a != "-" {
			continue
		}

		if strings.HasPrefix(a, "/") || strings.HasPrefix(a, "~") {
			return a
		}

		if cwd == "." || cwd == "" {
			return a
		}

		return strings.TrimRight(cwd, "/") + "/" + a
	}

	return "."
}
