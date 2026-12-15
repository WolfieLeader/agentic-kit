package kit

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// deadcodeTool is the release of deadcode the kit pins: golang.org/x/tools,
// at the version the kit's go.mod requires.
const deadcodeTool = "golang.org/x/tools/cmd/deadcode@v0.54.0"

// deadcodeFunc and deadcodePackage are the records of deadcode -json
// (x/tools v0.54.0, cmd/deadcode/deadcode.go:646-674).
type deadcodeFunc struct {
	Name     string `json:"Name"`
	Position struct {
		File string `json:"File"`
		Line int    `json:"Line"`
		Col  int    `json:"Col"`
	} `json:"Position"`
}

type deadcodePackage struct {
	Path  string         `json:"Path"`
	Funcs []deadcodeFunc `json:"Funcs"`
}

// DeadCode fails on every function that no main package and no test reaches,
// read with the project's tags: dead code that agents read, copy and keep
// in step. deadcode leaves generated files out by itself. A library is
// skipped: its exported functions are its product, and no main package of
// its own calls them.
func DeadCode(ctx context.Context, r *step.Repo) error {
	project, err := readProject(r)
	if err != nil {
		return err
	}

	if project.Role == "library" {
		return step.Inapplicable("a library's exported functions are for other modules to call")
	}

	command := []string{"go", "tool", "deadcode"}

	// The project's go.mod pins its deadcode; one on PATH may be another release.
	if !hasGoModTool(r, "deadcode") {
		if _, err := exec.LookPath("deadcode"); err != nil {
			return fmt.Errorf("deadcode is not installed, and dead code would go unreported: go get -tool %s", deadcodeTool)
		}

		command = []string{"deadcode"}
	}

	tags, err := buildTags(r)
	if err != nil {
		return err
	}

	command = append(command, "-test", "-json", "-tags="+tags, "./...")

	stdout, stderr, err := step.Execute(ctx, r.Module, "", nil, command[0], command[1:]...)
	if err != nil {
		return step.Failure(stdout, stderr, err)
	}

	var packages []deadcodePackage
	if err = json.Unmarshal([]byte(cmpOr(stdout, "null")), &packages); err != nil {
		return fmt.Errorf("read deadcode: %w", err)
	}

	return unreachable(r, project.Unreachable, packages)
}

// unreachable reports the dead functions the project does not keep, and
// the exceptions that keep none.
func unreachable(r *step.Repo, keep []Unreachable, packages []deadcodePackage) error {
	used := make([]bool, len(keep))

	var found []string

	for _, p := range packages {
		for _, f := range p.Funcs {
			name := p.Path + "." + f.Name

			kept := false

			for i, u := range keep {
				if regexp.MustCompile(u.Func).MatchString(name) {
					used[i], kept = true, true
				}
			}

			if kept {
				continue
			}

			file := f.Position.File
			if rel, err := filepath.Rel(r.Module, file); err == nil {
				file = filepath.ToSlash(rel)
			}

			found = append(found, fmt.Sprintf("%s:%d:%d: %s is called by no main package and no test: delete it, "+
				"or list it under unreachable in %s with how it is called", file, f.Position.Line, f.Position.Col, f.Name, ProjectFile))
		}
	}

	for i, u := range keep {
		if !used[i] {
			found = append(found, fmt.Sprintf("%s: unreachable %d (%s) matches no dead function: remove it", ProjectFile, i+1, u.Func))
		}
	}

	if len(found) > 0 {
		return errors.New(strings.Join(slices.Sorted(slices.Values(found)), "\n"))
	}

	return nil
}

// cmpOr returns s, or the fallback when s holds only white space.
func cmpOr(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}

	return s
}
