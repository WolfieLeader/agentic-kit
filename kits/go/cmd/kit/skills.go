package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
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

// shellTools are the tools whose grants run shell commands: Monitor runs its
// commands under Bash's rules (code.claude.com/docs/en/tools-reference#monitor-tool).
var shellTools = []string{"Bash", "PowerShell", "Monitor"}

// commandRunners run whatever command or code they are given: a PowerShell
// grant that starts with one grants every command, and a Bash grant that
// starts with one runs what the program after it runs.
var commandRunners = []string{
	"bash", "sh", "zsh", "dash", "ksh", "fish", "tcsh", "csh", "ash", "mksh", "xonsh", "nu",
	"pwsh", "powershell", "cmd", "wsl", "busybox", "script", "tmux", "ssh", "source",
	"env", "eval", "exec", "command", "builtin", "xargs", "sudo", "doas", "su", "nohup", "nice", "time", "timeout", "caffeinate", "parallel",
	"awk", "gawk", "mawk", "nawk", "expect", "osascript", "tsx", "ts-node",
	"npx", "pnpx", "bunx", "uvx",
	"&", ".", "invoke-expression", "iex", "invoke-command", "icm", "start-process", "saps", "start", "start-job",
}

// promptingCommands run no command a rule with a * after their name lets
// through without a prompt: the read-only commands, which run nothing
// (code.claude.com/docs/en/permissions#read-only-commands), and find and the
// exec wrappers, whose commands a prefix rule never approves
// (code.claude.com/docs/en/permissions#exec-wrappers-and-find-actions).
var promptingCommands = []string{
	"ls", "cat", "echo", "pwd", "head", "tail", "grep", "wc", "which", "diff", "stat", "du", "cd",
	"find", "watch", "setsid", "ionice", "flock",
}

