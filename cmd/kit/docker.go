package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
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

// dockerRepo is what the Docker kit reads of the repository: its Dockerfiles,
// its Compose files with what each tells, and the stages a build deploys.
type dockerRepo struct {
	kit     *docker.Kit
	project *docker.Project
	// dockerfiles are those matched by name and those a Compose file builds.
	dockerfiles []string
	composes    []string
	compose     map[string]*docker.ComposeFile
	// deployed names, for each Dockerfile, the stages besides the last that
	// a build deploys: Compose's build.target and the project's targets.
	deployed map[string][]string
	has      func(string) bool
	problems []error
}

// dockerRepo reads the repository for the Docker kit. A Compose file another
// includes is read whatever its name, and so is a Dockerfile a Compose file
// builds.
func (c *checker) dockerRepo(ctx context.Context) (*dockerRepo, error) {
	k, err := docker.Load()
	if err != nil {
		return nil, err
	}

	project, err := c.dockerProject(k)
	if err != nil {
		return nil, err
	}

	r := &dockerRepo{
		kit: k, project: project, dockerfiles: c.matched(dockerfile), compose: map[string]*docker.ComposeFile{}, deployed: map[string][]string{},
		has: func(name string) bool { _, found := slices.BinarySearch(c.files, name); return found },
	}

	// An included file joins the queue it is read from.
	for queue := c.matched(docker.IsCompose); len(queue) > 0; queue = queue[1:] {
		file := queue[0]
		if r.compose[file] != nil {
			continue
		}

		data, err := c.read(file)
		if err != nil {
			return nil, err
		}

		r.composes = append(r.composes, file)
		r.compose[file] = k.Compose(ctx, c.repo, file, data, r.has)
		queue = append(queue, r.compose[file].Includes...)

		for _, b := range r.compose[file].Builds {
			if r.has(b.Dockerfile) && !slices.Contains(r.dockerfiles, b.Dockerfile) {
				r.dockerfiles = append(r.dockerfiles, b.Dockerfile)
			}

			if b.Stage != "" {
				r.deploy(b.Dockerfile, b.Stage)
			}
		}
	}

	slices.Sort(r.dockerfiles)

	for i, t := range project.Targets {
		if !slices.Contains(r.dockerfiles, t.Dockerfile) {
			r.problems = append(r.problems, fmt.Errorf("%s: docker target %d names %s, which is no Dockerfile of the repository: "+
				"name it by its path from the top of the repository", kit.ProjectFile, i+1, t.Dockerfile))

			continue
		}

		r.deploy(t.Dockerfile, t.Stage)
	}

	return r, nil
}

func (r *dockerRepo) deploy(file, stage string) {
	if !slices.ContainsFunc(r.deployed[file], func(s string) bool { return strings.EqualFold(s, stage) }) {
		r.deployed[file] = append(r.deployed[file], stage)
	}
}

// docker runs the Docker kit over the repository's Dockerfiles and Compose
// files: hadolint and the ShellCheck codes it runs, BuildKit's checks, and
// the kit's own. The project's exceptions in agentic-kit.yaml lift findings
// file by file; a comment in a Dockerfile lifts none.
func (c *checker) docker(ctx context.Context) error {
	if len(c.matched(dockerfile))+len(c.matched(docker.IsCompose)) == 0 {
		return inapplicable("the repository has no Dockerfile or Compose file")
	}

	r, err := c.dockerRepo(ctx)
	if err != nil {
		return err
	}

	problems := slices.Concat(r.problems, []error{c.judgeLines(r.dockerfiles, dockerComment)})

	for _, file := range c.matched(func(file string) bool { return slices.Contains(hadolintFiles(), path.Base(file)) }) {
		problems = append(problems, fmt.Errorf("%s: the Docker kit gives hadolint its settings, and hadolint run by kit check never reads this file: "+
			"remove it, and write an exception in %s under docker.exceptions instead", file, kit.ProjectFile))
	}

	findings, err := c.hadolint(ctx, r.kit, r.dockerfiles)
	if err != nil {
		return errors.Join(append(problems, err)...)
	}

	for _, file := range r.dockerfiles {
		data, err := c.read(file)
		if err != nil {
			return err
		}

		findings = append(findings, r.kit.Dockerfile(ctx, file, data, r.deployed[file])...)
		findings = append(findings, r.kit.Dockerignore(file, r.has)...)
	}

	for _, file := range r.composes {
		findings = append(findings, r.compose[file].Findings...)
	}

	return errors.Join(append(problems, r.lift(findings, false)...)...)
}

// lift lifts the findings the project's exceptions name, and returns the
// rest as one error, with the exceptions that lifted nothing.
func (r *dockerRepo) lift(findings []docker.Finding, vulnerabilities bool) []error {
	kept, unused := r.project.Lift(findings, vulnerabilities)
	docker.Sort(kept)

	if len(kept) == 0 {
		return unused
	}

	lines := make([]string, 0, len(kept))
	for _, f := range kept {
		lines = append(lines, f.String())
	}

	return append([]error{errors.New(strings.Join(lines, "\n"))}, unused...)
}

// dockerImages scans the images the repository deploys for known
// vulnerabilities with osv-scanner: the images its deployed stages are built
// on, and those its Compose services pull. It fails on a vulnerability that
// has a fix in the image's own distribution, which a move to a newer release
// of the image brings.
func (c *checker) dockerImages(ctx context.Context) error {
	if len(c.matched(dockerfile))+len(c.matched(docker.IsCompose)) == 0 {
		return inapplicable("the repository has no Dockerfile or Compose file")
	}

	r, err := c.dockerRepo(ctx)
	if err != nil {
		return err
	}

	var images []docker.Image

	for _, file := range r.dockerfiles {
		data, err := c.read(file)
		if err != nil {
			return err
		}

		images = append(images, r.kit.Images(file, data, r.deployed[file])...)
	}

	for _, file := range r.composes {
		images = append(images, r.compose[file].Images...)
	}

	if len(images) == 0 {
		return inapplicable("the repository deploys no image from a registry")
	}

	// Each image is scanned once, and its findings are told where each file names it.
	byRef := map[string][]docker.Image{}
	for _, img := range images {
		byRef[img.Ref] = append(byRef[img.Ref], img)
	}

	problems := r.problems

	var findings []docker.Finding

	for _, ref := range slices.Sorted(maps.Keys(byRef)) {
		// Empty settings on standard input: osv-scanner reads no osv-scanner.toml of the repository.
		stdout, stderr, err := execute(ctx, c.repo, "", nil, "osv-scanner", docker.ImageScanArgs(ref)...)

		for _, img := range byRef[ref] {
			found, readErr := docker.Vulnerabilities(img, []byte(stdout))
			if readErr != nil {
				problems = append(problems, fmt.Errorf("scan %s: %w", ref, failure(stdout, stderr, cmp.Or(err, readErr))))

				break
			}

			findings = append(findings, found...)
		}
	}

	return errors.Join(append(problems, r.lift(findings, true)...)...)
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
