package docker

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/compose-spec/compose-go/v2/cli"
	"github.com/compose-spec/compose-go/v2/loader"
	"github.com/compose-spec/compose-go/v2/template"
	"github.com/compose-spec/compose-go/v2/types"
	"go.yaml.in/yaml/v4"
)

// composeName matches the names Docker Compose reads by default
// (compose.yaml, compose.yml, docker-compose.yaml, docker-compose.yml), and
// those with a part between, such as compose.dev.yaml or
// docker-compose-test.yml, which a project names with -f.
var composeName = regexp.MustCompile(`^(docker-)?compose([.-][\w.-]+)?\.ya?ml$`)

// IsCompose reports whether a file is a Compose file by its name.
func IsCompose(file string) bool { return composeName.MatchString(path.Base(file)) }

// maxVariables caps the variables a file may require: each costs one load.
const maxVariables = 100

// ComposeFile is what the checks of one Compose file found, and what it
// tells the other checks.
type ComposeFile struct {
	Findings []Finding
	// Builds are the Dockerfiles its services build, with the stage each
	// deploys when it names one with build.target.
	Builds []Target
	// Images are the images its services pull from a registry.
	Images []Image
	// Includes are the files of the repository it includes, which are checked
	// as Compose files whatever their names.
	Includes []string
}

// Compose checks the Compose file named file, relative to the repository at
// repo. It loads the file as Docker Compose does, with no environment and no
// .env file, so every run reads the same: a variable the file requires gets
// a stand-in value. has reports whether the repository has a file.
func (k *Kit) Compose(ctx context.Context, repo, file string, data []byte, has func(string) bool) *ComposeFile {
	var raw yaml.Node
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return &ComposeFile{Findings: []Finding{k.composeFinding(file, 1, "compose-schema", err.Error())}}
	}

	c := compose{kit: k, file: file, raw: &raw}
	c.includes(has)

	full := filepath.Join(repo, filepath.FromSlash(file))

	project, err := loadCompose(ctx, full)
	if err != nil {
		// compose-go names the file by its full path.
		what := strings.ReplaceAll(err.Error(), full, file)

		c.Findings = append(c.Findings, k.composeFinding(file, 1, "compose-schema", what))

		return &c.ComposeFile
	}

	for _, name := range slices.Sorted(func(yield func(string) bool) {
		for n := range project.Services {
			if !yield(n) {
				return
			}
		}
	}) {
		c.service(project.Services[name], repo, has)
	}

	return &c.ComposeFile
}

// includes reads the files the Compose file includes: a path, or the path or
// paths of an entry, relative to the file's folder. A remote one, from Git
// or a registry, is not the repository's to check.
func (c *compose) includes(has func(string) bool) {
	list := lookup(c.raw, "include")
	if list == nil || list.Kind != yaml.SequenceNode {
		return
	}

	for _, entry := range list.Content {
		paths := []*yaml.Node{entry}

		if entry.Kind == yaml.MappingNode {
			switch p := lookup(entry, "path"); {
			case p == nil:
				paths = nil
			case p.Kind == yaml.SequenceNode:
				paths = p.Content
			default:
				paths = []*yaml.Node{p}
			}
		}

		for _, p := range paths {
			if p.Kind != yaml.ScalarNode || strings.Contains(p.Value, "://") || strings.HasPrefix(p.Value, "git@") || path.IsAbs(p.Value) {
				continue
			}

			included := path.Join(path.Dir(c.file), p.Value)

			switch {
			case has(included):
				c.Includes = append(c.Includes, included)
			case c.kit.own("compose-schema").State == stateOn:
				c.Findings = append(c.Findings, c.kit.composeFinding(c.file, p.Line, "compose-schema", "it includes "+included+", which the repository does not have"))
			}
		}
	}
}

// loadCompose loads a Compose file with stand-ins for the variables it requires.
func loadCompose(ctx context.Context, file string) (*types.Project, error) {
	var env []string

	for range maxVariables {
		options, err := cli.NewProjectOptions([]string{file},
			cli.WithWorkingDirectory(filepath.Dir(file)),
			cli.WithName("kit"),
			cli.WithEnv(env),
			cli.WithInterpolation(true),
			cli.WithConsistency(true),
			cli.WithResolvedPaths(true),
			cli.WithoutEnvironmentResolution,
			cli.WithoutLabelsResolution,
			cli.WithLoadOptions(func(o *loader.Options) { o.SkipInclude = true }),
		)
		if err != nil {
			return nil, err
		}

		project, err := options.LoadProject(ctx)

		var missing *template.MissingRequiredError
		if !errors.As(err, &missing) {
			return project, err
		}

		// A number stands in, since a port or a count may require it.
		env = append(env, missing.Variable+"=0")
	}

	return nil, fmt.Errorf("it requires more than %d variables", maxVariables)
}

// compose is one run of the checks over a Compose file.
type compose struct {
	ComposeFile

	kit  *Kit
	file string
	raw  *yaml.Node
}

func (k *Kit) composeFinding(file string, at int, rule, what string) Finding {
	return Finding{File: file, Line: at, Rule: rule, Message: what + ": " + k.own(rule).Message}
}

func (c *compose) report(service, key, rule, what string) {
	if c.kit.own(rule).State == stateOn {
		c.Findings = append(c.Findings, c.kit.composeFinding(c.file, lineOf(c.raw, "services", service, key), rule, "service "+service+": "+what))
	}
}