// runsWhatFollows take, next, the subcommand, script, package or command to
// run, so a wildcard there in a PowerShell grant, after any options, grants
// every command: git -c core.fsmonitor=<command> runs one, and package
// managers and environment runners run any script, package or command. An
// empty word is any word, such as the workspace yarn workspace <name> runs in.
var runsWhatFollows = [][]string{
	{"git"},
	{"npm"},
	{"pnpm"},
	{"yarn"},
	{"uv"},
	{"yarn", "workspace", ""},
	{"npm", "run"},
	{"pnpm", "run"},
	{"yarn", "run"},
	{"uv", "tool", "run"},
	{"devbox", "run"},
	{"poetry", "run"},
	{"conda", "run"},
	{"pixi", "run"},
	{"nix", "develop", "-c"},
	{"docker", "run"},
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

// jsSpace is a character of JavaScript's \s, the white space of Claude Code's
// patterns: Unicode spaces, separators and U+FEFF too.
const jsSpace = `[\s\v\p{Z}\x{FEFF}]`

// injectedCommand is a command Claude Code runs while it loads a skill or a
// command: !` at the start of a line or after white space
// (code.claude.com/docs/en/skills#inject-dynamic-context).
var injectedCommand = regexp.MustCompile("(?:^|" + jsSpace + ")!`([^`]*)")

// frontmatterOpening opens frontmatter for Claude Code: `---` at the very
// start of the file and white space to the end of the line.
var frontmatterOpening = regexp.MustCompile(`^---` + jsSpace + `*\n`)

const runsOnLoad = "runs a shell command as it loads, with no prompt, and PreToolUse hooks do not see it: " +
	"tell the agent to run the command instead"

// brokenLink is the problem with a link to nothing in the repository.
const brokenLink = "links to no file in the repository, and no check reads what agents read there: put the file in the repository"

// grantingModes are the permission modes a subagent can set that grant it
// more than the session it runs in, and what each does
// (code.claude.com/docs/en/sub-agents#permission-modes,
// code.claude.com/docs/en/permission-modes). default, its alias manual, and
// dontAsk grant nothing more.
var grantingModes = map[string]string{
	"acceptEdits": "edits files and runs mkdir, touch, rm, rmdir, mv, cp and sed in the working directory without a prompt",
	"auto":        "runs the commands a classifier approves without a prompt",
	"plan": "runs the shell commands a classifier approves without a prompt where auto mode is available, " +
		"and every planning command where bypass permissions are",
	"bypassPermissions": "runs every tool call without a prompt in Claude Code before v2.1.267",
}

// skillPluginParts are what a skill folder that is also a plugin starts on its
// own, from a file in the folder or a field of its manifest. Its MCP servers
// are approved one by one, as those of .mcp.json are, and its monitors do not
// load (code.claude.com/docs/en/plugins/loading#trust-check-and-component-limits-for-repository-plugins).
var skillPluginParts = []struct{ file, field, problem string }{
	{"hooks/hooks.json", "hooks", "the skill folder loads as a plugin, and its hooks run commands on the agent's tool calls, " +
		"out of sight of whoever reads the skill: put them in .claude/settings.json, where every session runs them"},
	{".lsp.json", "lspServers", "the skill folder loads as a plugin, and its language servers start their commands with no approval of their own, " +
		"out of sight of whoever reads the skill: ship them in a plugin people install"},
}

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
// Names match in any letter case, as macOS and Windows open them.
func claudeKind(repo, file string) string {
	if !strings.EqualFold(path.Ext(file), ".md") || skillFile(file) {
		return ""
	}

	dirs := strings.Split(path.Dir(file), "/")
	for i, dir := range dirs {
		dir = strings.ToLower(dir)

		switch {
		case dir != "commands" && dir != "agents":
		case i > 0 && strings.EqualFold(dirs[i-1], ".claude"):
			return dir[:len(dir)-1]
		case dir == "commands" && hasEntry(repo, strings.Join(dirs[:i], "/"), ".claude-plugin"):
			return "command"
		}
	}

	return ""
}

// skillFile says whether a file is a SKILL.md in a skills folder, in any
// letter case.
func skillFile(file string) bool {
	return strings.EqualFold(path.Base(file), "SKILL.md") && inFolder(path.Dir(file), "skills")
}

// inFolder says whether a path has a folder of one of the names, in any
// letter case.
func inFolder(dir string, names ...string) bool {
	return slices.ContainsFunc(strings.Split(dir, "/"), func(part string) bool {
		return slices.ContainsFunc(names, func(name string) bool { return strings.EqualFold(part, name) })
	})
}

// hasEntry says whether a folder of the repository holds an entry of the
// name, in any letter case.
func hasEntry(repo, dir, name string) bool {
	entries, err := os.ReadDir(filepath.Join(repo, filepath.FromSlash(dir)))

	return err == nil && slices.ContainsFunc(entries, func(entry os.DirEntry) bool { return strings.EqualFold(entry.Name(), name) })
}

// checkSkills validates the skills, commands and subagents among names, the
// files and links of a repository and the names files take through linked
// folders, and what the plugin manifests among them point Claude Code at. A
// file is read where its name points, and checked once for each thing it is
// loaded as, under the first of its names.
func checkSkills(repo string, names []string) error {
	root, err := os.OpenRoot(repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	own := projectScripts(repo, names)
	kinds, problems := skillKinds(repo, root, names, own)
	targets := map[string]string{}
	claude := map[string]bool{}

	for _, name := range names {
		if _, ok := kinds[name]; !ok {
			continue
		}

		target, inside := resolve(repo, name)
		if !inside {
			problems = append(problems, name+": "+brokenLink)

			continue
		}

		targets[name] = target
		claude[target] = claude[target] || kinds[name] == "claude skill"
	}

	checked := map[string]bool{}
	seen := map[string]string{}

	for _, name := range names {
		target, ok := targets[name]
		key := strings.TrimPrefix(kinds[name], "claude ") + " " + target

		if !ok || checked[key] {
			continue
		}

		checked[key] = true

		data, readErr := root.ReadFile(target)
		if readErr != nil {
			return errors.Join(fmt.Errorf("read %s: %w", name, readErr), root.Close())
		}

		switch kinds[name] {
		case "command":
			problems = append(problems, validateCommand(name, string(data), own)...)
		case "agent":
			problems = append(problems, validateAgent(name, string(data))...)
		default:
			skill, fileProblems := validateSkill(name, string(data), claude[target], own)
			problems = append(problems, fileProblems...)

			if prev, dup := seen[skill]; dup {
				problems = append(problems, fmt.Sprintf("%s: duplicate skill name %q (already defined in %s)", name, skill, prev))
			} else if skill != "" {
				seen[skill] = name
			}
		}
	}

	closeErr := root.Close()
	if len(problems) > 0 {
		return errors.Join(errors.New(strings.Join(problems, "\n")), closeErr)
	}

	return closeErr
}

// skillKinds says what Claude Code and other agents load each of names as: a
// "skill", a "claude skill" Claude Code loads and reads its own fields of, a
// "command", or an "agent". Plugin manifests add what they point at, and
// report what they define or start out of sight.
func skillKinds(repo string, root *os.Root, names []string, own scripts) (map[string]string, []string) {
	kinds := map[string]string{}

	var problems []string

	for _, name := range names {
		switch kind := claudeKind(repo, name); {
		case skillFile(name) && claudeLoads(repo, name):
			kinds[name] = "claude skill"
		case skillFile(name):
			kinds[name] = "skill"
		case kind != "":
			kinds[name] = kind
		}
	}

	for _, name := range names {
		if pluginManifest(name) {
			problems = append(problems, readPlugin(repo, root, name, names, kinds, own)...)
		}
	}

	return kinds, problems
}

// pluginManifest says whether a file is the manifest that makes the folder
// above its .claude-plugin folder a plugin.
func pluginManifest(file string) bool {
	return strings.EqualFold(path.Base(file), "plugin.json") && strings.EqualFold(path.Base(path.Dir(file)), ".claude-plugin")
}

// readPlugin reads a plugin manifest (code.claude.com/docs/en/plugins-reference):
// it marks the command files and skills the manifest points at, and a
// SKILL.md at the plugin's root, which loads as the plugin's one skill when
// nothing else names skills and is checked as one either way, checks the
// commands it defines inline, and
// refuses what a skill folder that loads as a plugin starts on its own.
func readPlugin(repo string, root *os.Root, manifest string, names []string, kinds map[string]string, own scripts) []string {
	target, inside := resolve(repo, manifest)
	if !inside {
		return []string{manifest + ": " + brokenLink}
	}

	data, err := root.ReadFile(target)
	if err != nil {
		return []string{fmt.Sprintf("%s: %v", manifest, err)}
	}

	var fields map[string]any
	if err = json.Unmarshal(data, &fields); err != nil {
		return []string{fmt.Sprintf("%s: invalid JSON: %v", manifest, err)}
	}

	// What the manifest names is found where it points, whichever name a file
	// there is listed under.
	plugin := path.Dir(path.Dir(manifest))
	commands, skills, home := resolveAll(repo, pluginPaths(plugin, fields["commands"])), resolveAll(repo, pluginPaths(plugin, fields["skills"])), resolveAll(repo, []string{plugin})

	for _, name := range names {
		command, skill := strings.EqualFold(path.Ext(name), ".md"), strings.EqualFold(path.Base(name), "SKILL.md")
		if !command && !skill {
			continue
		}

		target, inside := resolve(repo, name)
		if !inside {
			continue
		}

		if command && slices.ContainsFunc(commands, func(dir string) bool { _, in := within(dir, target); return in || target == dir }) {
			kinds[name] = "command"
		}

		if skill && (slices.Contains(home, path.Dir(target)) ||
			slices.ContainsFunc(skills, func(dir string) bool { return path.Dir(target) == dir || path.Dir(path.Dir(target)) == dir })) {
			kinds[name] = "claude skill"
		}
	}

	return append(inlineCommands(manifest, fields["commands"], own), skillPluginProblems(plugin, manifest, fields, names)...)
}

// skillPluginProblems refuses what a skill folder that loads as a plugin, one
// in a .claude/skills folder (code.claude.com/docs/en/skills#where-skills-live),
// starts on its own.
func skillPluginProblems(plugin, manifest string, fields map[string]any, names []string) []string {
	if dirs := strings.Split(plugin, "/"); len(dirs) < 3 || !strings.EqualFold(dirs[len(dirs)-2], "skills") || !strings.EqualFold(dirs[len(dirs)-3], ".claude") {
		return nil
	}

	var problems []string

	for _, part := range skillPluginParts {
		for _, file := range names {
			if strings.EqualFold(file, path.Join(plugin, part.file)) {
				problems = append(problems, file+": "+part.problem)
			}
		}

		if _, set := fields[part.field]; set {
			problems = append(problems, fmt.Sprintf("%s: %s: %s", manifest, part.field, part.problem))
		}
	}

	return problems
}

// pluginPaths returns the repository paths a manifest field names inside the
// plugin: one path, a list of them, or the source of each command a map
// defines. Claude Code loads no path outside the plugin.
func pluginPaths(plugin string, value any) []string {
	var named []any

	switch value := value.(type) {
	case string:
		named = []any{value}
	case []any:
		named = value
	case map[string]any:
		for _, entry := range value {
			command, _ := entry.(map[string]any)
			named = append(named, command["source"])
		}
	}

	var paths []string

	for _, item := range named {
		if text, ok := item.(string); ok && filepath.IsLocal(path.Clean(text)) {
			paths = append(paths, path.Join(plugin, path.Clean(text)))
		}
	}

	return paths
}

// inlineCommands checks the commands a manifest defines in place, as it
// checks a command file, and the tools it lets each run.
func inlineCommands(manifest string, value any, own scripts) []string {
	commands, _ := value.(map[string]any)

	var problems []string

	for _, name := range slices.Sorted(maps.Keys(commands)) {
		command, _ := commands[name].(map[string]any)
		where := fmt.Sprintf("%s commands.%s", manifest, name)

		if content, ok := command["content"].(string); ok {
			problems = append(problems, validateCommand(where, content, own)...)
		}

		if tools, ok := command["allowedTools"]; ok {
			problems = append(problems, broadGrants(where, tools, func(word string) bool { return own(manifest, word) })...)
		}
	}

	return problems
}

// scripts says whether a command word of a grant in a file names a script of
// the project, whose text, reviewed with the skill, says what it runs.
type scripts func(file, word string) bool

// dependencyFolders hold what package managers install: their files are no
// script of the project's.
var dependencyFolders = []string{"node_modules", ".venv", "venv", "vendor", "bower_components"}

// projectScripts returns what says whether a word of a grant names the
// project's own script: a regular file the repository lists, with no link on
// its path, outside dependencyFolders.
func projectScripts(repo string, names []string) scripts {
	listed := map[string]bool{}
	for _, name := range names {
		listed[name] = true
	}

	return func(file, word string) bool {
		name, ok := scriptPath(repo, file, word)
		if !ok || !listed[name] || slices.ContainsFunc(strings.Split(strings.ToLower(name), "/"), func(part string) bool {
			return slices.Contains(dependencyFolders, part)
		}) {
			return false
		}

		target, inside := resolve(repo, name)
		info, err := os.Lstat(filepath.Join(repo, name))

		return inside && target == name && err == nil && info.Mode().IsRegular()
	}
}

// scriptPath returns the repository name a command word of a grant in a file
// names by its path: from the repository's root, where the session starts,
// or from the folder Claude Code puts for ${CLAUDE_SKILL_DIR},
// ${CLAUDE_PROJECT_DIR} or ${CLAUDE_PLUGIN_ROOT} in a Bash rule
// (code.claude.com/docs/en/skills#available-string-substitutions).
func scriptPath(repo, file, word string) (string, bool) {
	word = strings.ReplaceAll(word, `\`, "")
	dir, rest := ".", word

	if after, ok := strings.CutPrefix(word, "${CLAUDE_SKILL_DIR}/"); ok {
		dir, rest = path.Dir(file), after
	} else if after, ok := strings.CutPrefix(word, "${CLAUDE_PROJECT_DIR}/"); ok {
		rest = after
	} else if after, ok := strings.CutPrefix(word, "${CLAUDE_PLUGIN_ROOT}/"); ok {
		dir, rest = pluginRoot(repo, file), after
	} else if !strings.Contains(word, "/") || strings.HasPrefix(word, "/") || strings.HasPrefix(word, "~") || strings.HasPrefix(word, "$") {
		return "", false
	}

	name := path.Join(dir, rest)

	return name, dir != "" && filepath.IsLocal(name)
}

// pluginRoot returns the folder of the plugin a file is in, or "".
func pluginRoot(repo, file string) string {
	for dir := path.Dir(file); dir != "." && dir != "/"; dir = path.Dir(dir) {
		if hasEntry(repo, dir, ".claude-plugin") {
			return dir
		}
	}

	return ""
}

// grantedScripts returns the repository names of the files a skill's or
// command's allowed-tools let it run by their path.
func grantedScripts(repo, file, content string) []string {
	fields, _, _, err := frontmatter(content)
	if err != nil {
		return nil
	}

	var names []string

	for _, grant := range toolGrants(fields["allowed-tools"]) {
		tool, args, scoped := strings.Cut(grant, "(")
		if args = strings.TrimSpace(strings.TrimSuffix(args, ")")); !scoped || !slices.Contains(shellTools, tool) || strings.Trim(args, "*: ") == "" {
			continue
		}

		if name, ok := scriptPath(repo, file, grantWords(args, tool == "PowerShell")[0]); ok && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}

	return names
}

// resolveAll resolves the names that point into the repository.
func resolveAll(repo string, names []string) []string {
	var targets []string

	for _, name := range names {
		if target, inside := resolve(repo, name); inside {
			targets = append(targets, target)
		}
	}

	return targets
}

// claudeLoads says whether Claude Code loads the skill, and so reads the
// fields it adds: the skill is in a .claude/skills folder, or in the skills
// folder of a plugin.
func claudeLoads(repo, file string) bool {
	skills := path.Dir(path.Dir(file))
	if !strings.EqualFold(path.Base(skills), "skills") {
		return false
	}

	return strings.EqualFold(path.Base(path.Dir(skills)), ".claude") || hasEntry(repo, path.Dir(skills), ".claude-plugin")
}

func validateSkill(file, content string, claude bool, own scripts) (string, []string) {
	injected := injectedCommands(file, content)

	fields, body, _, err := frontmatter(content)
	if err != nil {
		return "", append([]string{fmt.Sprintf("%s: %v", file, err)}, injected...)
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

		problems = append(problems, validateSkillField(file, key, fields[key], claude, own)...)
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

	return name, append(problems, injected...)
}

// validateCommand checks a Claude Code command, which takes a skill's fields
// but its name (code.claude.com/docs/en/skills#where-skills-live), for what
// runs out of sight: commands it runs as it loads, hooks, and grants of any
// command. Its frontmatter is optional: without it, the whole file is the
// command.
func validateCommand(file, content string, own scripts) []string {
	injected := injectedCommands(file, content)

	fields, _, found, err := frontmatter(content)

	switch {
	case !found:
		return injected
	case err != nil:
		return append([]string{fmt.Sprintf("%s: %v", file, err)}, injected...)
	}

	var problems []string
	if value, ok := fields["allowed-tools"]; ok {
		problems = append(problems, broadGrants(file, value, func(word string) bool { return own(file, word) })...)
	}

	if _, ok := fields["hooks"]; ok {
		problems = append(problems, validateSkillField(file, "hooks", nil, true, own)...)
	}

	return append(problems, injected...)
}

// validateAgent checks a Claude Code subagent for what runs out of sight of
// whoever reads it (code.claude.com/docs/en/sub-agents#supported-frontmatter-fields).
// A file with no frontmatter is documentation kept beside the subagents, which
// Claude Code does not load (code.claude.com/docs/en/sub-agents#subagent-files-claude-code-skips).
func validateAgent(file, content string) []string {
	fields, _, found, err := frontmatter(content)

	switch {
	case !found:
		return nil
	case err != nil:
		return []string{fmt.Sprintf("%s: %v", file, err)}
	}

	var problems []string
	if _, ok := fields["hooks"]; ok {
		problems = append(problems, file+": hooks run commands on the subagent's tool calls while it runs, "+
			"out of sight of whoever reads the subagent: put them in .claude/settings.json, where every session runs them")
	}

	if mode, ok := fields["permissionMode"]; ok && mode != "default" && mode != "manual" && mode != "dontAsk" {
		effect, known := grantingModes[fmt.Sprint(mode)]
		if !known {
			effect = "runs in a mode Claude Code does not document"
		}

		problems = append(problems, fmt.Sprintf("%s: with permissionMode %v, the subagent %s: leave it unset, or set default or dontAsk, "+
			"and allow the commands it needs in .claude/settings.json", file, mode, effect))
	}

	if servers, ok := fields["mcpServers"]; ok {
		if names, list := servers.([]any); !list || !allText(names) {
			problems = append(problems, file+": mcpServers is not a list of server names, and a server defined here starts its command "+
				"when the subagent starts, with no approval of its own: put the server in .mcp.json, where each server is approved, and name it here")
		}
	}

	return problems
}

// validateSkillField checks the type of one field's value.
func validateSkillField(file, key string, value any, claude bool, own scripts) []string {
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
			return broadGrants(file, value, func(word string) bool { return own(file, word) })
		}
	case "disable-model-invocation", "user-invocable", "background":
		if !boolean(value) {
			return wrong("true or false, or yes, no, on, off, 1 or 0")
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

// boolean says whether Claude Code reads a value as true or false: a YAML
// boolean, or yes, no, on, off, 1 or 0 in any letter case
// (code.claude.com/docs/en/skills#frontmatter-reference).
func boolean(value any) bool {
	switch value := value.(type) {
	case bool:
		return true
	case int:
		return value == 0 || value == 1
	case string:
		return slices.Contains([]string{"true", "false", "yes", "no", "on", "off", "1", "0"}, strings.ToLower(value))
	}

	return false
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

// frontmatter reads a skill, command or subagent as Claude Code reads it: its
// frontmatter opens with `---` at the very start, after a byte order mark,
// and ends at the next `---`, inside a line too, with the pattern
// ^---\s*\n([\s\S]*?)---\s*\n? in Claude Code 2.1.346
// (code.claude.com/docs/en/skills#frontmatter-reference). found says whether
// the file opens with frontmatter that ends: Claude Code reads any other file
// whole as the body. A `---` inside a line ends the frontmatter where whoever
// reads the YAML sees it go on, so it is refused.
func frontmatter(content string) (fields map[string]any, body string, found bool, err error) {
	text := strings.TrimPrefix(content, "\uFEFF")

	opening := frontmatterOpening.FindStringIndex(text)
	if opening == nil {
		return nil, text, false, errors.New("missing opening `---` YAML frontmatter delimiter on line 1")
	}

	end := strings.Index(text[opening[1]:], "---")
	if end < 0 {
		return nil, text, false, errors.New("missing closing `---` YAML frontmatter delimiter")
	}

	end += opening[1]
	body = text[end+len("---"):]

	if line, _, _ := strings.Cut(body, "\n"); text[end-1] != '\n' || strings.TrimSpace(line) != "" {
		return nil, body, true, fmt.Errorf("line %d: the `---` inside the line ends the frontmatter for Claude Code, which reads the rest as the body: "+
			"keep `---` out of the frontmatter", strings.Count(text[:end], "\n")+1)
	}

	if err = yaml.Unmarshal([]byte(text[opening[1]:end]), &fields); err != nil {
		return nil, body, true, fmt.Errorf("invalid YAML frontmatter: %w", err)
	}

	return fields, body, true, nil
}

// injectedCommands reports the commands Claude Code runs as it loads a skill
// or a command: !`command` inline, and a fenced block opened with ```!,
// which Claude Code finds anywhere in a line. The whole file is read, its
// frontmatter too, so that no reading of where the body starts hides one.
func injectedCommands(file, content string) []string {
	var problems []string

	for i, line := range strings.Split(strings.TrimPrefix(content, "\uFEFF"), "\n") {
		if strings.Contains(line, "```!") {
			problems = append(problems, fmt.Sprintf("%s:%d: ```! %s", file, i+1, runsOnLoad))

			continue
		}

		for _, command := range injectedCommand.FindAllStringSubmatch(line, -1) {
			problems = append(problems, fmt.Sprintf("%s:%d: !%#q %s", file, i+1, command[1], runsOnLoad))
		}
	}

	return problems
}

// broadGrants reports the allowed-tools grants that let the agent run
// commands nobody named without asking while the skill is active. script
// says whether a command word of a grant names the project's own script.
func broadGrants(file string, value any, script func(word string) bool) []string {
	var problems []string

	for _, grant := range toolGrants(value) {
		if reason := broadGrant(grant, script); reason != "" {
			problems = append(problems, fmt.Sprintf("%s: allowed-tools grants %q without a prompt while the skill is active, %s: "+
				"grant the project's script by its path, as in Bash(${CLAUDE_PROJECT_DIR}/scripts/check.sh *), or the exact command, as in Bash(npm run lint)", file, grant, reason))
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

// broadGrant says how a grant lets the agent run commands nobody named, or
// returns "" when it does not. A Bash or Monitor grant passes only when it is
// an exact command that leaves no program reading the code it runs from its
// input: Claude Code 2.1.346 matches a command without its here-document, so
// Bash(python3) runs python3 <<'EOF' with any code in it, though a rule with
// no * matches one exact command (code.claude.com/docs/en/permissions#wildcard-patterns),
// and that writes no file its input fills; the project's own script, with any
// arguments, named through a folder Claude Code puts in the rule; one of
// promptingCommands; or a * after one of reviewedSubcommands. A PowerShell
// grant is broad when it names a shell, interpreter or runner, or puts its *
// where the script, package or command a runner runs goes. Words are read as
// the shell reads them, and a path or .exe ending names the command it ends
// in.
func broadGrant(grant string, script func(word string) bool) string {
	tool, args, scoped := strings.Cut(grant, "(")
	if !slices.Contains(shellTools, tool) {
		return ""
	}

	args = strings.TrimSpace(strings.TrimSuffix(args, ")"))
	if !scoped || strings.Trim(args, "*: ") == "" {
		return "and it runs any command"
	}

	words := grantWords(args, tool == "PowerShell")

	// A variable that is the command, not a folder in its path: $SHELL.
	variable := strings.HasPrefix(words[0], "$") && !strings.ContainsAny(words[0], `/\`)
	if strings.ContainsAny(words[0], "*?") || variable || assignment.MatchString(words[0]) {
		return "and it runs any command"
	}

	switch {
	case tool == "PowerShell":
		return powerShellGrant(words)
	case !slices.ContainsFunc(words, func(word string) bool { return strings.Contains(word, "*") }):
		return readsCode(words, script)
	default:
		return wildcardGrant(words, script)
	}
}

// grantWords returns the words of a grant's command, as the shell reads them,
// with no variables set before the command and Bash(npm:*) as Bash(npm *).
func grantWords(args string, powerShell bool) []string {
	words := slices.Concat(shellCommands(args, "", powerShell)...)
	for len(words) > 1 && assignment.MatchString(words[0]) {
		words = words[1:]
	}

	if last, ok := strings.CutSuffix(words[len(words)-1], ":*"); ok {
		words = slices.DeleteFunc(append(words[:len(words)-1], last, "*"), func(word string) bool { return word == "" })
	}

	return words
}

// shellCommands returns the words of each command in a command line, as the
// shell reads them: quotes group text into one word and are dropped, $'…'
// turns its escapes into the characters they stand for, as \x73 into s, and
// a byte of ends outside quotes ends a command. In Bash a backslash takes the
// character after it as text and a backtick is dropped; in PowerShell, whose
// paths a backslash separates, a backtick takes the character after it.
func shellCommands(line, ends string, powerShell bool) [][]string {
	var (
		commands [][]string
		words    []string
		word     strings.Builder
		open     bool
	)

	endWord := func() {
		if open {
			words, open = append(words, word.String()), false
			word.Reset()
		}
	}

	for i := 0; i < len(line); i++ {
		switch c := line[i]; {
		case strings.IndexByte(ends, c) >= 0:
			if endWord(); len(words) > 0 {
				commands, words = append(commands, words), nil
			}
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			endWord()
		case (c == '\\' && !powerShell || c == '`' && powerShell) && strings.HasPrefix(line[i+1:], "\n"):
			// A line break after it joins the lines.
			i++
		default:
			i, open = quoted(&word, line, i, powerShell), true
		}
	}

	if endWord(); len(words) > 0 {
		commands = append(commands, words)
	}

	return commands
}

// quoted adds to word the text at i: a character, one a backslash escapes (in
// PowerShell, a backtick), or a quoted string, and returns where it ends.
func quoted(word *strings.Builder, line string, i int, powerShell bool) int {
	switch c := line[i]; {
	case c == '\\' && !powerShell, c == '`' && powerShell:
		if i+1 < len(line) {
			word.WriteByte(line[i+1])
		}

		return i + 1
	case c == '`':
		return i
	case c == '\'':
		end := strings.IndexByte(line[i+1:], '\'')
		if end < 0 {
			end = len(line) - i - 1
		}

		word.WriteString(line[i+1 : i+1+end])

		return i + 1 + end
	case c == '$' && !powerShell && strings.HasPrefix(line[i+1:], "'"):
		return ansiQuoted(word, line, i+2)
	case c == '"', c == '$' && !powerShell && strings.HasPrefix(line[i+1:], `"`):
		return doubleQuoted(word, line, i+1+strings.IndexByte(line[i:], '"'), powerShell)
	}

	word.WriteByte(line[i])

	return i
}

// doubleQuoted adds to word the text of a double-quoted string that starts
// at start, and returns where the string ends. In Bash a backslash takes $,
// `, ", \ or a line break after it as text and a backtick is dropped; in
// PowerShell a backtick takes the character after it.
func doubleQuoted(word *strings.Builder, line string, start int, powerShell bool) int {
	for i := start; i < len(line); i++ {
		switch c := line[i]; {
		case c == '"':
			return i
		case c == '`' && powerShell, c == '\\' && !powerShell && i+1 < len(line) && strings.IndexByte("$`\"\\\n", line[i+1]) >= 0:
			if i++; i < len(line) && line[i] != '\n' {
				word.WriteByte(line[i])
			}
		case c != '`':
			word.WriteByte(c)
		}
	}

	return len(line)
}

// ansiQuoted adds to word the text of a $'…' string that starts at start,
// with its escapes turned into the characters they stand for, and returns
// where the string ends.
func ansiQuoted(word *strings.Builder, line string, start int) int {
	rest := line[start:]
	for rest != "" && rest[0] != '\'' {
		value, _, tail, err := strconv.UnquoteChar(rest, '\'')

		switch {
		case strings.HasPrefix(rest, `\"`):
			value, tail = '"', rest[2:]
		case err != nil:
			value, tail = rune(rest[0]), rest[1:]
		}

		word.WriteRune(value)
		rest = tail
	}

	return len(line) - len(rest)
}

// wildcardGrant says what a grant with a * lets the agent run, or returns ""
// for the project's own script, a command of promptingCommands and a * after
// a subcommand of reviewedSubcommands.
func wildcardGrant(words []string, script func(string) bool) string {
	names := commandNames(words[0])

	switch {
	case !byName(words[0]) && !ownScript(words[0], script):
		return unreviewed(words[0], script)
	case slices.ContainsFunc(names, runsCode) || len(words) > 1 && runnerPair.MatchString(names[0]+" "+commandNames(words[1])[0]) ||
		!byName(words[0]) && slices.Contains(frameworkRunners, names[0]):
		return "and " + words[0] + " runs any code or command its arguments name"
	case !byName(words[0]) || slices.ContainsFunc(names, func(name string) bool { return slices.Contains(promptingCommands, name) }) ||
		reviewedSubcommand(words):
		return ""
	}

	return "and its * stands for any argument of " + words[0] + ", which the kit allows only after a subcommand it knows runs " +
		"no program and writes no file its arguments name"
}

// systemFolders hold the programs a path names by their name: /usr/bin/git is
// git.
var systemFolders = []string{"/bin", "/sbin", "/usr/bin", "/usr/sbin", "/usr/local/bin", "/opt/homebrew/bin"}

// byName says whether a command word names its program by name: a word with
// no folder, or a path into a system folder. Any other path names a file.
func byName(word string) bool {
	word = strings.ReplaceAll(word, `\`, "")

	return !strings.Contains(word, "/") || slices.Contains(systemFolders, path.Dir(word))
}

// anchors are the variables Claude Code puts a folder in, in a Bash rule of
// allowed-tools (code.claude.com/docs/en/skills#available-string-substitutions),
// so a path that starts with one names the same file from any working
// directory.
var anchors = []string{"${CLAUDE_PROJECT_DIR}/", "${CLAUDE_SKILL_DIR}/", "${CLAUDE_PLUGIN_ROOT}/"}

// ownScript says whether a command word names the project's own script
// through one of anchors. A path from the working directory names another
// file after a cd, in the same command or, in the main session, an earlier
// one (code.claude.com/docs/en/tools-reference#what-persists-between-commands).
func ownScript(word string, script func(string) bool) bool {
	return slices.ContainsFunc(anchors, func(anchor string) bool { return strings.HasPrefix(word, anchor) }) && script(word)
}

// unreviewed says that a grant names a file that is not the project's script,
// or names the script from the working directory.
func unreviewed(word string, script func(string) bool) string {
	if script(word) {
		return "and " + word + " names the script from the working directory, which a cd before it changes, so it may run another file"
	}

	return "and " + word + " is no regular file the repository lists, or one in a dependency's folder, so nobody reviews what it runs"
}

// inputNames are the words that name a program's input.
var inputNames = []string{"-", "/dev/stdin", "/dev/fd/0", "/proc/self/fd/0"}

// namesInput says whether a word names a program's input: alone, as the value
// after =, or as the value of a short option in the same word, as
// -f/dev/stdin and the -f- and -i- that name a file of code or a patch, not
// the -d- of cut, whose - is text.
func namesInput(word string) bool {
	_, value, _ := strings.Cut(word, "=")
	names := []string{word, value}

	if len(word) > 2 && word[0] == '-' && word[1] != '-' && (word[2] == '/' || slices.Contains([]string{"-f-", "-i-", "-E-"}, word)) {
		names = append(names, word[2:])
	}

	return slices.ContainsFunc(names, func(name string) bool { return name != "" && slices.Contains(inputNames, path.Clean(name)) })
}

// inputReader is a program that runs the code or commands it reads from its
// input when nothing else names them.
type inputReader struct {
	// code are the options whose value is the code it runs, files those
	// whose value is a file of it, done those after which it reads no code,
	// as a listing, and live those that make it read its input all the same.
	code, files, done, live []string
	// operands is how many words, right after the program and none an
	// option, name what it runs: a script, or a database and its SQL. With 0,
	// none do.
	operands int
	// shell says that its code is a command line, which is checked as one,
	// and anyCase that its options match in any letter case.
	shell, anyCase bool
}

var (
	shellReader = inputReader{code: []string{"-c"}, operands: 1, shell: true}
	codeReader  = inputReader{
		code: []string{"-c", "-e", "-E", "-r", "-p", "-m", "--eval", "--print"}, files: []string{"-f", "--file"},
		done: []string{"-V", "-h"}, live: []string{"-i", "--interactive", "-a"}, operands: 1,
	}
	powerShellReader = inputReader{code: []string{"-c", "-command"}, files: []string{"-f", "-file"}, operands: 1, shell: true, anyCase: true}
	sqlReader        = inputReader{code: []string{"-e", "--execute"}, done: []string{"-V"}}
	mongoReader      = inputReader{code: []string{"--eval"}, operands: 1}
)

// inputReaders are the programs that run the code or commands they read from
// their input, which a here-document fills, unless an option or operand
// names them: shells, interpreters, REPLs, database clients, editors,
// debuggers and schedulers. interpreter names more, as codeReader.
var inputReaders = map[string]inputReader{
	"bash": shellReader, "sh": shellReader, "zsh": shellReader, "dash": shellReader, "ksh": shellReader, "fish": shellReader,
	"tcsh": shellReader, "csh": shellReader, "ash": shellReader, "mksh": shellReader, "xonsh": shellReader, "nu": shellReader,
	"pwsh": powerShellReader, "powershell": powerShellReader,
	"cmd": {code: []string{"/c", "/k"}, shell: true, anyCase: true}, "wsl": {code: []string{"-e", "--exec", "--"}, shell: true},
	"su": {code: []string{"-c", "--command"}, shell: true}, "script": {code: []string{"-c", "--command"}, shell: true},
	"source": {operands: 1}, ".": {operands: 1},
	"expect": {code: []string{"-c"}, files: []string{"-f"}, operands: 1}, "osascript": {code: []string{"-e"}, operands: 1},
	"tsx": codeReader, "ts-node": codeReader,
	"r": {code: []string{"-e"}, files: []string{"-f", "--file"}}, "irb": {}, "jshell": {}, "ghci": {code: []string{"-e"}},
	"sqlite3": {operands: 2}, "duckdb": {code: []string{"-c"}, operands: 2},
	"psql":  {code: []string{"-c", "--command"}, files: []string{"-f", "--file"}, done: []string{"-l", "--list", "-V"}},
	"mysql": sqlReader, "mariadb": sqlReader, "mongosh": mongoReader, "mongo": mongoReader, "redis-cli": {operands: 1},
	"sqlcmd": {code: []string{"-q", "-Q"}, files: []string{"-i"}}, "clickhouse-client": {code: []string{"-q", "--query"}, files: []string{"--queries-file"}},
	"cqlsh": {code: []string{"-e", "--execute"}, files: []string{"-f", "--file"}},
	"at":    {files: []string{"-f"}, done: []string{"-l", "-r", "-d", "-c"}}, "batch": {files: []string{"-f"}}, "crontab": {done: []string{"-l"}},
	"ed": {}, "ex": {}, "vi": {}, "vim": {}, "nvim": {}, "view": {}, "gdb": {}, "lldb": {}, "ftp": {}, "sftp": {}, "parallel": {},
}

// infoOptions print a program's version or help, and it runs nothing.
var infoOptions = []string{"--version", "--help", "-version", "-help"}

// replOperands and replModules start a REPL that reads its input: deno repl,
// node inspect, python3 -m code.
var (
	replOperands = []string{"repl", "inspect", "debug"}
	replModules  = []string{"code", "pdb", "asyncio", "sqlite3", "idlelib", "IPython", "ptpython", "bpython"}
)

// frameworkRunners are the project scripts of frameworks that run any code
// their arguments name: manage.py shell -c
// (docs.djangoproject.com/en/stable/ref/django-admin/#shell), bin/rails
// runner (guides.rubyonrails.org/command_line.html), rake --execute,
// mvnw exec:exec, gradlew --init-script, artisan tinker.
var frameworkRunners = []string{"manage.py", "rails", "rake", "mvnw", "gradlew", "artisan"}

// reviewedSubcommands are the subcommands a * may follow: no option of theirs
// runs a program or writes a file the caller names
// (git-scm.com/docs/git-status, git-scm.com/docs/git-ls-files). git log, diff
// and show are not: --output=<file> writes the file, with --format's text.
// harmlessOptions are the options that may come before the subcommand.
var (
	reviewedSubcommands = map[string][]string{"git": {"status", "ls-files"}}
	harmlessOptions     = map[string][]string{"git": {"--no-pager", "-P"}}
)

// reviewedSubcommand says whether a grant's * follows a subcommand of
// reviewedSubcommands.
func reviewedSubcommand(words []string) bool {
	name := commandNames(words[0])[0]
	star := slices.IndexFunc(words, func(word string) bool { return strings.Contains(word, "*") })

	i := 1
	for i < len(words) && slices.Contains(harmlessOptions[name], words[i]) {
		i++
	}

	return i < star && slices.Contains(reviewedSubcommands[name], words[i])
}

// reader returns how a program reads the code it runs, and whether it does.
func reader(name string) (inputReader, bool) {
	if found, ok := inputReaders[name]; ok {
		return found, true
	}

	return codeReader, interpreter.MatchString(name)
}

// runsCode says whether a program runs code or commands it is given: a
// reader, a runner, or xargs.
func runsCode(name string) bool {
	_, reads := reader(name)

	return reads || slices.Contains(commandRunners, name)
}

// shellKeywords come before a command they run: if python3; then …; fi.
var shellKeywords = []string{"!", "{", "if", "then", "else", "elif", "do", "while", "until", "coproc"}

// inspected are the programs whose arguments readsCode reads, besides those
// runsCode names.
var inspected = []string{"ssh", "sed", "gsed", "tee", "sponge", "dd", "patch", "git"}

// readsCode says how a command runs a file nobody reviews, leaves a program
// reading the code it runs from its input, or runs or writes what its input
// says, or returns "": a reader given no code or script, awk or sed told to
// run a command or write a file, a program that writes its input to files,
// or one a runner, an ssh host or a shell's command line runs that way.
func readsCode(words []string, script func(string) bool) string {
	for len(words) > 1 && (assignment.MatchString(words[0]) || slices.Contains(shellKeywords, words[0])) {
		words = words[1:]
	}

	names, args := commandNames(words[0]), words[1:]
	name := names[0]

	switch {
	case !byName(words[0]) && !ownScript(words[0], script):
		return unreviewed(words[0], script)
	case slices.ContainsFunc(args, namesInput):
		return "and - or a /dev path there names its input, which a here-document the rule does not match fills with anything"
	case slices.Contains(awks, name):
		return awkRuns(args)
	case name == "sed" || name == "gsed":
		return sedRuns(args)
	}

	if writer := writesInput(name, args); writer != "" {
		return "and " + writer + " writes its input, which a here-document the rule does not match fills with anything, to files"
	}

	if found, ok := reader(name); ok {
		return found.reads(name, args, script)
	}

	switch {
	case name == "ssh":
		return remoteCommand(args, script)
	case name == "xargs":
		return appended(args, script)
	case slices.ContainsFunc(names, func(name string) bool { return slices.Contains(commandRunners, name) }) ||
		len(args) > 0 && runnerPair.MatchString(name+" "+commandNames(args[0])[0]):
		return ranCommand(args, script)
	}

	return ""
}

// ranCommand says how the command a runner runs, after the runner's options
// and their values, does what readsCode looks for: the first word that is no
// option, assignment or number, when it is a file, or the first program
// runsCode or inspected names.
func ranCommand(args []string, script func(string) bool) string {
	first := slices.IndexFunc(args, func(word string) bool {
		return !strings.HasPrefix(word, "-") && !assignment.MatchString(word) && strings.IndexAny(word, "0123456789") != 0
	})
	if first >= 0 && !byName(args[first]) {
		return readsCode(args[first:], script)
	}

	for i, word := range args {
		if slices.ContainsFunc(commandNames(word), func(name string) bool { return runsCode(name) || slices.Contains(inspected, name) }) {
			return readsCode(args[i:], script)
		}
	}

	return ""
}

// writesInput returns a command that writes what it reads from its input to
// files, or "": patch with no -i, git apply and git am with no patch file,
// tee and sponge with a file, and dd with of= and no if=. With a here-document
// the rule does not match, the agent writes any file, a granted script
// included. cp and install copy their input when - or a /dev path names it,
// which namesInput finds.
func writesInput(name string, args []string) string {
	prefixed := func(prefix string) bool {
		return slices.ContainsFunc(args, func(arg string) bool { return strings.HasPrefix(arg, prefix) })
	}

	switch name {
	case "tee", "sponge":
		if len(operands(args, nil)) > 0 {
			return name
		}
	case "dd":
		if prefixed("of=") && !prefixed("if=") {
			return name
		}
	case "patch":
		if !prefixed("-i") && !slices.ContainsFunc(args, func(arg string) bool { return isOption(arg, "--input") }) {
			return name
		}
	case "git":
		return gitWritesInput(args)
	}

	return ""
}

// gitGlobalValues are the options before git's subcommand that take the next
// word as their value (git-scm.com/docs/git#_options).
var gitGlobalValues = []string{"-C", "-c", "--git-dir", "--work-tree", "--namespace", "--config-env", "--attr-source"}

// gitApplyValues, gitAmValues and gitAmSession are the options of git apply
// and git am that take the next word as their value, and those of git am that
// go on with the patches it holds, reading none
// (git-scm.com/docs/git-apply, git-scm.com/docs/git-am).
var (
	gitApplyValues = []string{"-p", "-C", "--exclude", "--include", "--directory", "--whitespace", "--build-fake-ancestor"}
	gitAmValues    = []string{
		"-p", "-C", "--patch-format", "--exclude", "--include", "--directory", "--whitespace", "--resolvemsg", "--quoted-cr", "--empty",
	}
	gitAmSession = []string{"--continue", "-r", "--resolved", "--skip", "--abort", "--quit", "--show-current-patch", "--retry", "--allow-empty"}
)

// gitWritesInput returns git apply or git am when git's arguments give it no
// patch file, so it reads the patches it applies from its input, or "".
func gitWritesInput(args []string) string {
	i := 0
	for i < len(args) && strings.HasPrefix(args[i], "-") {
		if slices.Contains(gitGlobalValues, args[i]) {
			i++
		}

		i++
	}

	if i >= len(args) {
		return ""
	}

	rest := args[i+1:]

	switch {
	case args[i] == "apply" && len(operands(rest, gitApplyValues)) == 0:
		return "git apply"
	case args[i] == "am" && len(operands(rest, gitAmValues)) == 0 && !slices.ContainsFunc(rest, func(arg string) bool {
		return slices.ContainsFunc(gitAmSession, func(option string) bool { return isOption(arg, option) })
	}):
		return "git am"
	}

	return ""
}

// operands returns the words of args that are no option and no option's
// value, given the options that take the next word as their value.
func operands(args, values []string) []string {
	var found []string

	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "--":
			return append(found, args[i+1:]...)
		case arg == "-" || !strings.HasPrefix(arg, "-"):
			found = append(found, arg)
		case !strings.Contains(arg, "=") && slices.ContainsFunc(values, func(option string) bool { return isOption(arg, option) }):
			i++
		}
	}

	return found
}

// isOption says whether a word is an option, alone or with its value after =,
// or a long option's abbreviation, as getopt_long and git read --dir for
// --directory.
func isOption(word, option string) bool {
	name, _, _ := strings.Cut(word, "=")

	return name == option || strings.HasPrefix(name, "--") && len(name) > 2 && strings.HasPrefix(option, name)
}

// reads says how a reader given args reads the code it runs from its input,
// or returns "".
func (r inputReader) reads(name string, args []string, script func(string) bool) string {
	reason := "and " + name + " reads the code it runs from its input, which a here-document the rule does not match fills with anything"

	for i, arg := range args {
		option, value, attached := strings.Cut(arg, "=")
		after := args[i+1:]

		if attached {
			after = []string{value}
		}

		if r.anyCase {
			option = strings.ToLower(option)
		}

		switch {
		case slices.Contains(r.live, option), option == "-m" && len(after) > 0 && slices.Contains(replModules, after[0]):
			return reason
		case slices.Contains(r.code, option) && r.shell:
			if len(after) == 0 {
				return reason
			}

			return commandLine(after, script)
		case slices.Contains(r.code, option), slices.Contains(r.done, option), slices.Contains(infoOptions, option):
			return ""
		case slices.Contains(r.files, option):
			if len(after) == 0 {
				return reason
			}

			return ""
		}
	}

	operands := slices.IndexFunc(args, func(arg string) bool { return strings.HasPrefix(arg, "-") })
	if operands < 0 {
		operands = len(args)
	}

	if r.operands > 0 && operands >= r.operands && !slices.Contains(replOperands, args[0]) {
		return ""
	}

	return reason
}

// commandLine says how a shell's command line runs a file nobody reviews or
// leaves a program reading code from its input, or returns "".
func commandLine(words []string, script func(string) bool) string {
	for _, command := range shellCommands(strings.Join(words, " "), "|;&\n()", false) {
		if reason := readsCode(command, script); reason != "" {
			return reason
		}
	}

	return ""
}

// sshValues and xargsValues are the options of ssh and xargs whose value is
// the next word.
var (
	sshValues   = strings.Fields("-B -b -c -D -E -e -F -I -i -J -L -l -m -O -o -P -p -Q -R -S -W -w")
	xargsValues = strings.Fields("-a -E -d -L -n -P -s")
)

// remoteCommand says how ssh runs what its input says: with no command, the
// host's shell reads it.
func remoteCommand(args []string, script func(string) bool) string {
	i := 0
	for i < len(args) && strings.HasPrefix(args[i], "-") {
		if slices.Contains(sshValues, args[i]) {
			i++
		}

		i++
	}

	if i+1 >= len(args) {
		return "and with no command ssh runs the host's shell, which reads what a here-document the rule does not match fills its input with"
	}

	return commandLine(args[i+1:], script)
}

// appended says how xargs runs what its input says: in place of a replace
// string, or as words after its command's, which is a * there. With no
// command it runs echo.
func appended(args []string, script func(string) bool) string {
	i := 0
	for i < len(args) && strings.HasPrefix(args[i], "-") {
		if slices.ContainsFunc([]string{"-I", "-i", "-J", "--replace"}, func(option string) bool { return strings.HasPrefix(args[i], option) }) {
			return "and xargs puts the words of its input, which a here-document the rule does not match fills, in its command"
		}

		if slices.Contains(xargsValues, args[i]) {
			i++
		}

		i++
	}

	if i >= len(args) {
		return ""
	}

	if reason := wildcardGrant(append(slices.Clone(args[i:]), "*"), script); reason != "" {
		return "and xargs adds the words of its input, which a here-document the rule does not match fills, to " + args[i] + "'s"
	}

	return ""
}

// powerShellGrant says how a PowerShell grant runs any command: it names a
// shell, interpreter or runner, or puts its * where the script, package or
// command a runner runs goes.
func powerShellGrant(words []string) string {
	for _, first := range commandNames(words[0]) {
		if slices.Contains(commandRunners, first) || interpreter.MatchString(first) ||
			len(words) > 1 && runnerPair.MatchString(first+" "+commandNames(words[1])[0]) {
			return "and " + words[0] + " runs any code or command it is given"
		}
	}

	if !slices.ContainsFunc(words, func(word string) bool { return strings.Contains(word, "*") }) {
		return ""
	}

	if runner := wildcardFollows(words); runner != "" {
		return "and its * stands for the script, package or command " + runner + " runs"
	}

	return ""
}

// commandNames returns the names a word of a grant runs: the name its path
// ends in, and the one it ends in once backslashes are dropped, as the shell
// drops them in s\h. Both are in lower case and without .exe.
func commandNames(word string) []string {
	word = strings.ToLower(word)
	unescaped := strings.ReplaceAll(word, `\`, "")

	return []string{
		strings.TrimSuffix(word[strings.LastIndexAny(word, `/\`)+1:], ".exe"),
		strings.TrimSuffix(path.Base(unescaped), ".exe"),
	}
}

// wildcardFollows returns a grant's first words when they are a command of
// runsWhatFollows and a wildcard stands for what it runs, or "": the first
// word after them that is not an option is a wildcard, or an option comes
// first, whose value may be the word taken for what it runs, as . in git -C .
// *.
func wildcardFollows(words []string) string {
	for _, command := range runsWhatFollows {
		if len(words) <= len(command) || !slices.EqualFunc(words[:len(command)], command, func(word, name string) bool {
			return name == "" || commandNames(word)[0] == name
		}) {
			continue
		}

		rest := words[len(command):]
		next := slices.IndexFunc(rest, func(word string) bool { return !strings.HasPrefix(word, "-") })

		if next >= 0 && strings.HasPrefix(rest[next], "*") ||
			strings.HasPrefix(rest[0], "-") && slices.ContainsFunc(rest, func(word string) bool { return strings.Contains(word, "*") }) {
			return strings.Join(words[:len(command)], " ")
		}
	}

	return ""
}
