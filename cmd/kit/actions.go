package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	actions "github.com/WolfieLeader/agentic-kit/kits/github-actions"
)

// actionsProject loads the GitHub Actions kit and the project's section of
// agentic-kit.yaml.
func (c *checker) actionsProject() (*actions.Kit, *actions.Project, error) {
	k, err := actions.Load()
	if err != nil {
		return nil, nil, fmt.Errorf("load the GitHub Actions kit: %w", err)
	}

	root, err := os.OpenRoot(c.module)
	if err != nil {
		return nil, nil, fmt.Errorf("open the project folder: %w", err)
	}

	data, _, err := projectFile(root)
	if err = errors.Join(err, root.Close()); err != nil {
		return nil, nil, err
	}

	p, err := k.ParseProject(data)

	return k, p, err
}

// runner runs the GitHub Actions kit's tools in the repository, with the
// environment that would change what they check taken out.
func (c *checker) runner() actions.Runner {
	return func(ctx context.Context, env []string, input, name string, args ...string) (string, string, error) {
		return execute(ctx, c.repo, input, env, name, args...)
	}
}

// findingsError is the error of a step that found something.
func findingsError(found []actions.Finding, err error) error {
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
func (c *checker) workflows(ctx context.Context) error {
	files := c.matched(actions.Workflow)
	if len(files) == 0 {
		return inapplicable("the repository has no workflow")
	}

	if err := installed("shellcheck"); err != nil {
		return fmt.Errorf("actionlint checks the scripts of the workflows with shellcheck: %w", err)
	}

	k, p, err := c.actionsProject()
	if err != nil {
		return err
	}

	return findingsError(k.Lint(ctx, c.runner(), p, files))
}

// workflowAudit runs zizmor's offline audits over the workflows, composite
// actions and Dependabot configuration, and refuses inline ignore comments:
// zizmor runs with --no-ignores, so such a comment would mislead a reader.
func (c *checker) workflowAudit(ctx context.Context) error {
	files := c.matched(actions.ZizmorInput)
	if len(files) == 0 {
		return inapplicable("the repository has no workflow, GitHub action or Dependabot configuration")
	}

	judged := c.judgeLines(files, zizmorIgnore)

	k, p, err := c.actionsProject()
	if err != nil {
		return errors.Join(judged, err)
	}

	found, err := k.Audit(ctx, c.runner(), p, files, false, nil)

	return errors.Join(judged, findingsError(found, err))
}

// workflowAuditOnline runs zizmor's audits that ask the GitHub API: impostor
// commits, known-vulnerable actions, confusable refs and version comments.
// Without a token zizmor would skip them and pass, so the step fails instead.
func (c *checker) workflowAuditOnline(ctx context.Context) error {
	files := c.matched(actions.ZizmorInput)
	if len(files) == 0 {
		return inapplicable("the repository has no workflow, GitHub action or Dependabot configuration")
	}

	token, err := c.githubToken(ctx)
	if err != nil {
		return fmt.Errorf("zizmor's online audits %w", err)
	}

	k, p, err := c.actionsProject()
	if err != nil {
		return err
	}

	return findingsError(k.Audit(ctx, c.runner(), p, files, true, []string{"GH_TOKEN=" + token}))
}

// githubToken is the token the steps that ask the GitHub API send: GH_TOKEN,
// GITHUB_TOKEN, or the one gh is logged in with.
func (c *checker) githubToken(ctx context.Context) (string, error) {
	if token := cmp.Or(os.Getenv("GH_TOKEN"), os.Getenv("GITHUB_TOKEN")); token != "" {
		return token, nil
	}

	said, err := output(ctx, c.repo, "gh", "auth", "token")
	if err != nil {
		return "", errors.New("need a GitHub token: set GH_TOKEN, or log in with gh auth login")
	}

	return strings.TrimSpace(said), nil
}

// workflowChecks runs the GitHub Actions kit's own checks: a timeout on
// every job, Renovate in place of Dependabot, and no settings file of
// actionlint or zizmor.
func (c *checker) workflowChecks(context.Context) error {
	k, p, err := c.actionsProject()
	if err != nil {
		return err
	}

	root, err := os.OpenRoot(c.repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	found, err := k.Check(root.FS(), p, c.files)
	if errors.Is(err, actions.ErrNothing) {
		return errors.Join(inapplicable(err.Error()), root.Close())
	}

	return errors.Join(findingsError(found, err), root.Close())
}
