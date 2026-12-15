package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/WolfieLeader/agentic-kit/evals"
)

// evalResults validates every committed eval result under evals/results: its
// shape, both arms with every trial, verdicts that follow from the arms,
// answers that hash to their names, and a control that separated the arms.
// It leaves the date and the case-set digest to kit eval verify, so kit
// check gives the same answer on every run.
func (c *checker) evalResults(context.Context) error {
	files := c.matched(evals.ResultFile)
	if len(files) == 0 {
		return inapplicable("the repository has no eval result")
	}

	var problems []error

	for _, file := range files {
		r, answers, err := readResult(c.repo, file)
		if err == nil {
			err = evals.Validate(r, answers, "")
		}

		if err != nil {
			problems = append(problems, fmt.Errorf("%s:\n%s", file, indent(err.Error())))
		}
	}

	return errors.Join(problems...)
}
