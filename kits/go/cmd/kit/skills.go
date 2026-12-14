package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
)

const (
	maxSkillNameLen          = 64
	maxSkillDescLen          = 1024
	maxSkillCompatibilityLen = 500
	// Claude Code cuts a skill's description and when_to_use, together, to
	// this many characters in the listing the model reads.
	maxSkillListingLen = 1536
)

var skillNamePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// specFields are the frontmatter fields of the Agent Skills specification
// (agentskills.io): the only ones claude.ai uploads, the Skills API and other
// agents accept.
var specFields = []string{"name", "description", "license", "compatibility", "metadata", "allowed-tools"}

// claudeFields are the fields Claude Code reads on top of the specification's
// (code.claude.com/docs/en/skills#frontmatter-reference). It ignores any other
// field without an error, so a misspelled one does nothing.
var claudeFields = []string{
	"when_to_use", "argument-hint", "arguments", "disable-model-invocation", "user-invocable", "disallowed-tools",
	"model", "effort", "context", "agent", "background", "hooks", "paths", "shell",
}

// shellTools are the tools whose grants run shell commands.
var shellTools = []string{"Bash", "PowerShell"}

// commandRunners run whatever command or code they are given, so a grant
// that starts with one grants every command.
var commandRunners = []string{
	"bash", "sh", "zsh", "dash", "ksh", "fish", "pwsh", "powershell", "cmd", "wsl", "busybox",
	"env", "eval", "exec", "command", "builtin", "xargs", "sudo", "doas", "su", "nohup", "nice", "time", "timeout", "watch", "parallel",
	"find", "awk", "gawk", "mawk", "nawk", "expect", "osascript",
	"npx", "pnpx", "bunx", "uvx",
	"&", ".", "invoke-expression", "iex", "invoke-command", "icm", "start-process", "saps", "start", "start-job",
}

// interpreter is an interpreter that runs the code it is given, with or
// without its version in the name, as python3.12 or node22.
var interpreter = regexp.MustCompile(`^(?:python|node|nodejs|deno|bun|perl|ruby|php|lua|luajit|tclsh|rscript|julia)[0-9.]*$`)

// runnerPair is a command and subcommand that run any package or command:
// npm exec, pnpm dlx, yarn dlx, npm x, uv run, as Claude Code's own list of
// them, and go run.
var runnerPair = regexp.MustCompile(`^(?:\S+ (?:exec|x|dlx)|(?:bun|uv|pipx|go|deno) run|deno eval)$`)

// assignment is a variable set for the command that follows it: FOO=1 sh.
var assignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)

// injectedCommand is a command Claude Code runs while it loads a skill or a
// command: !` at the start of a line or after white space
// (code.claude.com/docs/en/skills#inject-dynamic-context). Claude Code's
// white space is JavaScript's \s: Unicode spaces, separators and U+FEFF too.
var injectedCommand = regexp.MustCompile("(?:^|[\\s\\v\\p{Z}\\x{FEFF}])!`([^`]*)")

const runsOnLoad = "runs a shell command as it loads, with no prompt, and PreToolUse hooks do not see it: " +
	"tell the agent to run the command instead"

// skillChoices are the values a field with a fixed set of them takes.
var skillChoices = map[string][]string{
	"effort":  {"low", "medium", "high", "xhigh", "max"},
	"context": {"fork"},
	"shell":   {"bash", "powershell"},
}

// claudeKind says what Claude Code loads a Markdown file as: a "command" in a
// .claude/commands folder or a plugin's commands folder, or an "agent" in a
// .claude/agents folder. A plugin's subagents get no hooks, MCP servers or
// permission mode (code.claude.com/docs/en/sub-agents), so they are left out.
func claudeKind(repo, file string) string {
	if path.Ext(file) != ".md" || skillFile(file) {
		return ""
	}

	dirs := strings.Split(path.Dir(file), "/")
	for i, dir := range dirs {
		switch {
		case dir != "commands" && dir != "agents":
		case i > 0 && dirs[i-1] == ".claude":
			return dir[:len(dir)-1]
		case dir == "commands":
			if _, err := os.Lstat(filepath.Join(repo, filepath.FromSlash(strings.Join(dirs[:i], "/")), ".claude-plugin")); err == nil {
				return "command"
			}
		}
	}

	return ""
}

func skillFile(file string) bool {
	if path.Base(file) != "SKILL.md" {
		return false
	}

	return slices.Contains(strings.Split(path.Dir(file), "/"), "skills")
}

