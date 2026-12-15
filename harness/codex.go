package harness

import (
	"strconv"
	"strings"
)

const codexConfigFile = ".codex/config.toml"

// codexTool is the shell command of a Codex hook that runs a tool the
// project's go.mod pins. Codex runs a hook in the session's folder, through
// a shell, and its docs resolve repository hooks from the git root
// (developers.openai.com/codex/hooks).
func codexTool(args ...string) string {
	return `go -C "$(git rev-parse --show-toplevel)" tool ` + strings.Join(args, " ")
}

// codexConfig renders .codex/config.toml. Codex reads it only in a project
// the person trusts, and runs its hooks only after they review them.
// The hooks are inline: Codex warns when one layer has both a hooks.json and
// [hooks], and TOML carries the marker comment.
func codexConfig(p *Project) []byte {
	var b strings.Builder

	line := func(s string) { b.WriteString(s + "\n") }

	line("# " + Marker)
	line("")
	line("# The guard checks shell commands. Codex has no onFailure: a hook that")
	line("# fails or times out lets the command run.")
	line("[[hooks.PreToolUse]]")
	line(`matcher = "^Bash$"`)
	line("")
	line("[[hooks.PreToolUse.hooks]]")
	line(`type = "command"`)
	line("command = " + tomlString(codexTool(guardTool)))
	line("timeout = " + strconv.Itoa(guardTimeout))
	line("")
	line("# kit check -fast on a changed tree, handed back once.")
	line("[[hooks.Stop]]")
	line("")
	line("[[hooks.Stop.hooks]]")
	line(`type = "command"`)
	line("command = " + tomlString(codexTool(kitTool, stopCommand)))
	line("timeout = " + strconv.Itoa(stopTimeout))

	for _, s := range p.servers() {
		line("")
		line("[mcp_servers." + s.Name + "]")
		line("command = " + tomlString(s.Command))
		line("args = " + tomlList(s.Args))
		line("# The decided tools only: a tool the server adds stays off until the kit decides it.")
		line("enabled_tools = " + tomlList(s.Allow))
		line("# Ask before a tool the server does not mark read-only.")
		line(`default_tools_approval_mode = "writes"`)
		line("startup_timeout_sec = " + strconv.Itoa(s.StartupTimeout))
	}

	return []byte(b.String())
}

func tomlList(items []string) string {
	quoted := make([]string, len(items))
	for i, s := range items {
		quoted[i] = tomlString(s)
	}

	return "[" + strings.Join(quoted, ", ") + "]"
}
