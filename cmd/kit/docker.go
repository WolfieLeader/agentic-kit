package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/docker"
	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

// dockerfile matches the names hadolint is given to lint: every name that
// begins with Dockerfile (docs/INTEGRATION.md, v2.16.1) or Containerfile,
// which its pre-commit hook lints too, up to a dot, a dash or an underscore,
// and one that ends in .Dockerfile, the name Docker's documentation gives a
// second Dockerfile, or .containerfile, in any letter case.
// <name>.dockerignore is the ignore file of a Dockerfile.
func dockerfile(file string) bool {
	name := path.Base(file)
	lower := strings.ToLower(name)

	if strings.HasSuffix(lower, ".dockerignore") {
		return false
	}

	for _, prefix := range []string{"Dockerfile", "Containerfile"} {
		if rest, found := strings.CutPrefix(name, prefix); found && (rest == "" || strings.IndexByte(".-_", rest[0]) >= 0) {
			return true
		}
	}

	return strings.HasSuffix(lower, ".dockerfile") || strings.HasSuffix(lower, ".containerfile")
}

// hadolintFiles are the settings files hadolint reads by itself. The kit
// hands hadolint its settings, so one of these would only mislead whoever
// reads it, and an editor that runs hadolint with it.
func hadolintFiles() []string { return []string{".hadolint.yaml", ".hadolint.yml"} }

// docker runs the Docker kit over the repository's Dockerfiles and Compose
// files: hadolint and the ShellCheck codes it runs, BuildKit's checks, and
// the kit's own. The project's exceptions in agentic-kit.yaml lift findings
// file by file; a comment in a Dockerfile lifts none.
func (c *checker) docker(ctx context.Context) error {
	dockerfiles, composes := c.matched(dockerfile), c.matched(docker.IsCompose)
	if len(dockerfiles)+len(composes) == 0 {
		return inapplicable("the repository has no Dockerfile or Compose file")
	}

	k, err := docker.Load()
	if err != nil {
		return err
	}

	project, err := c.dockerProject(k)
	if err != nil {
		return err
	}

	problems := []error{c.judgeLines(dockerfiles, dockerComment)}

	for _, file := range c.matched(func(file string) bool { return slices.Contains(hadolintFiles(), path.Base(file)) }) {
		problems = append(problems, fmt.Errorf("%s: the Docker kit gives hadolint its settings, and hadolint run by kit check never reads this file: "+
			"remove it, and write an exception in %s under docker.exceptions instead", file, kit.ProjectFile))
	}

	findings, err := c.hadolint(ctx, k, dockerfiles)
	if err != nil {
		return errors.Join(append(problems, err)...)
	}

	has := func(name string) bool { _, found := slices.BinarySearch(c.files, name); return found }

	for _, file := range dockerfiles {
		data, err := c.read(file)
		if err != nil {
			return err
		}

		findings = append(findings, k.Dockerfile(ctx, file, data)...)
		findings = append(findings, k.Dockerignore(file, has)...)
	}

	for _, file := range composes {
		data, err := c.read(file)
		if err != nil {
			return err
		}

		findings = append(findings, k.Compose(ctx, c.repo, file, data, has)...)
	}

	kept, unused := project.Lift(findings)
	docker.Sort(kept)

	if len(kept) > 0 {
		lines := make([]string, 0, len(kept))
		for _, f := range kept {
			lines = append(lines, f.String())
		}

		problems = append(problems, errors.New(strings.Join(lines, "\n")))
	}

	return errors.Join(append(problems, unused...)...)
}

// dockerProject reads the docker section of the project's agentic-kit.yaml.
func (c *checker) dockerProject(k *docker.Kit) (*docker.Project, error) {
	data, err := os.ReadFile(filepath.Join(c.module, kit.ProjectFile))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", kit.ProjectFile, err)
	}

	return k.ParseProject(data, kit.ProjectFile)
}

// hadolint runs hadolint over the Dockerfiles with the kit's settings on its
// standard input. Without -c it reads a file in the folder it runs in, and
// then the user's own (src/Hadolint/Config/Configfile.hs, v2.16.1).
func (c *checker) hadolint(ctx context.Context, k *docker.Kit, files []string) ([]docker.Finding, error) {
	if len(files) == 0 {
		return nil, nil
	}

	args := []string{"--no-color", "--format", "json", "--config", noSettings}
	for _, file := range files {
		args = append(args, "./"+file)
	}

	stdout, stderr, err := execute(ctx, c.repo, string(k.HadolintConfig()), nil, "hadolint", args...)

	// hadolint prints a settings file it cannot parse, and lints without it (app/Main.hs).
	if strings.Contains(stderr, "Error parsing your config file") {
		return nil, fmt.Errorf("hadolint cannot parse the kit's settings and ran without them\n%s", strings.TrimSpace(stderr))
	}

	// hadolint exits 1 when it finds something, and prints what it found.
	found, readErr := docker.HadolintFindings([]byte(stdout))
	if readErr != nil {
		return nil, failure(stdout, stderr, cmp.Or(err, readErr))
	}

	return found, nil
}
