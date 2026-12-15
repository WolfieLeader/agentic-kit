package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/kubernetes"
)

// manifests runs the Kubernetes kit over the repository's manifests and Helm
// charts: Helm renders each chart, kubeconform validates every object
// against the pinned release's schemas, kube-linter and the Pod Security
// Standards check them, and the kit's own checks run. The exceptions are
// those of the kubernetes section of agentic-kit.yaml.
func (c *checker) manifests(ctx context.Context) error {
	root, err := os.OpenRoot(c.module)
	if err != nil {
		return fmt.Errorf("open the project folder: %w", err)
	}

	data, _, err := projectFile(root)
	if closeErr := root.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		return err
	}

	project, err := kubernetes.ParseProject(data)
	if err != nil {
		return err
	}

	found, err := kubernetes.Run(ctx, c.repo, c.files, project)
	if errors.Is(err, kubernetes.ErrNothing) {
		return inapplicable(err.Error())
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
