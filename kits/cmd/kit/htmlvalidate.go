package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// htmlValidate runs the rules the kit decides over the project's static HTML:
// every .html file that is not a template or generated. Its configuration is
// rendered for each run, so no file on disk can drift from agentic-kit.yaml;
// files whose exceptions lift the same rules share a run.
func (c *checker) htmlValidate(ctx context.Context, h *htmlProject) error {
	files := h.files(c, htmlFile, false)
	if len(files) == 0 {
		return step.Inapplicable("the project has no static HTML")
	}

	groups := map[string][]string{}
	lifted := map[string][]string{}

	for _, file := range files {
		rules := h.kit.Lifted(h.project, strings.TrimPrefix(file, h.node.within))
		key := strings.Join(rules, ",")
		groups[key] = append(groups[key], file)
		lifted[key] = rules
	}

	dir, err := os.MkdirTemp("", "kit-html-validate-")
	if err != nil {
		return fmt.Errorf("make a folder for html-validate's configuration: %w", err)
	}

	var problems []error

	for i, key := range slices.Sorted(maps.Keys(groups)) {
		config, renderErr := h.kit.HTMLValidate(h.project, lifted[key])
		if renderErr != nil {
			problems = append(problems, renderErr)

			break
		}

		file := filepath.Join(dir, fmt.Sprintf("config-%d.json", i))
		if err = os.WriteFile(file, config, 0o600); err != nil {
			problems = append(problems, fmt.Errorf("write html-validate's configuration: %w", err))

			break
		}

		args := append([]string{"--config", file, "--max-warnings", "0"}, h.args(groups[key])...)
		problems = append(problems, h.node.run(ctx, []string{"NO_COLOR=1"}, "html-validate", args...))
	}

	return errors.Join(append(problems, os.RemoveAll(dir))...)
}