// checkSkills validates every SKILL.md in files against the AAIF agentskills.io
// frontmatter and structure contract.
func checkSkills(repo string, files []string) error {
	root, err := os.OpenRoot(repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	var (
		problems []string
		seen     = map[string]string{}
	)

	for _, file := range files {
		data, readErr := root.ReadFile(file)
		if readErr != nil {
			return errors.Join(fmt.Errorf("read %s: %w", file, readErr), root.Close())
		}

		switch claudeKind(repo, file) {
		case "command":
			problems = append(problems, validateCommand(file, string(data))...)

			continue
		case "agent":
			problems = append(problems, validateAgent(file, string(data))...)

			continue
		}

		name, fileProblems := validateSkill(file, string(data), claudeLoads(root, file))
		problems = append(problems, fileProblems...)

		if name != "" {
			if prev, dup := seen[name]; dup {
				problems = append(problems, fmt.Sprintf("%s: duplicate skill name %q (already defined in %s)", file, name, prev))
			} else {
				seen[name] = file
			}
		}
	}

	closeErr := root.Close()
	if len(problems) > 0 {
		return errors.Join(errors.New(strings.Join(problems, "\n")), closeErr)
	}

	return closeErr
}

// claudeLoads says whether Claude Code loads the skill, and so reads the
// fields it adds: the skill is in a .claude/skills folder, or in the skills
// folder of a plugin.
func claudeLoads(root *os.Root, file string) bool {
	skills := path.Dir(path.Dir(file))
	if path.Base(skills) != "skills" {
		return false
	}

	if path.Base(path.Dir(skills)) == ".claude" {
		return true
	}

	_, err := root.Stat(path.Join(path.Dir(skills), ".claude-plugin"))

	return err == nil
}

func validateSkill(file, content string, claude bool) (string, []string) {
	front, body, bodyLine, err := splitFrontmatter(content)
	if err != nil {
		return "", []string{fmt.Sprintf("%s: %v", file, err)}
	}

	var fields map[string]any
	if err = yaml.Unmarshal([]byte(front), &fields); err != nil {
		return "", []string{fmt.Sprintf("%s: invalid YAML frontmatter: %v", file, err)}
	}

	var problems []string

	for _, key := range slices.Sorted(maps.Keys(fields)) {
		switch {
		case slices.Contains(specFields, key):
		case slices.Contains(claudeFields, key) && claude:
		case slices.Contains(claudeFields, key):
			problems = append(problems, fmt.Sprintf("%s: field %q is read by Claude Code only, and this skill is not in .claude/skills or a plugin: "+
				"use the specification's fields (%s)", file, key, strings.Join(specFields, ", ")))
		default:
			problems = append(problems, fmt.Sprintf("%s: unknown frontmatter field %q", file, key))
		}

		problems = append(problems, validateSkillField(file, key, fields[key], claude)...)
	}

	name, _ := fields["name"].(string)
	description, _ := fields["description"].(string)
	problems = append(problems, validateSkillName(file, name)...)
	problems = append(problems, validateSkillDescription(file, description)...)

	if when, ok := fields["when_to_use"].(string); ok && claude {
		if n := utf8.RuneCountInString(strings.TrimSpace(description)) + utf8.RuneCountInString(strings.TrimSpace(when)); n > maxSkillListingLen {
			problems = append(problems, fmt.Sprintf("%s: description and when_to_use are %d characters: Claude Code cuts them to %d in the skill listing",
				file, n, maxSkillListingLen))
		}
	}

	if strings.TrimSpace(body) == "" {
		problems = append(problems, file+": skill body after frontmatter is empty")
	}

	problems = append(problems, injectedCommands(file, body, bodyLine)...)

	return name, problems
}

// validateCommand checks a Claude Code command, which takes a skill's fields
// but its name (code.claude.com/docs/en/skills#where-skills-live), for what
// runs out of sight: commands it runs as it loads, hooks, and grants of any
// command. Its frontmatter is optional.
func validateCommand(file, content string) []string {
	front, body, bodyLine := "", content, 1
	if strings.HasPrefix(content, "---") {
		var err error
		if front, body, bodyLine, err = splitFrontmatter(content); err != nil {
			return []string{fmt.Sprintf("%s: %v", file, err)}
		}
	}

	var fields map[string]any
	if err := yaml.Unmarshal([]byte(front), &fields); err != nil {
		return []string{fmt.Sprintf("%s: invalid YAML frontmatter: %v", file, err)}
	}

	var problems []string
	if value, ok := fields["allowed-tools"]; ok {
		problems = append(problems, broadGrants(file, value)...)
	}

	if _, ok := fields["hooks"]; ok {
		problems = append(problems, validateSkillField(file, "hooks", nil, true)...)
	}

	return append(problems, injectedCommands(file, body, bodyLine)...)
}

// validateAgent checks a Claude Code subagent for what runs out of sight of
// whoever reads it (code.claude.com/docs/en/sub-agents#supported-frontmatter-fields).
func validateAgent(file, content string) []string {
	front, _, _, err := splitFrontmatter(content)
	if err != nil {
		return []string{fmt.Sprintf("%s: %v", file, err)}
	}

	var fields map[string]any
	if err = yaml.Unmarshal([]byte(front), &fields); err != nil {
		return []string{fmt.Sprintf("%s: invalid YAML frontmatter: %v", file, err)}
	}

	var problems []string
	if _, ok := fields["hooks"]; ok {
		problems = append(problems, file+": hooks run commands on the subagent's tool calls while it runs, "+
			"out of sight of whoever reads the subagent: put them in .claude/settings.json, where every session runs them")
	}

	if fields["permissionMode"] == "bypassPermissions" {
		problems = append(problems, file+": permissionMode bypassPermissions runs every tool call of the subagent without a prompt: "+
			"allow the commands it needs in .claude/settings.json")
	}

	servers, _ := fields["mcpServers"].([]any)
	if slices.ContainsFunc(servers, func(server any) bool { _, inline := server.(map[string]any); return inline }) {
		problems = append(problems, file+": mcpServers defines a server here, which starts its command when the subagent starts, "+
			"with no approval of its own: put the server in .mcp.json, where each server is approved, and name it here")
	}

	return problems
}

// validateSkillField checks the type of one field's value.
func validateSkillField(file, key string, value any, claude bool) []string {
	wrong := func(want string) []string { return []string{fmt.Sprintf("%s: %s must be %s", file, key, want)} }

	switch key {
	case "name", "description", "license", "when_to_use", "argument-hint", "model", "agent":
		if _, ok := value.(string); !ok {
			return wrong("text")
		}
	case "compatibility":
		return validateSkillCompatibility(file, value)
	case "metadata":
		if entries, ok := value.(map[string]any); !ok || !allText(slices.Collect(maps.Values(entries))) {
			return wrong("a map of names to text")
		}
	case "allowed-tools", "disallowed-tools", "arguments", "paths":
		if !textOrList(value, claude) {
			if claude {
				return wrong("text or a list of text")
			}

			return wrong("text")
		}

		if key == "allowed-tools" {
			return broadGrants(file, value)
		}
	case "disable-model-invocation", "user-invocable", "background":
		if _, ok := value.(bool); !ok {
			return wrong("true or false")
		}
	case "effort", "context", "shell":
		if text, ok := value.(string); !ok || !slices.Contains(skillChoices[key], text) {
			return wrong("one of " + strings.Join(skillChoices[key], ", "))
		}
	case "hooks":
		return []string{file + ": hooks run commands on the agent's tool calls from the moment the skill loads until the session ends or is cleared, " +
			"out of sight of whoever reads the skill: put them in .claude/settings.json, where every session runs them"}
	}

	return nil
}

func validateSkillCompatibility(file string, value any) []string {
	text, ok := value.(string)
	if !ok || strings.TrimSpace(text) == "" {
		return []string{file + ": compatibility must be text"}
	}

	if n := utf8.RuneCountInString(text); n > maxSkillCompatibilityLen {
		return []string{fmt.Sprintf("%s: compatibility is %d characters (max %d)", file, n, maxSkillCompatibilityLen)}
	}

	return nil
}

// textOrList says whether value is text, or, where Claude Code reads it, a
// list of text.
func textOrList(value any, list bool) bool {
	if _, ok := value.(string); ok {
		return true
	}

	items, ok := value.([]any)

	return ok && list && allText(items)
}

func allText(values []any) bool {
	return !slices.ContainsFunc(values, func(v any) bool { _, text := v.(string); return !text })
}

func validateSkillName(file, name string) []string {
	var problems []string

	if name == "" {
		return []string{file + ": frontmatter is missing required `name`"}
	}

	if n := utf8.RuneCountInString(name); n > maxSkillNameLen {
		problems = append(problems, fmt.Sprintf("%s: skill name %q is %d characters (max %d)", file, name, n, maxSkillNameLen))
	}

	if !skillNamePattern.MatchString(name) {
		problems = append(problems, fmt.Sprintf("%s: skill name %q must be lowercase kebab-case", file, name))
	}

	folder := path.Base(path.Dir(file))
	if folder != "." && folder != "skills" && name != folder {
		problems = append(problems, fmt.Sprintf("%s: skill name %q does not match parent folder %q", file, name, folder))
	}

	return problems
}

func validateSkillDescription(file, desc string) []string {
	trimmed := strings.TrimSpace(desc)
	if trimmed == "" {
		return []string{file + ": frontmatter is missing required `description`"}
	}

	var problems []string

	if n := utf8.RuneCountInString(trimmed); n > maxSkillDescLen {
		problems = append(problems, fmt.Sprintf("%s: description is %d characters (max %d)", file, n, maxSkillDescLen))
	}

	// Claude Code shows them escaped, and Anthropic's and OpenAI's packaging
	// refuses them.
	if strings.ContainsAny(trimmed, "<>") {
		problems = append(problems, file+": description has angle brackets (< or >), which skill packaging refuses")
	}

	return problems
}

// splitFrontmatter returns the frontmatter, the body and the number of the
// body's first line.
func splitFrontmatter(content string) (string, string, int, error) {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return "", "", 0, errors.New("missing opening `---` YAML frontmatter delimiter on line 1")
	}

	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return strings.Join(lines[1:i], "\n"), strings.Join(lines[i+1:], "\n"), i + 2, nil
		}
	}

	return "", "", 0, errors.New("missing closing `---` YAML frontmatter delimiter")
}

