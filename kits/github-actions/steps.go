package githubactions

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// actionsProject loads the GitHub Actions kit and the project's section of
// agentic-kit.yaml.
func actionsProject(r *step.Repo) (*Kit, *Project, error) {
	k, err := Load()
	if err != nil {
		return nil, nil, fmt.Errorf("load the GitHub Actions kit: %w", err)
	}

	data, err := r.ReadModule(step.ProjectFile)
	if err != nil {
		return nil, nil, err
	}

	p, err := k.ParseProject(data)

	return k, p, err
}

// runner runs the GitHub Actions kit's tools in the repository, with the
// environment that would change what they check taken out.
func runner(r *step.Repo) Runner {
	return func(ctx context.Context, env []string, input, name string, args ...string) (string, string, error) {
		return step.Execute(ctx, r.Dir, input, env, name, args...)
	}
}

// findingsError is the error of a step that found something.
func findingsError(found []Finding, err error) error {
	lines := make([]string, 0, len(found))
	for _, f := range found {
		lines = append(lines, f.String())
	}

	if len(lines) > 0 {
		err = errors.Join(errors.New(strings.Join(lines, "\n")), err)
	}

	return err
}

// workflows runs actionlint over the workflows. It checks their scripts with
// shellcheck, and leaves them unchecked when shellcheck is not on PATH
// (actionlint v1.7.12, linter.go:574), so the step fails without it.
func Actionlint(ctx context.Context, r *step.Repo) error {
	files := r.Matched(Workflow)
	if len(files) == 0 {
		return step.Inapplicable("the repository has no workflow")
	}

	if err := step.Installed("shellcheck"); err != nil {
		return fmt.Errorf("actionlint checks the scripts of the workflows with shellcheck: %w", err)
	}

	k, p, err := actionsProject(r)
	if err != nil {
		return err
	}

	return findingsError(k.Lint(ctx, runner(r), p, files))
}

// workflowAudit runs zizmor's offline audits over the workflows, composite
// actions and Dependabot configuration, and refuses inline ignore comments:
// zizmor runs with --no-ignores, so such a comment would mislead a reader.
func Zizmor(ctx context.Context, r *step.Repo) error {
	files := r.Matched(ZizmorInput)
	if len(files) == 0 {
		return step.Inapplicable("the repository has no workflow, GitHub action or Dependabot configuration")
	}

	judged := r.JudgeLines(files, zizmorIgnore)

	k, p, err := actionsProject(r)
	if err != nil {
		return errors.Join(judged, err)
	}

	found, err := k.Audit(ctx, runner(r), p, files, false, nil)

	return errors.Join(judged, findingsError(found, err))
}

// workflowAuditOnline runs zizmor's audits that ask the GitHub API: impostor
// commits, known-vulnerable actions, confusable refs and version comments.
// Without a token zizmor would skip them and pass, so the step fails instead.
func ZizmorOnline(ctx context.Context, r *step.Repo) error {
	files := r.Matched(ZizmorInput)
	if len(files) == 0 {
		return step.Inapplicable("the repository has no workflow, GitHub action or Dependabot configuration")
	}

	token, err := r.GitHubToken(ctx)
	if err != nil {
		return fmt.Errorf("zizmor's online audits %w", err)
	}

	k, p, err := actionsProject(r)
	if err != nil {
		return err
	}

	return findingsError(k.Audit(ctx, runner(r), p, files, true, []string{"GH_TOKEN=" + token}))
}

// workflowChecks runs the GitHub Actions kit's own checks: a timeout on
// every job, Renovate in place of Dependabot, and no settings file of
// actionlint or zizmor.
func Checks(ctx context.Context, r *step.Repo) error {
	k, p, err := actionsProject(r)
	if err != nil {
		return err
	}

	root, err := os.OpenRoot(r.Dir)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	found, err := k.Check(root.FS(), p, r.Files)
	if errors.Is(err, ErrNothing) {
		return errors.Join(step.Inapplicable(err.Error()), root.Close())
	}

	return errors.Join(findingsError(found, err), root.Close())
}

// zizmorIgnore refuses zizmor's inline ignore comments.
var zizmorIgnore = step.EachLine(step.Refused(regexp.MustCompile(`(?i)#\s*zizmor:\s*ignore\b`),
	"zizmor ignore", "the exceptions of the github-actions section of agentic-kit.yaml"))
