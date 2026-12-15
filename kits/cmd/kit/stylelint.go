package main

import (
	"context"

	hc "github.com/WolfieLeader/agentic-kit/kits/html-css"
	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// stylelint runs the rules the kit decides over the project's CSS, with the
// configuration kit sync renders. --ignore-disables makes a disable comment
// that slipped past the toolchain step turn nothing off, and every rule that
// is on reports at error.
func (c *checker) stylelint(ctx context.Context, h *htmlProject) error {
	files := h.files(c, cssFile, true)
	if len(files) == 0 {
		return step.Inapplicable("the project has no CSS")
	}

	args := append([]string{"--config", hc.StylelintConfig, "--ignore-disables", "--max-warnings", "0", "--no-color"}, h.args(files)...)

	return h.node.run(ctx, nil, "stylelint", args...)
}
