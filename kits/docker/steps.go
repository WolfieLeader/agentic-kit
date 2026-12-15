package docker

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// isDockerfile matches the names hadolint is given to lint: every name that
// begins with Dockerfile (docs/INTEGRATION.md, v2.16.1) or Containerfile,
// which its pre-commit hook lints too, up to a dot, a dash or an underscore,
// and one that ends in .Dockerfile, the name Docker's documentation gives a
// second Dockerfile, or .containerfile, in any letter case.
// <name>.dockerignore is the ignore file of a Dockerfile.
func isDockerfile(file string) bool {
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
	kit     *Kit
	project *Project
	// dockerfiles are those matched by name and those a Compose file builds.
	dockerfiles []string
	composes    []string
	compose     map[string]*ComposeFile
	// deployed names, for each Dockerfile, the stages besides the last that
	// a build deploys: Compose's build.target and the project's targets.
	deployed map[string][]string
	has      func(string) bool
	problems []error
}

// dockerRepo reads the repository for the Docker kit. A Compose file another
// includes is read whatever its name, and so is a Dockerfile a Compose file
// builds.
func readRepo(r *step.Repo, ctx context.Context) (*dockerRepo, error) {
	k, err := Load()
	if err != nil {
		return nil, err
	}

	project, err := dockerProject(r, k)
	if err != nil {
		return nil, err
	}

	d := &dockerRepo{
		kit: k, project: project, dockerfiles: r.Matched(isDockerfile), compose: map[string]*ComposeFile{}, deployed: map[string][]string{},
		has: func(name string) bool { _, found := slices.BinarySearch(r.Files, name); return found },
	}

	// An included file joins the queue it is read from.
	for queue := r.Matched(IsCompose); len(queue) > 0; queue = queue[1:] {
		file := queue[0]
		if d.compose[file] != nil {
			continue
		}

		data, err := r.Read(file)
		if err != nil {
			return nil, err
		}

		d.composes = append(d.composes, file)
		d.compose[file] = k.Compose(ctx, r.Dir, file, data, d.has)
		queue = append(queue, d.compose[file].Includes...)

		for _, b := range d.compose[file].Builds {
			if d.has(b.Dockerfile) && !slices.Contains(d.dockerfiles, b.Dockerfile) {
				d.dockerfiles = append(d.dockerfiles, b.Dockerfile)
			}

			if b.Stage != "" {
				d.deploy(b.Dockerfile, b.Stage)
			}
		}
	}

	slices.Sort(d.dockerfiles)

	for i, t := range project.Targets {
		if !slices.Contains(d.dockerfiles, t.Dockerfile) {
			d.problems = append(d.problems, fmt.Errorf("%s: docker target %d names %s, which is no Dockerfile of the repository: "+
				"name it by its path from the top of the repository", step.ProjectFile, i+1, t.Dockerfile))

			continue
		}

		d.deploy(t.Dockerfile, t.Stage)
	}

	return d, nil
}

func (d *dockerRepo) deploy(file, stage string) {
	if !slices.ContainsFunc(d.deployed[file], func(s string) bool { return strings.EqualFold(s, stage) }) {
		d.deployed[file] = append(d.deployed[file], stage)
	}
}

// docker runs the Docker kit over the repository's Dockerfiles and Compose
// files: hadolint and the ShellCheck codes it runs, BuildKit's checks, and
// the kit's own. The project's exceptions in agentic-kit.yaml lift findings
// file by file; a comment in a Dockerfile lifts none.
func Check(ctx context.Context, r *step.Repo) error {
	if len(r.Matched(isDockerfile))+len(r.Matched(IsCompose)) == 0 {
		return step.Inapplicable("the repository has no Dockerfile or Compose file")
	}

	d, err := readRepo(r, ctx)
	if err != nil {
		return err
	}

	problems := slices.Concat(d.problems, []error{r.JudgeLines(d.dockerfiles, dockerComment)})

	for _, file := range r.Matched(func(file string) bool { return slices.Contains(hadolintFiles(), path.Base(file)) }) {
		problems = append(problems, fmt.Errorf("%s: the Docker kit gives hadolint its settings, and hadolint run by kit check never reads this file: "+
			"remove it, and write an exception in %s under docker.exceptions instead", file, step.ProjectFile))
	}

	findings, err := runHadolint(r, ctx, d.kit, d.dockerfiles)
	if err != nil {
		return errors.Join(append(problems, err)...)
	}

	for _, file := range d.dockerfiles {
		data, err := r.Read(file)
		if err != nil {
			return err
		}

		findings = append(findings, d.kit.Dockerfile(ctx, file, data, d.deployed[file])...)
		findings = append(findings, d.kit.Dockerignore(file, d.has)...)
	}

	for _, file := range d.composes {
		findings = append(findings, d.compose[file].Findings...)
	}

	return errors.Join(append(problems, d.lift(findings, false)...)...)
}

