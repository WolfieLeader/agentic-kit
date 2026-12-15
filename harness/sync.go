package harness

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
)

// Sync writes the harness into the folder at the top of the repository.
// With check it writes nothing and fails when a file differs from what it
// would write. It refuses to replace a file the kit did not write, and it
// writes nothing when one file fails.
func Sync(root *os.Root, p *Project, check bool, out io.Writer) error {
	files, err := Render(p)
	if err != nil {
		return err
	}

	var (
		problems []error
		writes   []File
		section  []byte
	)

	for _, f := range files {
		var (
			data   []byte
			change bool
			err    error
		)

		switch {
		case f.Path == agentsFile:
			section = f.Data

			continue
		case shared(f.Path):
			data, change, err = mergeFile(root, f, check, out)
		default:
			data = f.Data
			change, err = wholeFile(root, f, check, out)
		}

		problems = append(problems, err)
		if change {
			writes = append(writes, File{Path: f.Path, Data: data})
		}
	}

	agents, change, err := syncAgents(root, section, check, out)
	problems = append(problems, err)

	if change {
		writes = append(writes, File{Path: agentsFile, Data: agents})
	}

	if err == nil {
		problems = append(problems, fitBudget(root, agents, p.Own.budget()))
	}

	claude, err := syncClaude(root, check)
	problems = append(problems, err)

	if claude != nil {
		writes = append(writes, *claude)
	}

	if err := errors.Join(problems...); err != nil {
		return err
	}

	for _, f := range writes {
		if err := write(root, f.Path, f.Data, out); err != nil {
			return err
		}
	}

	return nil
}

// shared reports whether the project writes entries of its own into the
// file too.
func shared(name string) bool {
	return name == claudeSettingsFile || name == mcpFile
}

// Leftovers returns the files of the harness that the kit wrote, or wrote
// entries into: the agents run them, so turning the harness off leaves
// them to fail.
func Leftovers(root *os.Root) ([]string, error) {
	var found []string

	for _, name := range []string{claudeSettingsFile, codexConfigFile, mcpFile, agentsFile, checkWorkflowFile, auditWorkflowFile, rulesetFile} {
		data, err := root.ReadFile(name)

		switch {
		case errors.Is(err, fs.ErrNotExist):
			continue
		case err != nil:
			return nil, fmt.Errorf("read %s: %w", name, err)
		}

		if bytes.Contains(data, []byte(markedBy)) {
			found = append(found, name)
		}
	}

	return found, nil
}

// wholeFile says whether a file the kit owns whole needs writing.
func wholeFile(root *os.Root, f File, check bool, out io.Writer) (bool, error) {
	have, err := root.ReadFile(f.Path)

	switch {
	case errors.Is(err, fs.ErrNotExist) && check:
		return false, fmt.Errorf("%s is missing: run `go tool kit sync`", f.Path)
	case errors.Is(err, fs.ErrNotExist):
		return true, nil
	case err != nil:
		return false, fmt.Errorf("read %s: %w", f.Path, err)
	case !marked(have):
		return false, fmt.Errorf("%s was not written by kit sync, so sync leaves it alone: move it aside, run `go tool kit sync`, "+
			"and bring back what the project still needs through the harness section of %s", f.Path, ProjectFile)
	case bytes.Equal(have, f.Data):
		return false, say(out, "%s is up to date\n", f.Path)
	case check:
		return false, drift(f.Path, have, f.Data)
	}

	return true, nil
}

// mergeFile returns a file the project shares with the kit, with the
// kit's entries in it, and whether it needs writing.
func mergeFile(root *os.Root, f File, check bool, out io.Writer) ([]byte, bool, error) {
	have, err := root.ReadFile(f.Path)
	missing := errors.Is(err, fs.ErrNotExist)

	if err != nil && !missing {
		return nil, false, fmt.Errorf("read %s: %w", f.Path, err)
	}

	var byName []string
	if f.Path == mcpFile {
		byName = []string{"mcpServers"}
	}

	want, owns, err := mergeJSON(have, f.Data, byName...)

	switch {
	case err != nil:
		return nil, false, fmt.Errorf("%s: %w", f.Path, err)
	case !owns && !bytes.Contains(have, []byte(markedBy)):
		// Nothing of the kit's to add, and none to take out.
		return nil, false, nil
	case missing && check:
		return nil, false, fmt.Errorf("%s is missing: run `go tool kit sync`", f.Path)
	case bytes.Equal(have, want):
		return nil, false, say(out, "%s is up to date\n", f.Path)
	case check:
		return nil, false, drift(f.Path, have, want)
	}

	return want, true, nil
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
// text around it, and returns the file as it is with the section and
// whether it needs writing.
func syncAgents(root *os.Root, section []byte, check bool, out io.Writer) ([]byte, bool, error) {
	have, err := root.ReadFile(agentsFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, false, fmt.Errorf("read %s: %w", agentsFile, err)
	}

	want, err := withSection(have, section)

	switch {
	case err != nil:
		return nil, false, err
	case bytes.Equal(have, want):
		return want, false, say(out, "%s is up to date\n", agentsFile)
	case check:
		// withSection split it already: the file has one section or none.
		_, old, _, splitErr := splitSection(have)
		if splitErr != nil && !errors.Is(splitErr, errNoSection) {
			return nil, false, splitErr
		}

		return want, false, drift(agentsFile+": the kit's section", old, section)
	}

	return want, true, nil
}

// syncClaude makes sure CLAUDE.md loads AGENTS.md. Claude Code reads
// AGENTS.md on its own only when there is no CLAUDE.md, so a CLAUDE.md the
// project writes would hide it (code.claude.com/docs/en/memory#agents-md).
// It returns the CLAUDE.md to write, if one is missing.
func syncClaude(root *os.Root, check bool) (*File, error) {
	if target, err := root.Readlink(claudeMD); err == nil {
		if path.Clean(target) == agentsFile {
			return nil, nil
		}

		return nil, fmt.Errorf("%s links to %s: link it to %s, or make it a file with the line %s", claudeMD, target, agentsFile, claudeImport)
	}

	have, err := root.ReadFile(claudeMD)

	switch {
	case errors.Is(err, fs.ErrNotExist) && check:
		return nil, fmt.Errorf("%s is missing, so Claude Code may not read %s: run `go tool kit sync`", claudeMD, agentsFile)
	case errors.Is(err, fs.ErrNotExist):
		return &File{Path: claudeMD, Data: []byte(claudeImport + "\n")}, nil
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", claudeMD, err)
	case !importsAgents(have):
		return nil, fmt.Errorf("%s does not load %s, so Claude Code does not read the kit's section: add the line %s to it",
			claudeMD, agentsFile, claudeImport)
	}

	return nil, nil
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
