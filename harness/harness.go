// Package harness renders what a coding agent reads in a project that uses
// the kit: Claude Code's and Codex's settings and hooks, the MCP servers the
// kits need, a section of AGENTS.md, the CI workflows, and the branch rules.
// kit sync writes them, and kit sync -check fails when one differs.
//
// The kit owns each file whole, or one marked section of AGENTS.md, or in
// .claude/settings.json and .mcp.json the entries a manifest in the file
// counts and names; the rest of those two is the project's. A project
// changes the kit's part only through the harness section of
// agentic-kit.yaml. A file the kit did not write is never overwritten.
package harness

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

const (
	// ProjectFile is where a project says how it uses the kit.
	ProjectFile = "agentic-kit.yaml"
	// Marker marks a file the kit wrote: the first line of a TOML or YAML
	// file, the value of the first key of a JSON file, the opening comment
	// of the AGENTS.md section.
	Marker = "Written by kit sync from " + ProjectFile + ". Do not edit: change " + ProjectFile + " and run `go tool kit sync`."
	// MergeMarker marks a file the kit writes entries into, and the project
	// may too: the value of its first key.
	MergeMarker = "Written by kit sync from " + ProjectFile + ", in part: the entries that \"" + manifestKey + "\" counts and names are the kit's. " +
		"Change those in " + ProjectFile + " and run `go tool kit sync`. Add the project's own after the kit's."
	// markedBy is the start of Marker that every version of the kit writes,
	// so a later kit knows an earlier kit's file.
	markedBy = "Written by kit sync"

	// KitModule is the module that holds the kit, and the installer of the
	// tools it pins.
	KitModule = "github.com/WolfieLeader/agentic-kit"

	// codexDocLimit is how many bytes of AGENTS.md text Codex reads by
	// default (project_doc_max_bytes, 32 KiB): past it, it drops the rest
	// without a word (developers.openai.com/codex/guides/agents-md).
	codexDocLimit = 32 << 10
)

// Project is what the harness is rendered from: the kits a project uses and
// its own additions.
type Project struct {
	// Kits are the kits the project uses, in the order they are listed.
	Kits []Kit
	// Own is the harness section of the project file.
	Own Section
}

// Kit is what one kit adds to the harness.
type Kit struct {
	// Name is the kit's name as people say it, such as Go.
	Name string
	// Picks are the kit's picks in force for the project.
	Picks []Pick
	// Lockfiles are path patterns of the files whose change asks for a
	// dependency audit.
	Lockfiles []string
	// Servers are the MCP servers the kit gives agents.
	Servers []Server
	// Node says the kit runs npm tools from the project's node_modules, so
	// CI installs the lockfile at the top of the repository first.
	Node bool
}

// Pick is one job and what the project uses for it.
type Pick struct {
	Job string
	Use string
}

// Section is the harness section of agentic-kit.yaml: what a project adds to
// the kit's settings for Claude Code.
type Section struct {
	// Deny are permission rules that refuse a tool call. They only tighten,
	// so they need no reason.
	Deny []string `yaml:"deny"`
	// Ask are permission rules that make Claude Code ask first.
	Ask []string `yaml:"ask"`
	// Allow are permission rules that let a tool call run without asking.
	// Each loosens the kit, so each says why.
	Allow []Allow `yaml:"allow"`
	// Budget caps the bytes of AGENTS.md and CLAUDE.md, which every agent
	// reads on every turn. Zero means the kit's cap.
	Budget int `yaml:"budget"`
	// Servers are the project's own MCP servers.
	Servers []OwnServer `yaml:"servers"`
	// Critical are path patterns, on top of the kit's, of files whose change
	// needs the critical label on the pull request.
	Critical []string `yaml:"critical"`
	// Pnpm are folders, from the top of the repository, where CI runs
	// pnpm install --frozen-lockfile before kit check, besides the top
	// itself when a kit runs npm tools.
	Pnpm []string `yaml:"pnpm"`
}

// Allow is one permission rule that loosens the kit, with its reason.
type Allow struct {
	Rule string `yaml:"rule"`
	Why  string `yaml:"why"`
}

