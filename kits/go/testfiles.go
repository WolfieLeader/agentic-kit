package kit

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// TestFiles runs the checks that read how the module's tests are written: the
// names of the files of each lane (lanes.go), the leak check of a package
// that starts goroutines (goleak.go), and the images and reaper of the tests
// that start containers (containers.go). None of the project's code runs.
func TestFiles(ctx context.Context, r *step.Repo) error {
	// The unit lane builds the files without the project's tags.
	unit, err := goPackages(ctx, r, "")
	if err != nil {
		return err
	}

	if len(unit) == 0 {
		return step.Inapplicable("the module has no Go package")
	}

	tags, err := buildTags(r)
	if err != nil {
		return err
	}

	every, err := goPackages(ctx, r, tags)
	if err != nil {
		return err
	}

	var found []string

	for _, check := range []func() ([]string, error){
		func() ([]string, error) { return lanes(r, unit) },
		func() ([]string, error) { return leaks(r, unit) },
		func() ([]string, error) { return containers(r, every) },
	} {
		more, err := check()
		if err != nil {
			return err
		}

		found = append(found, more...)
	}

	if len(found) > 0 {
		return errors.New(strings.Join(slices.Compact(slices.Sorted(slices.Values(found))), "\n"))
	}

	return nil
}
