package harness

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strconv"
	"strings"

	"github.com/WolfieLeader/agentic-kit/guard"
)

const (
	claudeSettingsFile = ".claude/settings.json"
	settingsSchema     = "https://json.schemastore.org/claude-code-settings.json"

	// guardCommand and stopCommand are the kit's commands that the hooks run.
	guardCommand = "guard --grep-skips-ignored"
	stopCommand  = "hook-stop"

	// guardTimeout is the guard's budget in seconds, as guard/README.md
	// wires it: it walks at most 20,000 entries for a recursive search.
	guardTimeout = 10
	// stopTimeout is the Stop hook's budget in seconds. kit check -fast reads
	// files only and takes 2.3 s on the kit's own repository; a Stop hook that
	// times out lets the turn end.
	stopTimeout = 120

	blockOnFailure    = "block"
	continueOnFailure = "continue"

	// blockExit blocks the call; warnExit is an error the agent shows and
	// goes on (code.claude.com/docs/en/hooks#exit-code-output).
	blockExit = 2
	warnExit  = 1
)

type claudeFile struct {
	Comment          string           `json:"//"`
	Schema           string           `json:"$schema"`
	Attribution      claudeAttributes `json:"attribution"`
	ClaudeMdExcludes []string         `json:"claudeMdExcludes"`
	Permissions      claudeRules      `json:"permissions"`
	Hooks            claudeHooks      `json:"hooks"`
}

// claudeAttributes turns off what Claude Code adds to commits and pull
// requests. The object form, not false: false needs v2.1.281, and an older
// version skips the whole file that holds it, hooks and all
// (code.claude.com/docs/en/settings-reference#attribution).
type claudeAttributes struct {
	Commit     string `json:"commit"`
	PR         string `json:"pr"`
	SessionURL bool   `json:"sessionUrl"`
}

type claudeRules struct {
	Allow []string `json:"allow,omitempty"`
	Ask   []string `json:"ask,omitempty"`
	Deny  []string `json:"deny"`
}

type claudeHooks struct {
	PreToolUse           []hookGroup `json:"PreToolUse"`
	PreSkillShellCommand []hookGroup `json:"PreSkillShellCommand"`
	Stop                 []hookGroup `json:"Stop"`
}

type hookGroup struct {
	Matcher string `json:"matcher,omitempty"`
	Hooks   []hook `json:"hooks"`
}

// hook is a command hook (code.claude.com/docs/en/hooks#command-hook-fields).
type hook struct {
	Type      string   `json:"type"`
	Command   string   `json:"command"`
	Args      []string `json:"args,omitempty"`
	Timeout   int      `json:"timeout"`
	OnFailure string   `json:"onFailure"`
}

// KitBinary is where kit sync and kit hooks put the kit, in git's common
// folder, for the agent hooks to run.
const KitBinary = "agentic-kit/bin/kit"

// kitCommand is the shell command of a hook that runs the kit binary in
// git's common folder, which every worktree of a clone shares
// (git-scm.com/docs/git-rev-parse#Documentation/git-rev-parse.txt---git-common-dir).
// It runs no go command, so neither a broken go.mod nor a go.work above
// the project can stop it, and it starts in milliseconds. at is the git
// option that finds the repository. Without the binary it says the one
// command that installs it, and exits with missing: 2 blocks the call.
func kitCommand(at string, missing int, command string) string {
	return `kit="$(git ` + at + `rev-parse --path-format=absolute --git-common-dir 2>/dev/null)/` + KitBinary + `"; ` +
		`[ -x "$kit" ] || { echo "agentic-kit: the kit the hooks run is not installed in this clone: run go tool kit hooks" >&2; exit ` + strconv.Itoa(missing) + `; }; ` +
		`exec "$kit" ` + command
}

// claudeHook is a hook that runs the kit in the project of the session:
// Claude Code sets CLAUDE_PROJECT_DIR for every hook, and the session may
// be in a folder below (code.claude.com/docs/en/hooks#reference-scripts-by-path).
// Shell form: it needs the shell to find the binary.
func claudeHook(timeout, missing int, onFailure, command string) hook {
	return hook{
		Type:      "command",
		Command:   kitCommand(`-C "$CLAUDE_PROJECT_DIR" `, missing, command),
		Timeout:   timeout,
		OnFailure: onFailure,
	}
}

