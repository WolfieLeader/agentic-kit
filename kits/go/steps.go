package kit

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// govulncheck is the release of the dependency scan the check runs. It has no
// binary release: the go command builds it, and checks it against go.sum's
// public record.
const govulncheck = "golang.org/x/vuln/cmd/govulncheck@v1.10.0"

// Modules finds the Go modules of the repository that no run of the checks
// reads. The Go steps run ./... in the project's folder, and ./... leaves out
// a folder with a go.mod of its own (`go help packages`). Such a module is a
// project with its own agentic-kit.yaml and its own run, or test data in a
// testdata folder, which ./... leaves out as well.
func Modules(ctx context.Context, r *step.Repo) error {
	within, err := filepath.Rel(r.Dir, r.Module)
	if err != nil {
		return fmt.Errorf("find the project in the repository: %w", err)
	}

	own := path.Join(filepath.ToSlash(within), "go.mod")

	others := r.Matched(func(file string) bool { return path.Base(file) == "go.mod" && file != own })
	if len(others) == 0 {
		return step.Inapplicable("the repository has no other go.mod")
	}

	var unchecked []string

	for _, file := range others {
		folder := path.Dir(file)
		if !slices.Contains(strings.Split(folder, "/"), "testdata") && !slices.Contains(r.Files, path.Join(folder, ProjectFile)) {
			unchecked = append(unchecked, file)
		}
	}

	if len(unchecked) == 0 {
		return nil
	}

	return fmt.Errorf("no run of the checks reads these modules: the Go steps stop at a folder with a go.mod of its own. "+
		"Write an %s next to each go.mod and run kit check in its folder, or move a module that is test data into a folder named testdata.\n%s",
		ProjectFile, strings.Join(unchecked, "\n"))
}

// checkLintVersion checks that the installed golangci-lint is the release the
// configuration was rendered for: another one has other linters and checks.
func checkLintVersion(ctx context.Context, r *step.Repo) error {
	k, err := Built()
	if err != nil {
		return fmt.Errorf("load the kit: %w", err)
	}

	version, err := step.Output(ctx, r.Module, "golangci-lint", "version", "--short")
	if err != nil {
		return err
	}

	if got := "v" + strings.TrimSpace(version); got != k.Version {
		return fmt.Errorf("golangci-lint is %s, and the kit pins %s", got, k.Version)
	}

	return nil
}

// Lint runs golangci-lint, after checking its pinned version.
func Lint(ctx context.Context, r *step.Repo) error {
	if err := checkLintVersion(ctx, r); err != nil {
		return err
	}

	// golangci-lint lets one run at a time work, and a second one gives up
	// after five seconds. With this it waits: a hook is not failed by the
	// run an editor started.
	return step.Tool(ctx, r.Module, "golangci-lint", "run", "--allow-serial-runners", "./...")
}

// LintFix runs golangci-lint's formatters and auto-fixers, reporting any
// findings that require a manual fix.
func LintFix(ctx context.Context, r *step.Repo) error {
	if err := checkLintVersion(ctx, r); err != nil {
		return err
	}

	return step.Tool(ctx, r.Module, "golangci-lint", "run", "--fix", "--allow-serial-runners", "./...")
}

// Vet runs kit-vet (custom Go static analyzers + x/tools passes omitted from
// golangci-lint's govet): the go.mod tool, or else the one on PATH. Without
// either it fails, as every other missing tool does.
func Vet(ctx context.Context, r *step.Repo) error {
	// The project's go.mod pins its kit-vet; one on PATH may be another release.
	command := []string{"go", "tool", "kit-vet", "./..."}

	if !hasGoModTool(r, "kit-vet") {
		if _, err := exec.LookPath("kit-vet"); err != nil {
			return errors.New("kit-vet is not installed, and the kit's own analyzers would go unrun: " +
				"go get -tool github.com/WolfieLeader/agentic-kit/kits/go/analyzers/cmd/kit-vet (kits/go/analyzers/README.md)")
		}

		command = []string{"kit-vet", "./..."}
	}

	project, err := readProject(r)
	if err != nil {
		return err
	}

	// Some analyzers skip what a role does on purpose, such as a cli that
	// catches only SIGINT. An environment variable, not a flag: a kit-vet
	// pinned at an older release ignores it instead of failing.
	env := []string{roleEnv + "=" + project.Role}

	// kit-vet takes -tags and does nothing with it (x/tools v0.54.0,
	// go/analysis/internal/analysisflags/flags.go:86). The go command it
	// loads the packages with takes the tags from GOFLAGS.
	if len(project.Tags) > 0 {
		env = append(env, "GOFLAGS=-tags="+strings.Join(project.Tags, ","))
	}

	stdout, stderr, err := step.Execute(ctx, r.Module, "", env, command[0], command[1:]...)
	if err != nil {
		return step.Failure(stdout, stderr, err)
	}

	return nil
}

