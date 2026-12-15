package kubernetes

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// ErrNothing is what Run returns for a repository without manifests or
// charts.
var ErrNothing = errors.New("the repository has no Kubernetes manifest or Helm chart")

// chartDir is a chart of the repository.
type chartDir struct {
	path    string
	name    string
	library bool
	// sub is set for a chart in another chart's charts folder: it renders
	// with its parent.
	sub          bool
	dependencies []map[string]any
}

// run is one check of a repository.
type run struct {
	kit     *Kit
	project *Project
	repo    string
	tmp     string
	env     []string
	// objects are every object, of manifests and renders; files maps a file
	// a tool reads to the objects in it.
	objects []*object
	files   map[string][]*object
	// manifests and renders are the files kubeconform and kube-linter read:
	// repository paths, and renders in tmp.
	manifests []string
	renders   []string
	found     []Finding
}

// Run checks the Kubernetes manifests and Helm charts among files, the
// repository's files with forward slashes, relative to repo. It returns the
// findings no exception lifts, and an error for anything that stops a check.
func Run(ctx context.Context, repo string, files []string, project *Project) (found []Finding, err error) {
	k, err := Load()
	if err != nil {
		return nil, err
	}

	if err = project.Validate(k); err != nil {
		return nil, err
	}

	r := &run{kit: k, project: project, repo: repo, files: map[string][]*object{}}

	charts, manifests, err := r.discover(files)
	if err != nil {
		return nil, err
	}

	if len(charts) == 0 && len(manifests) == 0 {
		return nil, ErrNothing
	}

	if err = r.versions(ctx); err != nil {
		return nil, err
	}

	if r.tmp, err = os.MkdirTemp("", "kit-kubernetes-"); err != nil {
		return nil, err
	}

	defer func() { err = errors.Join(err, os.RemoveAll(r.tmp)) }()

	r.env = toolEnv(r.tmp)

	if err = r.readManifests(manifests); err != nil {
		return nil, err
	}

	for _, c := range charts {
		if err = r.chart(ctx, c, files); err != nil {
			return nil, err
		}
	}

	if err = r.validate(ctx); err != nil {
		return nil, err
	}

	if err = r.lint(ctx); err != nil {
		return nil, err
	}

	if err = r.own(); err != nil {
		return nil, err
	}

	return r.except()
}

// toolEnv is the environment of the tools: the kit's own, less what changes
// what they read or where they reach, and Helm's folders in tmp, so no
// repository, plugin or cluster of the machine's Helm is used.
func toolEnv(tmp string) []string {
	env := slices.DeleteFunc(os.Environ(), func(variable string) bool {
		name, _, _ := strings.Cut(variable, "=")

		return strings.HasPrefix(name, "HELM_") || strings.HasPrefix(name, "KUBECONFORM_") || name == "KUBECONFIG"
	})

	for _, folder := range []string{"CACHE", "CONFIG", "DATA"} {
		env = append(env, "HELM_"+folder+"_HOME="+filepath.Join(tmp, "helm", strings.ToLower(folder)))
	}

	return append(env, "KUBECONFIG="+filepath.Join(tmp, "helm", "no-kubeconfig"))
}

// discover finds the charts and the manifests among the files. A file in a
// testdata folder is test data, and the project's skip list names files that
// only look like manifests.
func (r *run) discover(files []string) ([]chartDir, []string, error) {
	charts, err := r.findCharts(files)
	if err != nil {
		return nil, nil, err
	}

	var values []string

	for _, c := range r.project.Charts {
		if !slices.ContainsFunc(charts, func(found chartDir) bool { return found.path == c.Path }) {
			return nil, nil, fmt.Errorf("agentic-kit.yaml: kubernetes: charts: %s has no Chart.yaml", c.Path)
		}

		for _, v := range c.Values {
			if !slices.Contains(files, v) {
				return nil, nil, fmt.Errorf("agentic-kit.yaml: kubernetes: charts: %s: values file %s is not in the repository", c.Path, v)
			}
		}

		values = append(values, c.Values...)
	}

	var manifests []string

	for _, file := range files {
		ext := path.Ext(file)
		if ext != ".yaml" && ext != ".yml" || testData(file) || r.project.skipped(file) || slices.Contains(values, file) ||
			slices.ContainsFunc(charts, func(c chartDir) bool { return strings.HasPrefix(file, c.path+"/") }) {
			continue
		}

		data, err := r.read(file)
		if err != nil {
			return nil, nil, err
		}

		objects, err := parseObjects(file, data)
		if len(objects) > 0 || err != nil && looksLikeManifest(data) {
			manifests = append(manifests, file)
		}
	}

	return charts, manifests, nil
}