func claudeSettings(p *Project) ([]byte, error) {
	// --grep-skips-ignored: Claude Code's grep is an embedded ugrep that
	// skips what .gitignore lists (guard/README.md).
	guard := []hook{claudeHook(guardTimeout, blockExit, blockOnFailure, guardCommand)}

	file := claudeFile{
		Comment: MergeMarker,
		Schema:  settingsSchema,
		// A dependency's instruction files are not the project's, and Claude
		// Code loads a folder's file when it reads there.
		ClaudeMdExcludes: []string{
			"**/node_modules/**/CLAUDE.md", "**/node_modules/**/AGENTS.md", "**/vendor/**/CLAUDE.md", "**/vendor/**/AGENTS.md",
		},
		Permissions: claudeRules{
			Allow: p.allowRules(),
			Ask:   p.Own.Ask,
			Deny:  append(append(secretReads(), editDenies()...), append(p.serverDenies(), p.Own.Deny...)...),
		},
		Hooks: claudeHooks{
			// The guard reads shell commands and the paths of the file tools
			// that read. PowerShell commands it cannot read, so it blocks them.
			PreToolUse: []hookGroup{{Matcher: "Bash|PowerShell|Read|Grep", Hooks: guard}},
			// A skill's injected commands skip PreToolUse.
			PreSkillShellCommand: []hookGroup{{Matcher: "Bash|PowerShell", Hooks: guard}},
			Stop:                 []hookGroup{{Hooks: []hook{claudeHook(stopTimeout, warnExit, continueOnFailure, stopCommand)}}},
		},
	}

	return marshal(file)
}

// secretReads are the deny rules for reading the guard's secret files.
// The guard's .ssh rule, every file there but the public ones, has no deny
// rule: a ! rule cannot carve out of a rule anchored at // or ~/. The guard
// holds it, and the private keys' names are in the list. A Read
// deny rule covers Claude Code's file tools, @ mentions and folder listings,
// and Edit and Write on the same path (code.claude.com/docs/en/permissions).
func secretReads() []string {
	var (
		rules   []string
		secrets = guard.Secrets()
	)

	// A ! rule carves only out of the relative rules before it, so the
	// stems, which have templates, stay relative.
	for _, stem := range secrets.Stems {
		rules = append(rules, "Read(**/"+stem+")", "Read(**/"+stem+".*)")
	}

	for _, safe := range secrets.Safe {
		rules = append(rules, "Read(!**/*"+safe+")")
	}

	// // anchors at the root of the file system: the rule holds outside the
	// project too.
	for _, name := range secrets.Names {
		rules = append(rules, "Read(//**/"+name+")")
	}

	for _, ext := range secrets.Exts {
		rules = append(rules, "Read(//**/*"+ext+")")
	}

	rules = append(rules, "Read(//**/service-account*.json)", "Read(//**/.secrets/**)")

	for _, suffix := range secrets.Suffixes {
		rules = append(rules, "Read(//**"+suffix+")")
	}

	for _, folder := range secrets.HomeFolders {
		rules = append(rules, "Read(~/"+folder+"/**)")
	}

	return rules
}

// editDenies keep Claude Code's Edit and Write tools away from git's hooks,
// its configuration, where core.hooksPath turns the hooks off, and the kit
// the agent hooks run. The guard blocks shell writes there, and lets Edit
// and Write pass.
func editDenies() []string {
	return []string{"Edit(//**/.git/hooks/**)", "Edit(//**/.git/config)", "Edit(//**/.git/agentic-kit/**)"}
}

func (p *Project) allowRules() []string {
	var rules []string

	for _, s := range p.servers() {
		for _, t := range s.Allow {
			rules = append(rules, s.toolRule(t))
		}
	}

	for _, a := range p.Own.Allow {
		rules = append(rules, a.Rule)
	}

	return rules
}

func (p *Project) serverDenies() []string {
	var rules []string

	for _, s := range p.servers() {
		for _, t := range s.Deny {
			rules = append(rules, s.toolRule(t.Name))
		}
	}

	return rules
}

// marshal writes a JSON file the way people read one: two spaces, and a
// newline at the end.
func marshal(v any) ([]byte, error) {
	data, err := json.Marshal(v, jsontext.WithIndent("  "), json.Deterministic(true))
	if err != nil {
		return nil, fmt.Errorf("render JSON: %w", err)
	}

	return append(data, '\n'), nil
}

// tomlString quotes s as a TOML basic string. The kit writes only strings
// of its own, which hold no control characters.
func tomlString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}