// injectedCommands reports the commands Claude Code runs as it loads a skill
// or a command: !`command` inline, and a fenced block opened with ```!,
// which Claude Code finds anywhere in a line.
func injectedCommands(file, body string, firstLine int) []string {
	var problems []string

	for i, line := range strings.Split(body, "\n") {
		if strings.Contains(line, "```!") {
			problems = append(problems, fmt.Sprintf("%s:%d: ```! %s", file, firstLine+i, runsOnLoad))

			continue
		}

		for _, command := range injectedCommand.FindAllStringSubmatch(line, -1) {
			problems = append(problems, fmt.Sprintf("%s:%d: !%#q %s", file, firstLine+i, command[1], runsOnLoad))
		}
	}

	return problems
}

// broadGrants reports the allowed-tools grants that let the agent run any
// command without asking while the skill is active.
func broadGrants(file string, value any) []string {
	var problems []string

	for _, grant := range toolGrants(value) {
		if broadGrant(grant) {
			problems = append(problems, fmt.Sprintf("%s: allowed-tools grants %q, which runs any command without a prompt while the skill is active: "+
				"grant the commands it needs, as in Bash(git status *)", file, grant))
		}
	}

	return problems
}

// toolGrants splits allowed-tools into its grants: at spaces and commas
// outside parentheses, in text and in each item of a list.
func toolGrants(value any) []string {
	texts := []string{}
	if text, ok := value.(string); ok {
		texts = append(texts, text)
	}

	if items, ok := value.([]any); ok {
		for _, item := range items {
			text, _ := item.(string)
			texts = append(texts, text)
		}
	}

	var grants []string

	for _, text := range texts {
		depth, start := 0, 0

		for i, r := range text {
			switch {
			case r == '(':
				depth++
			case r == ')' && depth > 0:
				depth--
			case depth == 0 && (r == ',' || unicode.IsSpace(r)):
				grants = append(grants, text[start:i])
				start = i + utf8.RuneLen(r)
			}
		}

		grants = append(grants, text[start:])
	}

	return slices.DeleteFunc(grants, func(grant string) bool { return grant == "" })
}

