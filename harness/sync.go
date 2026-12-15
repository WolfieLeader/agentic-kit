package harness

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"golang.org/x/mod/modfile"
)

// Tools are the packages the harness runs with go tool, so the project's
// go.mod must list them: a hook whose command fails blocks every tool call.
var Tools = []string{KitModule + "/cmd/kit", KitModule + "/guard/cmd/agent-guard"}

// Sync writes the harness into the project folder, which is the top of the
// repository. With check it writes nothing and fails when a file differs
// from what it would write. It refuses to replace a file the kit did not
// write.
//
// The harness is the project's once its go.mod lists the kit as a tool: the
// hooks and workflows run the kit with go tool. Before that, Sync does
// nothing.
func Sync(root *os.Root, p *Project, check bool, out io.Writer) error {
	if on, err := On(root); !on || err != nil {
		return err
	}

	files, err := Render(p)
	if err != nil {
		return err
	}

	var (
		problems []error
		section  []byte
	)

	for _, f := range files {
		if f.Path == agentsFile {
			section = f.Data

			continue
		}

		problems = append(problems, syncFile(root, f, check, out))
	}

	agents, err := syncAgents(root, section, check, out)
	problems = append(problems, err, syncClaude(root, check, out))

	if err == nil {
		problems = append(problems, fitBudget(root, agents, p.Own.budget()))
	}

	return errors.Join(problems...)
}

// On reports whether the project's go.mod lists the kit as a tool,
// and fails when it lists the kit and not every other tool the harness runs.
func On(root *os.Root) (bool, error) {
	data, err := root.ReadFile("go.mod")
	if err != nil {
		return false, fmt.Errorf("read go.mod: %w", err)
	}

	mod, err := modfile.Parse("go.mod", data, nil)
	if err != nil {
		return false, fmt.Errorf("parse go.mod: %w", err)
	}

	var missing []string

	for _, t := range Tools {
		if !slices.ContainsFunc(mod.Tool, func(have *modfile.Tool) bool { return have.Path == t }) {
			missing = append(missing, t)
		}
	}

	switch {
	case len(missing) == len(Tools):
		return false, nil
	case len(missing) > 0:
		return false, fmt.Errorf("the harness's hooks run %s with go tool, and go.mod does not list it: run `go get -tool %s`",
			strings.Join(missing, " and "), strings.Join(missing, " "))
	}

	return true, nil
}

// syncFile writes one file the kit owns whole.
func syncFile(root *os.Root, f File, check bool, out io.Writer) error {
	have, err := root.ReadFile(f.Path)

	switch {
	case errors.Is(err, fs.ErrNotExist) && check:
		return fmt.Errorf("%s is missing: run `go tool kit sync`", f.Path)
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("read %s: %w", f.Path, err)
	case !marked(have):
		return fmt.Errorf("%s was not written by kit sync, so sync leaves it alone: "+
			"move what the project still needs from it into the harness section of %s, delete it, and run `go tool kit sync`",
			f.Path, ProjectFile)
	case bytes.Equal(have, f.Data):
		return say(out, "%s is up to date\n", f.Path)
	case check:
		return drift(f.Path, have, f.Data)
	}

	return write(root, f.Path, f.Data, out)
}

// Marked reports whether a file carries the kit's marker in its first two
// lines: kit sync wrote it.
func Marked(data []byte) bool { return marked(data) }

// marked reports whether a file carries the kit's marker in its first two
// lines.
func marked(data []byte) bool {
	head, rest, _ := bytes.Cut(data, []byte("\n"))
	second, _, _ := bytes.Cut(rest, []byte("\n"))

	return bytes.Contains(head, []byte(markedBy)) || bytes.Contains(second, []byte(markedBy))
}