// findCharts reads the Chart.yaml of each chart among the files.
func (r *run) findCharts(files []string) ([]chartDir, error) {
	var charts []chartDir

	for _, file := range files {
		if path.Base(file) != "Chart.yaml" || testData(file) || r.project.skipped(file) {
			continue
		}

		data, err := r.read(file)
		if err != nil {
			return nil, err
		}

		var meta struct {
			Name         string           `yaml:"name"`
			Type         string           `yaml:"type"`
			Dependencies []map[string]any `yaml:"dependencies"`
			Other        map[string]any   `yaml:",inline"`
		}

		if err = decodeOne(data, file, &meta); err != nil {
			return nil, err
		}

		dir := path.Dir(file)
		charts = append(charts, chartDir{
			path: dir, name: meta.Name, library: meta.Type == "library", dependencies: meta.Dependencies,
			sub: path.Base(path.Dir(dir)) == "charts" && slices.Contains(files, path.Dir(path.Dir(dir))+"/Chart.yaml"),
		})
	}

	return charts, nil
}

func testData(file string) bool {
	return slices.Contains(strings.Split(path.Dir(file), "/"), "testdata")
}

func (r *run) read(file string) ([]byte, error) {
	root, err := os.OpenRoot(r.repo)
	if err != nil {
		return nil, err
	}

	data, err := root.ReadFile(file)

	return data, errors.Join(err, root.Close())
}

// versions checks that the tools on PATH are the pinned releases: another
// release has other checks.
func (r *run) versions(ctx context.Context) error {
	var problems []error

	for _, tool := range []struct {
		name, want string
		args       []string
	}{
		{"helm", r.kit.Helm, []string{"version", "--short"}},
		{"kubeconform", r.kit.Kubeconform, []string{"-v"}},
		{"kube-linter", strings.TrimPrefix(r.kit.KubeLinter, "v"), []string{"version"}},
	} {
		if _, err := exec.LookPath(tool.name); err != nil {
			problems = append(problems, fmt.Errorf("%s is not installed: tools/README.md lists the tools and how to install them", tool.name))

			continue
		}

		out, err := exec.CommandContext(ctx, tool.name, tool.args...).Output()
		if err != nil {
			problems = append(problems, fmt.Errorf("%s %s: %w", tool.name, strings.Join(tool.args, " "), err))

			continue
		}

		got, _, _ := strings.Cut(strings.TrimSpace(string(out)), "+")
		if got != tool.want {
			problems = append(problems, fmt.Errorf("%s is %s, and the kit checks with %s: install %s %s", tool.name, got, tool.want, tool.name, tool.want))
		}
	}

	return errors.Join(problems...)
}

// readManifests reads the objects of the manifests and refuses Kustomize,
// which the kit does not render.
func (r *run) readManifests(manifests []string) error {
	var problems []error

	for _, file := range manifests {
		data, err := r.read(file)
		if err != nil {
			return err
		}

		r.found = append(r.found, suppressed(file, data)...)
		r.manifests = append(r.manifests, file)

		// A manifest that does not parse has no objects here: kubeconform
		// reads it and says why.
		objects, err := parseObjects(file, data)
		if err != nil {
			continue
		}

		for i := range objects {
			o := &objects[i]
			if o.kind == "Kustomization" && strings.HasPrefix(o.apiVersion, "kustomize.config.k8s.io/") {
				problems = append(problems, fmt.Errorf("%s: the kit checks manifests and Helm charts, and does not render Kustomize: "+
					"commit the manifests it builds, or make a chart", file))
			}

			o.unit = path.Dir(file)
			r.add(file, o)
		}
	}

	return errors.Join(problems...)
}

func (r *run) add(file string, o *object) {
	r.objects = append(r.objects, o)
	r.files[file] = append(r.files[file], o)
}

// chart checks a chart's files and Chart.yaml, then lints and renders it
// once for each values file the project names, or once with its own.
func (r *run) chart(ctx context.Context, c chartDir, files []string) error {
	for _, file := range files {
		if strings.HasPrefix(file, c.path+"/") {
			data, err := r.read(file)
			if err != nil {
				return err
			}

			r.found = append(r.found, suppressed(file, data)...)
		}
	}

	r.chartFiles(c, files)

	if c.sub {
		return nil
	}

	settings := Chart{Path: c.path}
	if i := slices.IndexFunc(r.project.Charts, func(s Chart) bool { return s.Path == c.path }); i >= 0 {
		settings = r.project.Charts[i]
	}

	values := settings.Values
	if len(values) == 0 {
		values = []string{""}
	}

	for _, v := range values {
		if err := r.helmLint(ctx, c, v); err != nil {
			return err
		}

		if c.library {
			continue
		}

		if err := r.render(ctx, c, settings, v); err != nil {
			return err
		}
	}

	return nil
}