// rule is the form Claude Code reads: a tool name, alone or with its
// content in parentheses (code.claude.com/docs/en/permissions).
var rule = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*(\(.+\))?$`)

// ParseSection reads the harness section of a project file. Other sections
// are the kits' and are ignored. No section is the kit's harness as it is.
func ParseSection(data []byte) (Section, error) {
	var file struct {
		Harness Section        `yaml:"harness"`
		Other   map[string]any `yaml:",inline"`
	}

	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	if err := dec.Decode(&file); err != nil && !errors.Is(err, io.EOF) {
		return Section{}, fmt.Errorf("parse %s: %w", ProjectFile, err)
	}

	return file.Harness, file.Harness.check()
}

func (s *Section) check() error {
	var problems []error

	for _, list := range [][]string{s.Deny, s.Ask} {
		for _, r := range list {
			if !rule.MatchString(r) {
				problems = append(problems, fmt.Errorf("harness: %q is not a permission rule such as Read(./private/**) or Bash(make test)", r))
			}
		}
	}

	for _, a := range s.Allow {
		if !rule.MatchString(a.Rule) {
			problems = append(problems, fmt.Errorf("harness: allow: %q is not a permission rule such as Bash(make test)", a.Rule))
		}

		if !sentence(a.Why) {
			problems = append(problems, fmt.Errorf("harness: allow %q: why must be one sentence that ends with a period", a.Rule))
		}
	}

	for _, p := range s.Pnpm {
		if !filepath.IsLocal(p) || p != path.Clean(p) {
			problems = append(problems, fmt.Errorf("harness: pnpm: %q is not a folder below the top of the repository, written with / and no ./ or ..", p))
		}
	}

	if s.Budget < 0 || s.Budget > codexDocLimit {
		problems = append(problems, fmt.Errorf("harness: budget is %d bytes, and must be between 1 and %d: Codex reads no more of AGENTS.md", s.Budget, codexDocLimit))
	}

	for _, c := range s.Critical {
		if err := checkPattern(c); err != nil {
			problems = append(problems, fmt.Errorf("harness: critical: %w", err))
		}
	}

	return errors.Join(problems...)
}

// budget is the cap on the bytes of the instruction files.
func (s *Section) budget() int {
	if s.Budget == 0 {
		return codexDocLimit
	}

	return s.Budget
}

func sentence(s string) bool {
	return len(s) > 1 && strings.HasSuffix(s, ".") && s == strings.TrimSpace(s)
}

// File is one file the harness writes.
type File struct {
	// Path is where it goes, relative to the project folder, with forward
	// slashes.
	Path string
	// Data is the whole file, or for AGENTS.md the kit's section.
	Data []byte
}

// Render returns every file of the harness, in the order sync writes them.
func Render(p *Project) ([]File, error) {
	if err := errors.Join(p.Own.check(), p.checkServers()); err != nil {
		return nil, err
	}

	settings, err := claudeSettings(p)
	if err != nil {
		return nil, err
	}

	files := []File{
		{Path: claudeSettingsFile, Data: settings},
		{Path: codexConfigFile, Data: codexConfig(p)},
	}

	// With no server of the kit's, .mcp.json is written only to take the
	// kit's old entries out.
	mcp, err := mcpConfig(p.servers())
	if err != nil {
		return nil, err
	}

	files = append(files, File{Path: mcpFile, Data: mcp})

	check, err := execute("check", checkData(p))
	if err != nil {
		return nil, err
	}

	audit, err := execute("audit", auditData(p))
	if err != nil {
		return nil, err
	}

	ruleset, err := branchRules()
	if err != nil {
		return nil, err
	}

	files = append(files,
		File{Path: checkWorkflowFile, Data: check},
		File{Path: auditWorkflowFile, Data: audit},
		File{Path: rulesetFile, Data: ruleset},
	)

	return append(files, File{Path: agentsFile, Data: agentsSection(p, Owned(files))}), nil
}

// Servers returns the MCP servers of every kit the project uses, then the
// project's own.
func (p *Project) Servers() []Server { return p.servers() }

// servers returns the MCP servers of every kit the project uses, then the
// project's own.
func (p *Project) servers() []Server {
	var all []Server

	for _, k := range p.Kits {
		for _, s := range k.Servers {
			if !slices.ContainsFunc(all, func(o Server) bool { return o.Name == s.Name }) {
				all = append(all, s)
			}
		}
	}

	for i := range p.Own.Servers {
		all = append(all, p.Own.Servers[i].server())
	}

	return all
}

// Owned returns the paths of the files the kit owns whole.
func Owned(files []File) []string {
	var paths []string

	for _, f := range files {
		if f.Path != agentsFile && !shared(f.Path) {
			paths = append(paths, f.Path)
		}
	}

	return paths
}