// syncAgents puts the kit's section in AGENTS.md, keeping the project's
// text around it, and returns the file as it is with the section.
func syncAgents(root *os.Root, section []byte, check bool, out io.Writer) ([]byte, error) {
	have, err := root.ReadFile(agentsFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read %s: %w", agentsFile, err)
	}

	want, err := withSection(have, section)

	switch {
	case err != nil:
		return nil, err
	case bytes.Equal(have, want):
		return want, say(out, "%s is up to date\n", agentsFile)
	case check:
		// withSection split it already: the file has one section or none.
		_, old, _, splitErr := splitSection(have)
		if splitErr != nil && !errors.Is(splitErr, errNoSection) {
			return nil, splitErr
		}

		return want, drift(agentsFile+": the kit's section", old, section)
	}

	return want, write(root, agentsFile, want, out)
}

// syncClaude makes sure CLAUDE.md loads AGENTS.md. Claude Code reads
// AGENTS.md on its own only when there is no CLAUDE.md, so a CLAUDE.md the
// project writes would hide it (code.claude.com/docs/en/memory#agents-md).
func syncClaude(root *os.Root, check bool, out io.Writer) error {
	if target, err := root.Readlink(claudeMD); err == nil {
		if path.Clean(target) == agentsFile {
			return nil
		}

		return fmt.Errorf("%s links to %s: link it to %s, or make it a file with the line %s", claudeMD, target, agentsFile, claudeImport)
	}

	have, err := root.ReadFile(claudeMD)

	switch {
	case errors.Is(err, fs.ErrNotExist) && check:
		return fmt.Errorf("%s is missing, so Claude Code may not read %s: run `go tool kit sync`", claudeMD, agentsFile)
	case errors.Is(err, fs.ErrNotExist):
		return write(root, claudeMD, []byte(claudeImport+"\n"), out)
	case err != nil:
		return fmt.Errorf("read %s: %w", claudeMD, err)
	case !importsAgents(have):
		return fmt.Errorf("%s does not load %s, so Claude Code does not read the kit's section: add the line %s to it",
			claudeMD, agentsFile, claudeImport)
	}

	return nil
}

// fitBudget fails when the instruction files that every agent reads on
// every turn are over the budget.
func fitBudget(root *os.Root, agents []byte, budget int) error {
	size := len(agents)

	if _, err := root.Readlink(claudeMD); err != nil {
		claude, err := root.ReadFile(claudeMD)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("read %s: %w", claudeMD, err)
		}

		size += len(claude)
	}

	if size > budget {
		return fmt.Errorf("%s and %s hold %d bytes, over the budget of %d: an agent reads them on every turn, and Codex drops what is past 32 KiB. "+
			"Move detail into files they link to",
			agentsFile, claudeMD, size, budget)
	}

	return nil
}

func write(root *os.Root, name string, data []byte, out io.Writer) error {
	if dir := path.Dir(name); dir != "." {
		if err := root.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("make %s: %w", dir, err)
		}
	}

	if err := root.WriteFile(name, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}

	return say(out, "wrote %s\n", name)
}

func drift(name string, have, want []byte) error {
	return fmt.Errorf("%s is not what the kit renders from %s: run `go tool kit sync` and review the change.\n%s",
		name, ProjectFile, Difference(have, want))
}

// Difference describes the first line where two files differ.
func Difference(have, want []byte) string {
	haveLines, wantLines := strings.Split(string(have), "\n"), strings.Split(string(want), "\n")

	for i := range max(len(haveLines), len(wantLines)) {
		var a, b string

		if i < len(haveLines) {
			a = haveLines[i]
		}

		if i < len(wantLines) {
			b = wantLines[i]
		}

		if a != b {
			// Quoted, so a difference in white space or in line endings shows.
			return fmt.Sprintf("line %d\n  in the file: %q\n  rendered:    %q", i+1, a, b)
		}
	}

	return ""
}

func say(out io.Writer, format string, args ...any) error {
	if _, err := fmt.Fprintf(out, format, args...); err != nil {
		return fmt.Errorf("write the result: %w", err)
	}

	return nil
}
