package harness

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
)

// OwnServer is an MCP server a project adds in its harness section. Every
// tool the server offers is allowed or denied: kit audit lists the tools
// and fails on one with no decision, and on an allowed tool the server does
// not mark read-only.
type OwnServer struct {
	Name    string   `yaml:"name"`
	Command string   `yaml:"command"`
	Args    []string `yaml:"args"`
	// Allow are the read-only tools agents may call without asking.
	Allow []string `yaml:"allow"`
	// Deny are the tools agents may not call, each with its reason. A tool
	// that writes, sends or charges is denied here by name.
	Deny []OwnDenied `yaml:"deny"`
}

// OwnDenied is a tool a project's server may not call.
type OwnDenied struct {
	Tool string `yaml:"tool"`
	Why  string `yaml:"why"`
}

// serverName is what Claude Code and Codex accept as a server's name, and
// what a tool rule's mcp__<name>__ carries.
var (
	serverName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	toolName   = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
)

// ownStartup is how long, in seconds, Codex waits for a project's server.
const ownStartup = 30

func (s *OwnServer) check(kitServers []string) []error {
	var problems []error

	fail := func(format string, args ...any) {
		problems = append(problems, fmt.Errorf("harness: server %q: "+format, append([]any{s.Name}, args...)...))
	}

	switch {
	case !serverName.MatchString(s.Name):
		fail("the name must be lower case letters, digits and dashes")
	case slices.Contains(kitServers, s.Name):
		fail("a kit in use already gives a server by that name")
	}

	if s.Command == "" {
		fail("no command: the kit runs MCP servers over standard input and output")
	}

	if len(s.Allow)+len(s.Deny) == 0 {
		fail("no tool is decided: list each tool under allow or deny. kit audit lists them")
	}

	seen := slices.Clone(s.Allow)

	for _, d := range s.Deny {
		seen = append(seen, d.Tool)

		if !sentence(d.Why) {
			fail("deny %q: why must be one sentence that ends with a period", d.Tool)
		}
	}

	for i, t := range seen {
		if !toolName.MatchString(t) {
			fail("%q is not a tool name", t)
		}

		if slices.Contains(seen[:i], t) {
			fail("%q is decided twice", t)
		}
	}

	return problems
}

// server is the server as the harness renders it.
func (s *OwnServer) server() Server {
	deny := make([]Denied, len(s.Deny))
	for i, d := range s.Deny {
		deny[i] = Denied{Name: d.Tool, Why: d.Why}
	}

	return Server{Name: s.Name, Command: s.Command, Args: s.Args, StartupTimeout: ownStartup, Allow: s.Allow, Deny: deny}
}

// checkServers checks the project's servers against the kits' servers.
func (p *Project) checkServers() error {
	var kitServers []string

	for _, k := range p.Kits {
		for _, s := range k.Servers {
			kitServers = append(kitServers, s.Name)
		}
	}

	var problems []error

	for i := range p.Own.Servers {
		problems = append(problems, p.Own.Servers[i].check(kitServers)...)
	}

	return errors.Join(problems...)
}