// chartFiles runs the checks on a chart's own files: its values schema and
// its dependencies.
func (r *run) chartFiles(c chartDir, files []string) {
	if !c.library {
		schema := c.path + "/values.schema.json"
		if !slices.Contains(files, schema) {
			r.found = append(r.found, Finding{Path: c.path + "/Chart.yaml", Check: "values-schema", Message: "the chart has no values.schema.json, " +
				"so Helm takes any value, a misspelt one too: add one that lists each value the chart reads, with additionalProperties: false at the top"})
		} else if data, err := r.read(schema); err == nil {
			var top struct {
				AdditionalProperties any `json:"additionalProperties"`
			}

			if json.Unmarshal(data, &top) != nil || top.AdditionalProperties != false {
				r.found = append(r.found, Finding{Path: schema, Check: "values-schema", Message: "the schema takes values it does not list, " +
					"so a misspelt value passes: set additionalProperties: false at the top, and list the subcharts' and global values the chart passes on"})
			}
		}
	}

	for _, d := range c.dependencies {
		version := fmt.Sprint(d["version"])
		if !exactVersion.MatchString(version) {
			r.found = append(r.found, Finding{Path: c.path + "/Chart.yaml", Check: "chart-dependency-version", Message: fmt.Sprintf(
				"dependency %v takes version %q, which resolves to another release when the lock is rebuilt: pin one exact version", d["name"], version)})
		}
	}
}

// helmLintLine is a line of helm lint's output that fails the strict lint.
var helmLintLine = regexp.MustCompile(`^\[(ERROR|WARNING)\] ([^:]*): (.*)$`)

// helmLint runs helm lint --strict, which fails on its warnings too.
func (r *run) helmLint(ctx context.Context, c chartDir, values string) error {
	args := []string{"lint", "--strict", "--quiet", "--kube-version", strings.TrimPrefix(r.kit.Kubernetes, "v"), "./" + c.path}
	if values != "" {
		args = append(args, "--values", "./"+values)
	}

	stdout, stderr, err := r.execute(ctx, r.repo, "helm", args...)

	reported := false

	for line := range strings.Lines(stdout) {
		m := helmLintLine.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}

		reported = true
		file := c.path + "/Chart.yaml"
		if where := strings.TrimSuffix(m[2], "/"); where != "" {
			file = c.path + "/" + where
		}

		r.found = append(r.found, Finding{Path: file, Check: "helm-lint", Render: values, Message: m[3]})
	}

	if err != nil && !reported {
		return fmt.Errorf("helm lint %s: %w\n%s%s", c.path, err, stdout, stderr)
	}

	return nil
}

// render runs helm template and reads the objects of the render; the file
// it writes goes to kubeconform and kube-linter, in a folder of its own, so
// kube-linter checks it as one group.
func (r *run) render(ctx context.Context, c chartDir, settings Chart, values string) error {
	release := cmp.Or(settings.Release, c.name)
	args := []string{"template", release, "./" + c.path, "--include-crds", "--kube-version", strings.TrimPrefix(r.kit.Kubernetes, "v")}

	if settings.Namespace != "" {
		args = append(args, "--namespace", settings.Namespace)
	}

	if values != "" {
		args = append(args, "--values", "./"+values)
	}

	stdout, stderr, err := r.execute(ctx, r.repo, "helm", args...)
	if err != nil {
		return fmt.Errorf("helm template %s: %w\n%s", c.path, err, strings.TrimSpace(stderr))
	}

	render := cmp.Or(values, c.path+"/values.yaml")

	objects, err := parseRender(c.path, c.name, []byte(stdout))
	if err != nil {
		return err
	}

	dir := filepath.Join(r.tmp, "renders", strconv.Itoa(len(r.renders)))
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	file := filepath.Join(dir, "render.yaml")
	if err = os.WriteFile(file, []byte(stdout), 0o600); err != nil {
		return err
	}

	r.renders = append(r.renders, file)

	for i := range objects {
		o := &objects[i]
		o.unit = c.path + "#" + render
		o.render = render
		r.add(file, o)
	}

	return nil
}