// lift lifts the findings the project's exceptions name, and returns the
// rest as one error, with the exceptions that lifted nothing.
func (d *dockerRepo) lift(findings []Finding, vulnerabilities bool) []error {
	kept, unused := d.project.Lift(findings, vulnerabilities)
	Sort(kept)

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
func ScanImages(ctx context.Context, r *step.Repo) error {
	if len(r.Matched(isDockerfile))+len(r.Matched(IsCompose)) == 0 {
		return step.Inapplicable("the repository has no Dockerfile or Compose file")
	}

	d, err := readRepo(r, ctx)
	if err != nil {
		return err
	}

	var images []Image

	for _, file := range d.dockerfiles {
		data, err := r.Read(file)
		if err != nil {
			return err
		}

		images = append(images, d.kit.Images(file, data, d.deployed[file])...)
	}

	for _, file := range d.composes {
		images = append(images, d.compose[file].Images...)
	}

	if len(images) == 0 {
		return step.Inapplicable("the repository deploys no image from a registry")
	}

	// Each image is scanned once, and its findings are told where each file names it.
	byRef := map[string][]Image{}
	for _, img := range images {
		byRef[img.Ref] = append(byRef[img.Ref], img)
	}

	problems := d.problems

	var findings []Finding

	for _, ref := range slices.Sorted(maps.Keys(byRef)) {
		// Empty settings on standard input: osv-scanner reads no osv-scanner.toml of the repository.
		stdout, stderr, err := step.Execute(ctx, r.Dir, "", nil, "osv-scanner", ImageScanArgs(ref)...)

		for _, img := range byRef[ref] {
			found, readErr := Vulnerabilities(img, []byte(stdout))
			if readErr != nil {
				problems = append(problems, fmt.Errorf("scan %s: %w", ref, step.Failure(stdout, stderr, cmp.Or(err, readErr))))

				break
			}

			findings = append(findings, found...)
		}
	}

	return errors.Join(append(problems, d.lift(findings, true)...)...)
}

// dockerProject reads the docker section of the project's agentic-kit.yaml.
func dockerProject(r *step.Repo, k *Kit) (*Project, error) {
	data, err := os.ReadFile(filepath.Join(r.Module, step.ProjectFile))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", step.ProjectFile, err)
	}

	return k.ParseProject(data, step.ProjectFile)
}

// hadolint runs hadolint over the Dockerfiles with the kit's settings on its
// standard input. Without -c it reads a file in the folder it runs in, and
// then the user's own (src/Hadolint/Config/Configfile.hs, v2.16.1).
func runHadolint(r *step.Repo, ctx context.Context, k *Kit, files []string) ([]Finding, error) {
	if len(files) == 0 {
		return nil, nil
	}

	args := []string{"--no-color", "--format", "json", "--config", step.NoSettings}
	for _, file := range files {
		args = append(args, "./"+file)
	}

	stdout, stderr, err := step.Execute(ctx, r.Dir, string(k.HadolintConfig()), nil, "hadolint", args...)

	// hadolint prints a settings file it cannot parse, and lints without it (app/Main.hs).
	if strings.Contains(stderr, "Error parsing your config file") {
		return nil, fmt.Errorf("hadolint cannot parse the kit's settings and ran without them\n%s", strings.TrimSpace(stderr))
	}

	// hadolint exits 1 when it finds something, and prints what it found.
	found, readErr := HadolintFindings([]byte(stdout))
	if readErr != nil {
		return nil, step.Failure(stdout, stderr, cmp.Or(err, readErr))
	}

	return found, nil
}

// dockerComment refuses the comments that turn hadolint's or BuildKit's
// checks off. --disable-ignore-pragma leaves hadolint reading
// `# hadolint shell=`, which turns every ShellCheck rule off for a shell it
// does not check (src/Hadolint/Pragma.hs, Rule/Shellcheck.hs at v2.16.1). A
// check directive turns BuildKit's checks off, or makes them errors, for the
// file (frontend/dockerfile/dockerfile2llb/convert.go at v0.35.2).
var dockerComment = step.EachLine(step.Refused(regexp.MustCompile(`(?i)^\s*#\s*(hadolint\s|check\s*=)`),
	"hadolint or check", "agentic-kit.yaml under docker.exceptions"))