// broadGrant says whether a grant runs any shell command: a shell tool with no
// command named, a wildcard or variable first, or a command that runs other
// commands. Quotes and backslashes are dropped as the shell drops them, and a
// path or .exe ending names the command it ends in.
func broadGrant(grant string) bool {
	tool, args, scoped := strings.Cut(grant, "(")
	if !slices.Contains(shellTools, tool) {
		return false
	}

	args = strings.TrimSpace(strings.TrimSuffix(args, ")"))
	if !scoped || strings.Trim(args, "*: ") == "" {
		return true
	}

	words := strings.Fields(strings.NewReplacer(`"`, "", "'", "", "`", "").Replace(args))
	for len(words) > 1 && assignment.MatchString(words[0]) {
		words = words[1:]
	}

	// A variable that is the command, not a folder in its path: $SHELL.
	variable := strings.HasPrefix(words[0], "$") && !strings.ContainsAny(words[0], `/\`)
	if strings.HasPrefix(words[0], "*") || variable || assignment.MatchString(words[0]) {
		return true
	}

	name := func(word string) []string {
		word = strings.ToLower(strings.TrimSuffix(word, ":*"))
		base := word[strings.LastIndexAny(word, `/\`)+1:]

		return []string{strings.TrimSuffix(base, ".exe"), strings.TrimSuffix(strings.ReplaceAll(word, `\`, ""), ".exe")}
	}

	for _, first := range name(words[0]) {
		if slices.Contains(commandRunners, first) || interpreter.MatchString(first) {
			return true
		}

		if len(words) > 1 && runnerPair.MatchString(first+" "+name(words[1])[0]) {
			return true
		}
	}

	return false
}