// roleEnv names the variable that tells kit-vet the project's role
// (analyzers.RoleEnv; TestVetPassesTheRole fails when the two differ).
const roleEnv = "AGENTIC_KIT_ROLE"

// buildTags returns the project's build tags, as -tags takes them.
func buildTags(r *step.Repo) (string, error) {
	project, err := readProject(r)
	if err != nil {
		return "", err
	}

	return strings.Join(project.Tags, ","), nil
}

// readProject reads the project's agentic-kit.yaml.
func readProject(r *step.Repo) (*Project, error) {
	root, err := os.OpenRoot(r.Module)
	if err != nil {
		return nil, fmt.Errorf("open the project folder: %w", err)
	}

	project, _, _, err := render(root)
	if err = errors.Join(err, root.Close()); err != nil {
		return nil, err
	}

	return project, nil
}

func hasGoModTool(r *step.Repo, name string) bool {
	root, err := os.OpenRoot(r.Module)
	if err != nil {
		return false
	}

	data, readErr := root.ReadFile("go.mod")
	_ = root.Close()
	if readErr != nil {
		return false
	}

	suffix := "/" + name
	inBlock := false

	for line := range strings.Lines(string(data)) {
		text, _, _ := strings.Cut(line, "//")
		fields := strings.Fields(text)
		if len(fields) == 0 {
			continue
		}

		switch {
		case fields[0] == "tool" && len(fields) >= 2 && fields[1] == "(":
			inBlock = true
		case inBlock && fields[0] == ")":
			inBlock = false
		case fields[0] == "tool" && len(fields) >= 2 && strings.HasSuffix(fields[1], suffix):
			return true
		case inBlock && strings.HasSuffix(fields[0], suffix):
			return true
		}
	}

	return false
}

// Tidy fails when go mod tidy would change go.mod or go.sum: -diff prints
// the change and writes nothing (`go help mod tidy`).
func Tidy(ctx context.Context, r *step.Repo) error {
	return step.Tool(ctx, r.Module, "go", "mod", "tidy", "-diff")
}

// The go command takes a space or a tab after the directive.
var generateLine = regexp.MustCompile(`(?m)^//go:generate[ \t]`)

// Generated runs go generate and fails when that changes a file: what is
// committed is then not what the generators write.
func Generated(ctx context.Context, r *step.Repo) error {
	before, err := snapshot(ctx, r)
	if err != nil {
		return err
	}

	generates := false
	for name, file := range before {
		generates = generates || path.Ext(name) == ".go" && file.generates
	}

	if !generates {
		return step.Inapplicable("no file has a //go:generate line")
	}

	if err = step.Tool(ctx, r.Module, "go", "generate", "./..."); err != nil {
		return err
	}

	after, err := snapshot(ctx, r)
	if err != nil {
		return err
	}

	var changed []string

	for name, file := range after {
		if old, was := before[name]; !was || old.sum != file.sum {
			changed = append(changed, name)
		}
	}

	for name := range before {
		if _, still := after[name]; !still {
			changed = append(changed, name)
		}
	}

	if len(changed) == 0 {
		return nil
	}

	slices.Sort(changed)

	return fmt.Errorf("go generate changed these files, so what is committed is stale: review and commit them.\n%s", strings.Join(changed, "\n"))
}

// content is what the generate step remembers of a file.
type content struct {
	sum       [sha256.Size]byte
	generates bool
}

// snapshot reads the project's files, by their paths relative to the module.
func snapshot(ctx context.Context, r *step.Repo) (map[string]content, error) {
	if err := r.List(ctx); err != nil {
		return nil, err
	}

	within, err := filepath.Rel(r.Dir, r.Module)
	if err != nil {
		return nil, fmt.Errorf("find the project in the repository: %w", err)
	}

	root, err := os.OpenRoot(r.Module)
	if err != nil {
		return nil, fmt.Errorf("open the project folder: %w", err)
	}

	files := map[string]content{}
	prefix := filepath.ToSlash(within) + "/"

	for _, file := range r.Files {
		name, inside := strings.CutPrefix(file, prefix)
		if within == "." {
			name, inside = file, true
		}

		if !inside {
			continue
		}

		data, err := fs.ReadFile(root.FS(), name)
		if err != nil {
			return nil, errors.Join(fmt.Errorf("read %s: %w", name, err), root.Close())
		}

		files[name] = content{sum: sha256.Sum256(data), generates: generateLine.Match(data)}
	}

	return files, root.Close()
}

// Dependencies runs govulncheck over the code the project's build tags
// build, and fails on a known vulnerability that code reaches.
func Dependencies(ctx context.Context, r *step.Repo) error {
	tags, err := buildTags(r)
	if err != nil {
		return err
	}

	// govulncheck v1.10.0 loads the packages with the tags of its -tags
	// (internal/scan/flags.go:44, internal/vulncheck/packages.go:201).
	return step.Tool(ctx, r.Module, "go", "run", govulncheck, "-tags="+tags, "./...")
}
