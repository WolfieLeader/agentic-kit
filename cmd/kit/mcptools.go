package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/WolfieLeader/agentic-kit/harness"
)

// mcpTools starts each MCP server the harness configures, lists its tools,
// and fails on a tool with no decision, on an allowed tool the server does
// not mark read-only, and on a decision about a tool that is gone. A
// server's tools change with its release, and the first start may download
// it, so this is a step of kit audit.
func (c *checker) mcpTools(ctx context.Context) error {
	servers, err := configuredServers(c.repo)
	if err != nil {
		return err
	}

	if len(servers) == 0 {
		return inapplicable("the harness configures no MCP server")
	}

	return judgeServers(ctx, servers, c.repo)
}

// configuredServers returns the MCP servers the harness writes into the
// repository the folder is in: none when the harness is off.
func configuredServers(dir string) ([]harness.Server, error) {
	top, on, err := harnessOn(dir)
	if !on || err != nil {
		return nil, err
	}

	root, err := os.OpenRoot(top)
	if err != nil {
		return nil, fmt.Errorf("open the top of the repository: %w", err)
	}

	p, err := harnessProject(root)
	if err = errors.Join(err, root.Close()); err != nil {
		return nil, err
	}

	return p.Servers(), nil
}

// judgeServers lists and judges each server, in the folder dir.
func judgeServers(ctx context.Context, servers []harness.Server, dir string) error {
	var problems []string

	for i := range servers {
		tools, err := harness.ListTools(ctx, &servers[i], dir)
		if err != nil {
			problems = append(problems, err.Error())

			continue
		}

		problems = append(problems, servers[i].Judge(tools)...)
	}

	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "\n"))
	}

	return nil
}
