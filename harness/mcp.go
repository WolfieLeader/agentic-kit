package harness

import (
	"slices"
)

const (
	mcpFile = ".mcp.json"

	// GoplsVersion is the gopls release whose MCP server Go projects get:
	// the newest on 2026-12-15 (proxy.golang.org, released 2026-12-04).
	GoplsVersion = "v0.25.0"
	goplsModule  = "golang.org/x/tools/gopls"
)

// Server is an MCP server a kit gives agents, with every tool it offers
// decided. A tool with no decision fails the kit's tests.
type Server struct {
	// Name is the server's name, which tool names carry: mcp__<name>__<tool>.
	Name    string
	Command string
	Args    []string
	// StartupTimeout is how long, in seconds, Codex waits for the server.
	StartupTimeout int
	// Allow are the tools agents may call without asking.
	Allow []string
	// Deny are the tools agents may not call, each with its reason.
	Deny []Denied
}

// Denied is a tool agents may not call.
type Denied struct {
	Name string
	Why  string
}

// Decided returns the names of every tool the server's decisions cover.
func (s *Server) Decided() []string {
	names := slices.Clone(s.Allow)
	for _, d := range s.Deny {
		names = append(names, d.Name)
	}

	slices.Sort(names)

	return names
}

func (s *Server) toolRule(tool string) string { return "mcp__" + s.Name + "__" + tool }

// Gopls is the Go language server's MCP server
// (gopls/doc/features/mcp.md at gopls/v0.25.0). go run builds the pinned
// release, checked against the Go checksum database, and caches the build;
// go tool would add golang.org/x/tools to the project's go.mod. gopls sends
// no instructions when it starts (internal/mcp/mcp.go), so nothing tells the
// agent to run a tool at the start of a session.
//
// The tools are the ones gopls v0.25.0 offers by default (defaultTools in
// internal/mcp/mcp.go). Every one is marked read-only: go_rename_symbol
// returns the edits and writes nothing.
func Gopls() Server {
	return Server{
		Name:    "gopls",
		Command: "go",
		Args:    []string{"run", goplsModule + "@" + GoplsVersion, "mcp"},
		// The first go run builds gopls, which takes longer than Codex's
		// default of 10 seconds.
		StartupTimeout: 120,
		Allow: []string{
			"go_diagnostics", "go_file_context", "go_package_api", "go_rename_symbol", "go_search", "go_symbol_references",
			"go_workspace",
		},
		Deny: []Denied{{
			Name: "go_vulncheck",
			Why:  "It asks vuln.go.dev, so it needs the network; kit audit runs govulncheck.",
		}},
	}
}

type mcpServers struct {
	Comment string               `json:"//"`
	Servers map[string]mcpServer `json:"mcpServers"`
}

type mcpServer struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

// mcpConfig renders .mcp.json, which Claude Code reads for the project's MCP
// servers. Each person approves a project's server once.
func mcpConfig(servers []Server) ([]byte, error) {
	file := mcpServers{Comment: MergeMarker, Servers: map[string]mcpServer{}}

	for _, s := range servers {
		file.Servers[s.Name] = mcpServer{Command: s.Command, Args: s.Args}
	}

	return marshal(file)
}
