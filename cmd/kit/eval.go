package main

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/WolfieLeader/agentic-kit/evals"
)

const evalUsage = "usage: kit eval run [-cases file] [-model m] [-effort e] [-trials n] [-max-calls n] [-days n] [-jobs n] [-out file] | kit eval verify [result.json...]"

// evalCommand runs the two-arm evals, or verifies their results. A run calls the
// model: it is a manual lane, never a step of kit check.
func evalCommand(ctx context.Context, args []string, dir string, out io.Writer) error {
	var (
		sub  func(context.Context, []string, string, io.Writer) error
		rest []string
	)

	switch {
	case len(args) > 0 && args[0] == "run":
		sub, rest = evalRun, args[1:]
	case len(args) > 0 && args[0] == "verify":
		sub, rest = evalVerify, args[1:]
	default:
		return errors.New(evalUsage)
	}

	repo, err := output(ctx, dir, "git", "rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}

	return sub(ctx, rest, strings.TrimSpace(repo), out)
}

func evalRun(ctx context.Context, args []string, repo string, out io.Writer) error {
	today := time.Now().UTC().Format(time.DateOnly)

	flags := flag.NewFlagSet("kit eval run", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	opts := evals.Options{Repo: repo, Claude: "claude", Today: today, Log: out}
	flags.StringVar(&opts.Cases, "cases", "evals/cases.yaml", "the case file, relative to the repository")
	flags.StringVar(&opts.Model, "model", "haiku", "the model, as claude --model takes it")
	flags.StringVar(&opts.Effort, "effort", "low", "the effort, as claude --effort takes it")
	flags.IntVar(&opts.Trials, "trials", 5, "trials per arm")
	flags.IntVar(&opts.MaxCalls, "max-calls", 60, "refuse a run that would call the model more often")
	flags.IntVar(&opts.Days, "days", 30, "days the result stands")
	flags.IntVar(&opts.Jobs, "jobs", 4, "trials at a time")
	outFile := flags.String("out", "", "the result file (default evals/results/<date>-<model>-<effort>.json)")

	if err := flags.Parse(args); err != nil || flags.NArg() > 0 || opts.Trials < 1 || opts.Days < 1 {
		return errors.New(evalUsage)
	}

	if *outFile == "" {
		*outFile = path.Join("evals/results", fmt.Sprintf("%s-%s-%s.json", today, opts.Model, opts.Effort))
	}

	if err := installed(opts.Claude); err != nil {
		return err
	}

	r, answers, err := evals.Run(ctx, opts)
	if err != nil {
		return err
	}

	result, err := json.Marshal(r, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		return err
	}

	saved, err := json.Marshal(answers, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		return err
	}

	target := filepath.Join(repo, filepath.FromSlash(*outFile))
	if err = os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		return err
	}

	if err = os.WriteFile(target, append(result, '\n'), 0o600); err != nil {
		return err
	}

	if err = os.WriteFile(evals.AnswersFile(target), append(saved, '\n'), 0o600); err != nil {
		return err
	}

	if err = say(out, "\nwrote %s\n\n%s", *outFile, evals.Report(r)); err != nil {
		return err
	}

	return evals.Validate(r, answers, today)
}

// evalVerify validates results: by default the current ones, at the top of
// evals/results; the archive below it records past retirements.
// Unlike the kit check step, it also refuses an expired result and one whose
// case set has changed since it ran.
func evalVerify(_ context.Context, args []string, repo string, out io.Writer) error {
	files := args
	if len(files) == 0 {
		matches, err := filepath.Glob(filepath.Join(repo, "evals", "results", "*.json"))
		if err != nil {
			return err
		}

		for _, m := range matches {
			rel, err := filepath.Rel(repo, m)
			if err != nil {
				return err
			}

			if evals.ResultFile(filepath.ToSlash(rel)) {
				files = append(files, rel)
			}
		}
	}

	if len(files) == 0 {
		return errors.New("no result under evals/results")
	}

	today := time.Now().UTC().Format(time.DateOnly)

	var problems []error

	for _, file := range slices.Sorted(slices.Values(files)) {
		r, err := verifyResult(repo, file, today)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s:\n%s", file, indent(err.Error())))

			continue
		}

		if err = say(out, "%s\n%s\n", file, evals.Report(r)); err != nil {
			return err
		}
	}

	return errors.Join(problems...)
}

func verifyResult(repo, file, today string) (*evals.Result, error) {
	r, answers, err := readResult(repo, file)
	if err != nil {
		return nil, err
	}

	if err = evals.Validate(r, answers, today); err != nil {
		return nil, err
	}

	set, err := evals.Load(repo, r.CaseSet.Path)
	if err != nil {
		return nil, err
	}

	if set.Digest != r.CaseSet.SHA256 {
		return nil, fmt.Errorf("the case set changed since the run (digest %.12s, now %.12s): run the evals again", r.CaseSet.SHA256, set.Digest)
	}

	return r, nil
}

func readResult(repo, file string) (*evals.Result, map[string]string, error) {
	root, err := os.OpenRoot(repo)
	if err != nil {
		return nil, nil, err
	}

	result, err := root.ReadFile(file)
	if err != nil {
		return nil, nil, errors.Join(err, root.Close())
	}

	answers, err := root.ReadFile(evals.AnswersFile(file))
	if err != nil {
		return nil, nil, errors.Join(err, root.Close())
	}

	r, a, err := evals.Parse(result, answers)

	return r, a, errors.Join(err, root.Close())
}
