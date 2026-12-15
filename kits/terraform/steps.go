package terraform

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// The Terraform kit's steps read the terraform section of agentic-kit.yaml
// and the configuration files under the project folder that git tracks,
// leaving out testdata folders.

// tfProject is what the Terraform steps read once: the kit, the project's
// section, its files relative to the project folder, and the checks' scan.
type tfProject struct {
	kit     *Kit
	project *Project
	files   []string
	scan    *Scan
	sockets string
}

// only runs a step of the Terraform kit when the project has a terraform
// section, skips it when there is neither a section nor a configuration
// file, and fails when there are files and no section: they would go
// unchecked.
func only(ctx context.Context, r *step.Repo, run func(context.Context, *step.Repo, *tfProject) error) (err error) {
	t, err := load(r)
	if err != nil || t == nil {
		return err
	}

	// Providers and TFLint's rulesets are plugins that answer on Unix
	// sockets: the plugin's in PLUGIN_UNIX_SOCKET_DIR (go-plugin v1.8.0,
	// server.go:579), its broker's in TMPDIR (grpc_broker.go:378). A
	// socket's path holds at most 104 bytes on macOS, which a long TMPDIR
	// passes, so both get a short folder of their own.
	short := ""
	if info, statErr := os.Stat("/tmp"); statErr == nil && info.IsDir() {
		short = "/tmp"
	}

	if t.sockets, err = os.MkdirTemp(short, "kit-"); err != nil {
		return fmt.Errorf("make a folder for the plugins' sockets: %w", err)
	}

	defer func() { err = errors.Join(err, os.RemoveAll(t.sockets)) }()

	return run(ctx, r, t)
}

// Checks is the terraform checks step: the kit's own checks.
func Checks(ctx context.Context, r *step.Repo) error { return only(ctx, r, checks) }

// Format is the terraform fmt step.
func Format(ctx context.Context, r *step.Repo) error { return only(ctx, r, format) }

// TFLint is the tflint step.
func TFLint(ctx context.Context, r *step.Repo) error { return only(ctx, r, tflint) }

// Validate is the terraform validate step.
func Validate(ctx context.Context, r *step.Repo) error { return only(ctx, r, validate) }

// Init is the terraform init step of kit audit.
func Init(ctx context.Context, r *step.Repo) error { return only(ctx, r, install) }

// load reads the project's Terraform configuration, or returns nil when it
// has none.
func load(r *step.Repo) (*tfProject, error) {
	within, err := filepath.Rel(r.Dir, r.Module)
	if err != nil {
		return nil, fmt.Errorf("find the project in the repository: %w", err)
	}

	prefix := filepath.ToSlash(within) + "/"
	if within == "." {
		prefix = ""
	}

	t := &tfProject{}
	for _, file := range r.Files {
		if rest, ok := strings.CutPrefix(file, prefix); ok {
			t.files = append(t.files, rest)
		}
	}

	config := slices.ContainsFunc(t.files, func(file string) bool {
		return !Skipped(file) && (Configuration(file) || strings.Contains(path.Base(file), ".tofu"))
	})

	data, err := r.Read(path.Join(prefix, step.ProjectFile))
	if err != nil {
		return nil, err
	}

	if t.project, err = ParseProject(data); err != nil {
		return nil, err
	}

	switch {
	case t.project == nil && !config:
		return nil, step.Inapplicable("no terraform section in " + step.ProjectFile)
	case t.project == nil:
		return nil, fmt.Errorf("the project has Terraform files and %s has no terraform section to check them with. Write one, for example:\n\nterraform:\n  engine: opentofu", step.ProjectFile)
	}

	if t.kit, err = Built(); err != nil {
		return nil, fmt.Errorf("load the Terraform kit: %w", err)
	}

	if err = t.kit.Check(t.project); err != nil {
		return nil, err
	}

	root, err := os.OpenRoot(r.Module)
	if err != nil {
		return nil, fmt.Errorf("open the project folder: %w", err)
	}

	t.scan, err = t.kit.Inspect(root.FS(), t.files, t.project)

	return t, errors.Join(err, root.Close())
}

// roots returns the directories with a backend: root modules.
func (t *tfProject) roots() []string {
	var roots []string

	for _, d := range t.scan.Dirs {
		if d.Backend != "" {
			roots = append(roots, d.Path)
		}
	}

	return roots
}

// binary is the engine's command.
func (t *tfProject) binary() string { return t.kit.Engines[t.project.Engine].Binary }

// offline is the environment of the engine and TFLint in kit check: no
// configuration of the user's, and a proxy that refuses every connection, so
// that nothing reaches the network. overrides drops the variables of their
// prefixes.
func (t *tfProject) offline() []string {
	return []string{
		"PLUGIN_UNIX_SOCKET_DIR=" + t.sockets, "TMPDIR=" + t.sockets,
		"TF_CLI_CONFIG_FILE=" + os.DevNull, "CHECKPOINT_DISABLE=1", "TF_IN_AUTOMATION=1",
		"TFLINT_DISABLE_VERSION_CHECK=1",
		"HTTPS_PROXY=http://127.0.0.1:9", "HTTP_PROXY=http://127.0.0.1:9", "https_proxy=", "http_proxy=", "NO_PROXY=", "no_proxy=",
	}
}

