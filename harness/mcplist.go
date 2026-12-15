package harness

import (
	"bufio"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
)

// mcpProtocol is the MCP revision the kit asks for when it lists a server's
// tools (modelcontextprotocol.io/specification/2025-06-18).
const mcpProtocol = "2025-06-18"

// Tool is one tool an MCP server offers.
type Tool struct {
	Name string
	// ReadOnly says that the server marks the tool read-only
	// (annotations.readOnlyHint). A tool without the mark may write.
	ReadOnly bool
}

type rpcAnswer struct {
	ID     int `json:"id"`
	Result struct {
		Tools []struct {
			Name        string `json:"name"`
			Annotations struct {
				ReadOnly bool `json:"readOnlyHint"`
			} `json:"annotations"`
		} `json:"tools"`
		NextCursor string `json:"nextCursor"`
	} `json:"result"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// ListTools starts a server in dir, over standard input and output, and
// returns the tools it offers, sorted by name.
func ListTools(ctx context.Context, s *Server, dir string) ([]Tool, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	cmd := exec.CommandContext(ctx, s.Command, s.Args...)
	cmd.Dir = dir

	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("start %s: %w", s.Name, err)
	}

	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("start %s: %w", s.Name, err)
	}

	var said strings.Builder
	cmd.Stderr = &said

	if err = cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", s.Name, err)
	}

	tools, err := talk(in, bufio.NewScanner(out))

	// The server ends when its input does; cancel stops one that does not.
	cancel()

	waitErr := cmd.Wait()
	if err != nil {
		return nil, fmt.Errorf("%s: %w\n%s", s.Name, errors.Join(err, waitErr), tail(said.String()))
	}

	slices.SortFunc(tools, func(a, b Tool) int { return strings.Compare(a.Name, b.Name) })

	return tools, nil
}

// talk initializes the server and pages through tools/list.
func talk(in io.WriteCloser, lines *bufio.Scanner) ([]Tool, error) {
	lines.Buffer(nil, 4<<20)

	send := func(message string) error {
		if _, err := io.WriteString(in, message+"\n"); err != nil {
			return fmt.Errorf("write to the server: %w", err)
		}

		return nil
	}

	err := send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"` + mcpProtocol +
		`","capabilities":{},"clientInfo":{"name":"kit","version":"0"}}}`)
	if err == nil {
		_, err = answer(lines, 1)
	}

	if err == nil {
		err = send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	}

	var (
		tools  []Tool
		cursor string
	)

	for id := 2; err == nil; id++ {
		params := "{}"
		if cursor != "" {
			params = `{"cursor":` + strconvQuote(cursor) + `}`
		}

		if err = send(`{"jsonrpc":"2.0","id":` + fmt.Sprint(id) + `,"method":"tools/list","params":` + params + `}`); err != nil {
			break
		}

		var a rpcAnswer
		if a, err = answer(lines, id); err != nil {
			break
		}

		for _, t := range a.Result.Tools {
			tools = append(tools, Tool{Name: t.Name, ReadOnly: t.Annotations.ReadOnly})
		}

		if cursor = a.Result.NextCursor; cursor == "" {
			break
		}
	}

	return tools, errors.Join(err, closeInput(in))
}

func closeInput(in io.Closer) error {
	if err := in.Close(); err != nil {
		return fmt.Errorf("close the server's input: %w", err)
	}

	return nil
}

func strconvQuote(s string) string {
	data, err := json.Marshal(s)
	if err != nil {
		return `""`
	}

	return string(data)
}

func tail(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > 20 {
		lines = lines[len(lines)-20:]
	}

	return strings.Join(lines, "\n")
}

var errNoAnswer = errors.New("the server closed its output before it answered")

// answer reads lines until the one that answers id: a server may send
// notifications and log messages first.
func answer(lines *bufio.Scanner, id int) (rpcAnswer, error) {
	for lines.Scan() {
		var a rpcAnswer
		if err := json.Unmarshal(lines.Bytes(), &a, json.RejectUnknownMembers(false)); err != nil {
			continue
		}

		if a.ID != id {
			continue
		}

		if a.Error != nil {
			return a, fmt.Errorf("the server refused request %d: %s", id, a.Error.Message)
		}

		return a, nil
	}

	if err := lines.Err(); err != nil {
		return rpcAnswer{}, fmt.Errorf("read the server: %w", err)
	}

	return rpcAnswer{}, errNoAnswer
}

// Judge compares the tools a server offers with the decisions about it, and
// returns what is wrong: a tool with no decision, an allowed tool the server
// does not mark read-only, and a decision about a tool the server no longer
// offers.
func (s *Server) Judge(tools []Tool) []string {
	var problems []string

	offered := make([]string, len(tools))

	for i, t := range tools {
		offered[i] = t.Name

		switch {
		case slices.Contains(s.Allow, t.Name) && !t.ReadOnly:
			problems = append(problems, fmt.Sprintf("%s: %s is allowed, and the server does not mark it read-only: deny it by name, with why", s.Name, t.Name))
		case !slices.Contains(s.Decided(), t.Name):
			problems = append(problems, fmt.Sprintf("%s: %s has no decision: allow it if it only reads, or deny it by name, with why", s.Name, t.Name))
		}
	}

	for _, d := range s.Decided() {
		if !slices.Contains(offered, d) {
			problems = append(problems, fmt.Sprintf("%s: %s is decided, and the server no longer offers it: remove the decision", s.Name, d))
		}
	}

	return problems
}