// unconfined are the security_opt values that turn a confinement off.
var unconfined = regexp.MustCompile(`^(seccomp|apparmor)[:=]unconfined$|^label[:=]disable$|^systempaths[:=]unconfined$`)

func (c *compose) service(s types.ServiceConfig, repo string, has func(string) bool) {
	c.privileges(s)
	c.isolation(s)
	c.source(s, repo, has)
}

// privileges checks what gives the container the host's powers.
func (c *compose) privileges(s types.ServiceConfig) {
	if s.Privileged {
		c.report(s.Name, "privileged", "compose-privileged", "privileged: true")
	}

	for key, hooks := range map[string][]types.ServiceHook{"post_start": s.PostStart, "pre_stop": s.PreStop} {
		if slices.ContainsFunc(hooks, func(h types.ServiceHook) bool { return h.Privileged }) {
			c.report(s.Name, key, "compose-privileged", "a privileged "+key+" hook")
		}
	}

	if slices.ContainsFunc(s.CapAdd, func(c string) bool { return strings.EqualFold(c, "ALL") }) {
		c.report(s.Name, "cap_add", "compose-privileged", "cap_add: ALL")
	}
}

// isolation checks what takes the container out of its own namespaces and filters.
func (c *compose) isolation(s types.ServiceConfig) {
	for _, opt := range s.SecurityOpt {
		if unconfined.MatchString(strings.ToLower(opt)) {
			c.report(s.Name, "security_opt", "compose-unconfined", "security_opt: "+opt)
		}
	}

	for _, v := range s.Volumes {
		if base := path.Base(filepath.ToSlash(v.Source)); v.Type == types.VolumeTypeBind && (base == "docker.sock" || base == "podman.sock") {
			c.report(s.Name, "volumes", "compose-docker-socket", "mounts "+v.Source)
		}
	}

	for key, value := range map[string]string{
		"network_mode": s.NetworkMode, "pid": s.Pid, "ipc": s.Ipc, "uts": s.Uts, "cgroup": s.Cgroup, "userns_mode": s.UserNSMode,
	} {
		if value == "host" {
			c.report(s.Name, key, "compose-host-namespace", key+": host")
		}
	}
}

// source checks where the service's image comes from: a registry, or a build.
func (c *compose) source(s types.ServiceConfig, repo string, has func(string) bool) {
	if s.Build == nil {
		// The file's own text: a variable in it is the deployer's to pin.
		if image := scalar(c.raw, "services", s.Name, "image"); !strings.Contains(image, "$") && s.Image != "" {
			if !Pinned(s.Image) {
				c.report(s.Name, "image", "compose-pinned-image", "image "+s.Image)
			}

			c.Images = append(c.Images, Image{File: c.file, Line: lineOf(c.raw, "services", s.Name, "image"), Ref: s.Image})
		}

		return
	}

	if s.Build.DockerfileInline != "" {
		c.report(s.Name, "build", "compose-inline-dockerfile", "dockerfile_inline")
	}

	c.buildIgnore(s, repo, has)
}

// buildIgnore checks that the build of a service reads an ignore file: one
// for its Dockerfile beside it, or a .dockerignore at the top of its context.
func (c *compose) buildIgnore(s types.ServiceConfig, repo string, has func(string) bool) {
	context, err := filepath.Rel(repo, s.Build.Context)
	if err != nil || !filepath.IsAbs(s.Build.Context) || strings.HasPrefix(context, "..") {
		// A Git URL or a folder outside the repository: nothing here to read.
		return
	}

	context = filepath.ToSlash(context)
	dockerfile := path.Join(context, filepath.ToSlash(s.Build.Dockerfile))

	if s.Build.DockerfileInline == "" && filepath.IsAbs(s.Build.Dockerfile) {
		if rel, err := filepath.Rel(repo, s.Build.Dockerfile); err == nil {
			dockerfile = filepath.ToSlash(rel)
		}
	}

	if s.Build.DockerfileInline == "" {
		c.Builds = append(c.Builds, Target{Dockerfile: dockerfile, Stage: s.Build.Target})
	}

	if !has(dockerfile+".dockerignore") && !has(path.Join(context, ".dockerignore")) {
		c.report(s.Name, "build", "dockerignore", "no .dockerignore in its build context "+context)
	}
}

// lookup returns the node at the keys under a mapping, or nil.
func lookup(n *yaml.Node, keys ...string) *yaml.Node {
	if n != nil && n.Kind == yaml.DocumentNode && len(n.Content) == 1 {
		n = n.Content[0]
	}

	for _, key := range keys {
		if n == nil || n.Kind != yaml.MappingNode {
			return nil
		}

		var next *yaml.Node

		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == key {
				next = n.Content[i+1]
				if key == keys[len(keys)-1] {
					// The key's own line, not the value's, which may be lines below.
					next = &yaml.Node{Kind: next.Kind, Value: next.Value, Line: n.Content[i].Line, Content: next.Content}
				}
			}
		}

		n = next
	}

	return n
}

// lineOf returns the line of the deepest of the keys the file has, or 1.
func lineOf(raw *yaml.Node, keys ...string) int {
	for n := len(keys); n > 0; n-- {
		if node := lookup(raw, keys[:n]...); node != nil {
			return node.Line
		}
	}

	return 1
}

// scalar returns the text of the value at the keys, or "".
func scalar(raw *yaml.Node, keys ...string) string {
	if node := lookup(raw, keys...); node != nil && node.Kind == yaml.ScalarNode {
		return node.Value
	}

	return ""
}