// checks runs the kit's own checks.
func checks(_ context.Context, _ *step.Repo, t *tfProject) error {
	return t.kit.Lift(t.project, t.scan.Findings, t.roots(), t.kit.CheckIDs())
}

// format runs the engine's fmt over the tracked files it formats.
func format(ctx context.Context, r *step.Repo, t *tfProject) error {
	args := []string{"fmt", "-check", "-list=true", "-no-color"}

	for _, file := range t.files {
		if Formatted(file) && !Skipped(file) {
			args = append(args, "./"+file)
		}
	}

	if len(args) == 4 {
		return step.Inapplicable("the project has no file fmt formats")
	}

	listed, said, err := step.Execute(ctx, r.Module, "", t.offline(), t.binary(), args...)
	if err != nil {
		return fmt.Errorf("these files are not formatted: run %s fmt on them\n%s", t.binary(), strings.TrimSpace(listed+"\n"+said))
	}

	return nil
}

// tflint runs TFLint with the rendered configuration in each directory of
// configuration, after checking the releases of TFLint and its rulesets.
func tflint(ctx context.Context, r *step.Repo, t *tfProject) (err error) {
	if len(t.scan.Dirs) == 0 {
		return step.Inapplicable("the project has no configuration file")
	}

	config := filepath.Join(r.Module, ConfigFile)
	if _, err = os.Stat(config); err != nil {
		return fmt.Errorf("%s is missing: run `kit sync`", ConfigFile)
	}

	plugins, err := linkPlugins(t)
	defer func() { err = errors.Join(err, os.RemoveAll(plugins)) }()

	if err != nil {
		return err
	}

	env := append(t.offline(), "TFLINT_PLUGIN_DIR="+plugins, "TFLINT_LOG=error")

	if err = tflintVersions(ctx, r.Module, env, config, t); err != nil {
		return err
	}

	var findings []Finding

	for _, d := range t.scan.Dirs {
		out, warned, runErr := step.Execute(ctx, r.Module, "", env, "tflint", "--chdir", d.Path, "--config", config, "--format", "json", "--no-color")

		var exit *exec.ExitError
		// TFLint exits with 2 when it finds issues, and with 1 when it fails.
		if runErr != nil && (!errors.As(runErr, &exit) || exit.ExitCode() != 2) {
			return step.Failure(out, warned, runErr)
		}

		found, parseErr := ParseTFLint([]byte(out), d.Path)
		if parseErr != nil {
			return parseErr
		}

		findings = append(findings, found...)
	}

	return t.kit.Lift(t.project, findings, t.roots(), onRules(t))
}

// linkPlugins makes a plugin folder of the kit's own, with links to the
// ruleset binaries on PATH where TFLint looks for the pinned releases. No
// plugin is downloaded or read from another place.
func linkPlugins(t *tfProject) (string, error) {
	plugins, err := os.MkdirTemp("", "kit-tflint-")
	if err != nil {
		return "", fmt.Errorf("make a plugin folder: %w", err)
	}

	for binary, at := range t.kit.Plugins(t.project) {
		found, lookErr := exec.LookPath(binary)
		if lookErr != nil {
			return plugins, fmt.Errorf("%s is not installed: tools/README.md in the kit's repository lists the tools and how to install them", binary)
		}

		target := filepath.Join(plugins, filepath.FromSlash(at))
		if err = os.MkdirAll(filepath.Dir(target), 0o750); err == nil {
			err = os.Symlink(found, target)
		}

		if err != nil {
			return plugins, fmt.Errorf("link %s into the plugin folder: %w", binary, err)
		}
	}

	return plugins, nil
}

// tflintVersions checks that TFLint and each ruleset are the releases the
// kit pins: another release has other rules.
func tflintVersions(ctx context.Context, dir string, env []string, config string, t *tfProject) error {
	version, said, err := step.Execute(ctx, dir, "", env, "tflint", "--version", "--config", config)
	if err != nil {
		return step.Failure(version, said, err)
	}

	for _, want := range t.kit.Versions(t.project) {
		if !slices.Contains(strings.Split(strings.TrimSpace(version), "\n"), want) {
			return fmt.Errorf("tflint --version does not print %q, the release the kit pins:\n%s%s", want, version, said)
		}
	}

	return nil
}

func onRules(t *tfProject) []string {
	var names []string
	for _, r := range t.kit.Rulesets {
		names = append(names, r.On()...)
	}

	return names
}

// cacheDirs are the folders kit audit fills and kit check reads: the
// engine's working data of each root module, and the providers they share.
type cacheDirs struct {
	base, plugins string
}

func tfCache(t *tfProject) (cacheDirs, error) {
	user, err := os.UserCacheDir()
	if err != nil {
		return cacheDirs{}, fmt.Errorf("find the cache folder: %w", err)
	}

	e := t.kit.Engines[t.project.Engine]
	base := filepath.Join(user, "agentic-kit", "terraform", t.project.Engine+"-"+e.Version)

	return cacheDirs{base: base, plugins: filepath.Join(base, "plugins")}, nil
}

