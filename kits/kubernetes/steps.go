package kubernetes

import (
	"context"
	"errors"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// Manifests is the kubernetes step of kit check: Helm renders each chart,
// kubeconform validates every object against the pinned release's schemas,
// kube-linter and the Pod Security Standards check them, and the kit's own
// checks run. The exceptions are those of the kubernetes section of
// agentic-kit.yaml.
func Manifests(ctx context.Context, r *step.Repo) error {
	data, err := r.ReadModule(step.ProjectFile)
	if err != nil {
		return err
	}

	project, err := ParseProject(data)
	if err != nil {
		return err
	}

	found, err := Run(ctx, r.Dir, r.Files, project)
	if errors.Is(err, ErrNothing) {
		return step.Inapplicable(err.Error())
	}

	lines := make([]string, 0, len(found))
	for _, f := range found {
		lines = append(lines, f.String())
	}

	if len(lines) > 0 {
		err = errors.Join(errors.New(strings.Join(lines, "\n")), err)
	}

	return err
}