// execute runs a tool in dir with the tools' environment.
func (r *run) execute(ctx context.Context, dir, name string, args ...string) (stdout, stderr string, err error) {
	var out, said bytes.Buffer

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = r.env
	cmd.Stdout = &out
	cmd.Stderr = &said
	err = cmd.Run()

	return out.String(), said.String(), err
}

// kubeconformResource is the part of kubeconform's JSON output the kit
// reads (pkg/output/json.go, v0.8.0).
type kubeconformResource struct {
	Filename         string `json:"filename"`
	Kind             string `json:"kind"`
	Name             string `json:"name"`
	Version          string `json:"version"`
	Status           string `json:"status"`
	Msg              string `json:"msg"`
	ValidationErrors []struct {
		Path string `json:"path"`
		Msg  string `json:"msg"`
	} `json:"validationErrors"`
}

// validate runs kubeconform over the manifests and renders, strict, against
// the vendored schemas and the schemas of the repository's own CRDs, and
// nothing from the network.
func (r *run) validate(ctx context.Context) (err error) {
	var tmp *os.Root

	tmp, err = os.OpenRoot(r.tmp)
	if err != nil {
		return err
	}

	defer func() { err = errors.Join(err, tmp.Close()) }()

	for _, dir := range []string{"schemas", "crds"} {
		if err = tmp.Mkdir(dir, 0o700); err != nil {
			return err
		}
	}

	if err = within(tmp, "schemas", extractSchemas); err != nil {
		return err
	}

	if err = within(tmp, "crds", func(root *os.Root) error { return writeCRDSchemas(r.objects, root) }); err != nil {
		return err
	}

	// kubeconform reads a schema location as a URL, where a # in the path of
	// the temporary folder would start the fragment: it runs in that folder,
	// and the locations are relative to it.
	//
	// The schema repository has no schema of CustomResourceDefinition itself
	// (yannh/kubernetes-json-schema#39): a CRD is read for the schemas of its
	// kinds, and a custom resource of a CRD without one has no schema.
	args := []string{
		"-strict", "-summary=false", "-output", "json", "-kubernetes-version", strings.TrimPrefix(r.kit.Kubernetes, "v"),
		"-skip", "CustomResourceDefinition",
		"-schema-location", "schemas/{{ .ResourceKind }}{{ .KindSuffix }}.json",
		"-schema-location", "crds/" + crdSchemaName,
	}
	args = append(args, r.inputs()...)

	stdout, stderr, err := r.execute(ctx, r.tmp, "kubeconform", args...)

	var out struct {
		Resources []kubeconformResource `json:"resources"`
	}

	if jsonErr := json.Unmarshal([]byte(stdout), &out); jsonErr != nil {
		return fmt.Errorf("kubeconform: %w: %w\n%s", err, jsonErr, strings.TrimSpace(stderr))
	}

	for _, res := range out.Resources {
		if res.Status != "statusInvalid" && res.Status != "statusError" {
			continue
		}

		message := res.Msg
		if len(res.ValidationErrors) > 0 {
			var parts []string
			for _, v := range res.ValidationErrors {
				parts = append(parts, cmp.Or(v.Path, "/")+": "+v.Msg)
			}

			message = strings.Join(parts, "; ")
		}

		if res.Status == "statusError" && strings.Contains(res.Msg, "could not find schema") {
			message += ": the kind is not in Kubernetes " + r.kit.Kubernetes + " and no CustomResourceDefinition of the repository defines it; " +
				"move to the kind's current API version, commit the CRD, or take an exception for a kind whose CRD another chart installs"
		}

		r.found = append(r.found, r.toolFinding("kubeconform", r.fromInput(res.Filename), res.Kind, "", res.Name, message))
	}

	return nil
}

// inputs are the files kubeconform and kube-linter read, by their absolute
// paths: the manifests of the repository, and the renders in tmp.
func (r *run) inputs() []string {
	inputs := make([]string, 0, len(r.manifests)+len(r.renders))
	for _, m := range r.manifests {
		inputs = append(inputs, filepath.Join(r.repo, filepath.FromSlash(m)))
	}

	return append(inputs, r.renders...)
}

// fromInput maps a path a tool prints to the file of r.files: a render as
// it is, a manifest relative to the repository.
func (r *run) fromInput(name string) string {
	if strings.HasPrefix(name, r.tmp) {
		return name
	}

	if rel, err := filepath.Rel(r.repo, name); err == nil {
		name = rel
	}

	return filepath.ToSlash(name)
}

// within runs write on a folder of root.
func within(root *os.Root, dir string, write func(*os.Root) error) error {
	sub, err := root.OpenRoot(dir)
	if err != nil {
		return err
	}

	return errors.Join(write(sub), sub.Close())
}

