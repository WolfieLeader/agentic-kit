package main

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// testFiles runs the checks that read how the module's tests are written: the
// names of the files of each lane (lanes.go), the leak check of a package
// that starts goroutines (goleak.go), and the images and reaper of the tests
// that start containers (containers.go). None of the project's code runs.
func (c *checker) testFiles(ctx context.Context) error {
	// The unit lane builds the files without the project's tags.
	unit, err := c.goPackages(ctx, "")
	if err != nil {
		return err
	}

	if len(unit) == 0 {
		return step.Inapplicable("the module has no Go package")
	}

	tags, err := c.buildTags()
	if err != nil {
		return err
	}

	every, err := c.goPackages(ctx, tags)
	if err != nil {
		return err
	}

	var found []string

	for _, check := range []func() ([]string, error){
		func() ([]string, error) { return c.lanes(unit) },
		func() ([]string, error) { return c.leaks(unit) },
		func() ([]string, error) { return c.containers(every) },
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
