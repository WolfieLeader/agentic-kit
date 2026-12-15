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
	return []string{"docker", "github-actions", "go", "html-css", "kubernetes", "sql", "terraform", "typescript"}
}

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
