package main

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
	"go.yaml.in/yaml/v4"
)

// sections are the top-level keys of agentic-kit.yaml: one per kit, and the
// project's own finding classes. A key that no kit reads is refused, so a
// misspelt section cannot leave a kit's settings unread.
func sections() []string {
	return []string{"docker", "findings", "github-actions", "go", "harness", "html-css", "kubernetes", "sql", "terraform", "typescript"}
}

// errNoGoModule says that the project folder has no go.mod: the Go kit has
// nothing to check or write there.
var errNoGoModule = errors.New("no go.mod here")

// projectFile reads agentic-kit.yaml in the project folder and returns it with
// the sections it holds. Every run of kit starts from that file: it marks the
// folder kit runs in, and says which kits the project uses and how.
func projectFile(root *os.Root) ([]byte, []string, error) {
	data, err := root.ReadFile(kit.ProjectFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, fmt.Errorf("no %s here: run kit in the folder of the project's %s. "+
			"For a Go module, write one next to go.mod, for example:\n\ngo:\n  role: service\n\nThe roles are %s",
			kit.ProjectFile, kit.ProjectFile, strings.Join(kit.Roles(), ", "))
	}

	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", kit.ProjectFile, err)
	}

	var top map[string]yaml.Node
	if err = yaml.Unmarshal(data, &top); err != nil {
		return nil, nil, fmt.Errorf("parse %s: %w", kit.ProjectFile, err)
	}

	keys := slices.Sorted(maps.Keys(top))

	for _, key := range keys {
		if !slices.Contains(sections(), key) {
			return nil, nil, fmt.Errorf("%s: no kit reads a section named %q. The sections are %s",
				kit.ProjectFile, key, strings.Join(sections(), ", "))
		}
	}

	return data, keys, nil
}

// goModule reads the project's go.mod and the Go section of its project file.
// It returns errNoGoModule when the folder has no go.mod and the project file
// has no Go section. A go.mod without a Go section, or the other way round,
// is an error: one of them is a mistake.
func goModule(root *os.Root) (*kit.Project, []byte, error) {
	data, keys, err := projectFile(root)
	if err != nil {
		return nil, nil, err
	}

	hasSection := slices.Contains(keys, "go")

	modData, err := root.ReadFile("go.mod")

	switch {
	case errors.Is(err, fs.ErrNotExist) && hasSection:
		return nil, nil, fmt.Errorf("%s has a go section and there is no go.mod next to it: "+
			"run kit in the folder of the project's go.mod, or remove the section", kit.ProjectFile)
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil, errNoGoModule
	case err != nil:
		return nil, nil, fmt.Errorf("read go.mod: %w", err)
	}

	project, err := kit.ParseProject(data)
	if err != nil {
		return nil, nil, err
	}

	return project, modData, nil
}
