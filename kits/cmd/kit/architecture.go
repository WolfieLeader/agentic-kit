package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// architecture checks the module against the layout its project file declares,
// over the packages and imports go list reports with the project's tags: every
// package sits in a declared folder and keeps its documentation in doc.go,
// and a slice imports another slice only through an edge, which names its
// reason. Anything else that two slices share goes through a package outside
// both, such as the command that wires them together.
func (c *checker) architecture(ctx context.Context) error {
	project, err := c.project()
	if err != nil {
		return err
	}

	layout := project.Layout
	if layout == nil {
		return step.Inapplicable(kit.ProjectFile + " declares no layout")
	}

	tags, err := c.buildTags()
	if err != nil {
		return err
	}

	packages, err := c.goPackages(ctx, tags)
	if err != nil {
		return err
	}

	dirs := map[string]string{}
	for _, p := range packages {
		dirs[p.ImportPath] = p.Dir
	}

	var found []string

	used := map[kit.Edge]bool{}

	for _, p := range packages {
		if !slices.ContainsFunc(layout.Folders, func(pattern string) bool { _, ok := kit.Holds(pattern, p.Dir, false); return ok }) {
			found = append(found, fmt.Sprintf("%s: the package is in no folder layout.folders declares: move it into one, or declare its folder", p.Dir))
		}

		code := slices.DeleteFunc(slices.Concat(p.sources(), p.IgnoredGoFiles), func(name string) bool { return strings.HasSuffix(name, "_test.go") })
		if len(code) > 0 && !slices.Contains(code, "doc.go") {
			found = append(found, fmt.Sprintf("%s: the package has no doc.go: move its package comment into doc.go", p.Dir))
		}

		from := slice(layout.Slices, p.Dir)
		if from == "" {
			continue
		}

		for _, imp := range slices.Concat(p.Imports, p.TestImports, p.XTestImports) {
			dir, local := dirs[imp]

			to := slice(layout.Slices, dir)
			if !local || to == "" || to == from {
				continue
			}

			edge := slices.IndexFunc(layout.Edges, func(e kit.Edge) bool { return e.From == from && e.To == to })
			if edge < 0 {
				found = append(found, fmt.Sprintf("%s imports %s: slice %s imports slice %s only through an edge in layout.edges with the reason; "+
					"or move what both use out of the two slices", p.Dir, dir, from, to))

				continue
			}

			used[kit.Edge{From: from, To: to}] = true
		}
	}

	for _, e := range layout.Edges {
		if !used[kit.Edge{From: e.From, To: e.To}] {
			found = append(found, fmt.Sprintf("%s: layout.edges lets %s import %s, and no package of it does: remove the edge", kit.ProjectFile, e.From, e.To))
		}
	}

	if len(found) > 0 {
		return errors.New(strings.Join(slices.Compact(slices.Sorted(slices.Values(found))), "\n"))
	}

	return nil
}

// slice returns the folder of the slice that holds a package's folder, or "".
// When two patterns hold it, the deeper slice does.
func slice(patterns []string, dir string) string {
	var held string

	for _, pattern := range patterns {
		if root, ok := kit.Holds(pattern, dir, true); ok && len(root) > len(held) {
			held = root
		}
	}

	return held
}