// data is the engine's working folder for a root module, outside the project.
func (d cacheDirs) data(r *step.Repo, dir string) string {
	sum := sha256.Sum256([]byte(filepath.Join(r.Module, dir)))

	return filepath.Join(d.base, "data", hex.EncodeToString(sum[:8]))
}

// locked returns the directories with a tracked lock file, which validate
// and init read.
func (t *tfProject) locked() []*Dir {
	return slices.DeleteFunc(slices.Clone(t.scan.Dirs), func(d *Dir) bool { return !d.Lock })
}

// validate runs the engine's validate in each directory with a lock
// file, with the providers and modules kit audit installed in the cache. A
// lock file or module call that changed since shows as an error.
func validate(ctx context.Context, r *step.Repo, t *tfProject) error {
	dirs := t.locked()
	if len(dirs) == 0 {
		return step.Inapplicable("the project has no directory with a lock file")
	}

	cache, err := tfCache(t)
	if err != nil {
		return err
	}

	var findings []Finding

	for _, d := range dirs {
		// A data folder kit audit has not filled shows as validate's errors:
		// a provider or a module that is not installed.
		data := cache.data(r, d.Path)

		env := append(t.offline(), "TF_DATA_DIR="+data)

		out, said, runErr := step.Execute(ctx, filepath.Join(r.Module, d.Path), "", env, t.binary(), "validate", "-json", "-no-color")
		// validate exits with 1 when the configuration is invalid, and prints why.
		if runErr != nil && !strings.Contains(out, `"diagnostics"`) {
			return step.Failure(out, said, runErr)
		}

		found, parseErr := ParseValidate([]byte(out), d.Path)
		if parseErr != nil {
			return parseErr
		}

		findings = append(findings, found...)
	}

	if err = t.kit.Lift(t.project, findings, t.roots(), []string{"validate"}); err != nil {
		return fmt.Errorf("%w\nWhen a lock file or a module call changed, run kit audit to install what it names", err)
	}

	return nil
}

// install installs, for each directory with a lock file, the providers
// the lock file pins and the modules the configuration calls into the cache
// that kit check's validate reads. The lock file is read, never written: a
// provider it does not pin fails.
func install(ctx context.Context, r *step.Repo, t *tfProject) error {
	dirs := t.locked()
	if len(dirs) == 0 {
		return step.Inapplicable("the project has no directory with a lock file")
	}

	cache, err := tfCache(t)
	if err != nil {
		return err
	}

	var failed []error

	for _, d := range dirs {
		env := []string{
			"PLUGIN_UNIX_SOCKET_DIR=" + t.sockets, "TMPDIR=" + t.sockets, "TF_CLI_CONFIG_FILE=" + os.DevNull, "CHECKPOINT_DISABLE=1", "TF_IN_AUTOMATION=1",
			"TF_DATA_DIR=" + cache.data(r, d.Path), "TF_PLUGIN_CACHE_DIR=" + cache.plugins,
		}

		out, said, runErr := step.Execute(ctx, filepath.Join(r.Module, d.Path), "", env, t.binary(),
			"init", "-backend=false", "-input=false", "-lockfile=readonly", "-no-color")
		if runErr != nil {
			failed = append(failed, fmt.Errorf("%s:\n%w", d.Path, step.Failure(out, said, runErr)))
		}
	}

	return errors.Join(failed...)
}

// Sync renders .tflint.hcl from the terraform section of the project file,
// or with check compares the two.
func Sync(root *os.Root, check bool, out io.Writer) error {
	data, err := root.ReadFile(step.ProjectFile)
	if err != nil {
		return fmt.Errorf("read %s: %w", step.ProjectFile, err)
	}

	project, err := ParseProject(data)
	if err != nil || project == nil {
		return err
	}

	k, err := Built()
	if err != nil {
		return fmt.Errorf("load the Terraform kit: %w", err)
	}

	if err = k.Check(project); err != nil {
		return err
	}

	want := k.Config(project)
	have, err := root.ReadFile(ConfigFile)

	switch {
	case errors.Is(err, fs.ErrNotExist) && check:
		return fmt.Errorf("%s is missing: run `kit sync`", ConfigFile)
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("read %s: %w", ConfigFile, err)
	case !bytes.HasPrefix(have, []byte(ConfigMarker)):
		return fmt.Errorf("%s was not written by kit sync: move what the project still needs into the terraform section of %s, then remove it",
			ConfigFile, step.ProjectFile)
	case check && !bytes.Equal(have, want):
		return fmt.Errorf("%s is not what the kit renders from %s: run `kit sync` and review the change.\n%s",
			ConfigFile, step.ProjectFile, step.Difference(have, want))
	case bytes.Equal(have, want):
		return step.Say(out, "%s is up to date\n", ConfigFile)
	}

	if err = root.WriteFile(ConfigFile, want, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", ConfigFile, err)
	}

	return step.Say(out, "wrote %s\n", ConfigFile)
}