// toolFinding is a tool's finding on an object of a file, at the object's
// path and line when the file holds it.
func (r *run) toolFinding(check, file, kind, namespace, name, message string) Finding {
	for _, o := range r.files[file] {
		if o.kind == kind && o.name == name && (namespace == "" || o.namespace == namespace) {
			return o.finding(check, message)
		}
	}

	object := ""
	if kind != "" {
		object = kind + "/" + name
	}

	if strings.HasPrefix(file, r.tmp) {
		file = "a chart render"
	}

	return Finding{Path: file, Check: check, Object: object, Message: message}
}

// kubeLinterReport is the part of kube-linter's JSON output the kit reads
// (pkg/command/lint/command.go, v0.8.3).
type kubeLinterReport struct {
	Reports []struct {
		Check       string `json:"Check"`
		Remediation string `json:"Remediation"`
		Diagnostic  struct {
			Message string `json:"Message"`
		} `json:"Diagnostic"`
		Object struct {
			Metadata struct {
				FilePath string `json:"FilePath"`
			} `json:"Metadata"`
			K8sObject struct {
				Namespace        string `json:"Namespace"`
				Name             string `json:"Name"`
				GroupVersionKind struct {
					Kind string `json:"Kind"`
				} `json:"GroupVersionKind"`
			} `json:"K8sObject"`
		} `json:"Object"`
	} `json:"Reports"`
}

// lint runs kube-linter with the checks that are on and none it adds by
// itself, from a folder of its own: kube-linter finds a configuration by
// name, so a file beside it could take its place.
func (r *run) lint(ctx context.Context) error {
	dir := filepath.Join(r.tmp, "kube-linter")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	config := filepath.Join(dir, ConfigFile)
	if err := os.WriteFile(config, r.kit.Config(), 0o600); err != nil {
		return err
	}

	args := append([]string{"lint", "--config", config, "--format", "json"}, r.inputs()...)

	stdout, stderr, err := r.execute(ctx, r.repo, "kube-linter", args...)

	var out kubeLinterReport
	if jsonErr := json.Unmarshal([]byte(stdout), &out); jsonErr != nil {
		return fmt.Errorf("kube-linter: %w: %w\n%s", err, jsonErr, strings.TrimSpace(stderr))
	}

	for _, report := range out.Reports {
		o := report.Object
		message := report.Diagnostic.Message
		if report.Remediation != "" {
			message += ": " + report.Remediation
		}

		r.found = append(r.found, r.toolFinding(report.Check, r.fromInput(o.Metadata.FilePath),
			o.K8sObject.GroupVersionKind.Kind, o.K8sObject.Namespace, o.K8sObject.Name, message))
	}

	return nil
}

// own runs the kit's own checks and the Pod Security checks.
func (r *run) own() error {
	version, err := podSecurityVersion(r.kit.Kubernetes)
	if err != nil {
		return err
	}

	checks := podSecurityChecks(version)
	on := On(r.kit.PodSecurity)
	pods := map[*object]*pod{}

	for _, o := range r.objects {
		if !makesPods(o) {
			continue
		}

		// A pod of the wrong types breaks the schema of its kind, which every
		// kind that makes pods has: kubeconform reports it.
		p, err := podOf(o)
		if err != nil {
			continue
		}

		pods[o] = p
		r.found = append(r.found, podSecurity(o, p, checks, on)...)
	}

	r.found = append(r.found, serviceReadiness(r.objects, pods)...)
	r.found = append(r.found, serviceAccountToken(r.objects, pods)...)
	r.found = append(r.found, duplicates(r.objects)...)

	return nil
}

// except drops the findings an exception lifts, keeps those of checks that
// are off, and reports an exception that lifts nothing: what it excepted is
// gone, and so must it be.
func (r *run) except() ([]Finding, error) {
	used := make([]bool, len(r.project.Exceptions))

	var kept []Finding

	for _, f := range sortFindings(noted(r.found)) {
		lifted := false

		for i := range r.project.Exceptions {
			if r.project.Exceptions[i].lifts(&f) {
				used[i], lifted = true, true
			}
		}

		if !lifted {
			kept = append(kept, f)
		}
	}

	var problems []error

	for i, e := range r.project.Exceptions {
		if !used[i] {
			problems = append(problems, fmt.Errorf("agentic-kit.yaml: kubernetes: exception %d (%s %s%s) lifts no finding: remove it", i+1, e.Check, e.Object, e.Path))
		}
	}

	return kept, errors.Join(problems...)
}
