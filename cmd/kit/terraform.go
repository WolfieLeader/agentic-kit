package main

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

	"github.com/WolfieLeader/agentic-kit/harness"
	kit "github.com/WolfieLeader/agentic-kit/kits/go"
	terraform "github.com/WolfieLeader/agentic-kit/kits/terraform"
)

// The Terraform kit's steps read the terraform section of agentic-kit.yaml
// and the configuration files under the project folder that git tracks,
// leaving out testdata folders.

// tfProject is what the Terraform steps read once: the kit, the project's
// section, its files relative to the project folder, and the checks' scan.
type tfProject struct {
	kit     *terraform.Kit
	project *terraform.Project
	files   []string
	scan    *terraform.Scan
	sockets string
}

// terraformOnly runs a step of the Terraform kit when the project has a
// terraform section, skips it when there is neither a section nor a
// configuration file, and fails when there are files and no section: they
// would go unchecked.
func terraformOnly(run func(*checker, context.Context, *tfProject) error) func(*checker, context.Context) error {
	return func(c *checker, ctx context.Context) (err error) {
		t, err := c.terraform()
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

		return run(c, ctx, t)
	}
}

func (c *checker) terraform() (*tfProject, error) {
	within, err := filepath.Rel(c.repo, c.module)
	if err != nil {
		return nil, fmt.Errorf("find the project in the repository: %w", err)
	}

	prefix := filepath.ToSlash(within) + "/"
	if within == "." {
		prefix = ""
	}

	t := &tfProject{}
	for _, file := range c.files {
		if rest, ok := strings.CutPrefix(file, prefix); ok {
			t.files = append(t.files, rest)
		}
	}

	config := slices.ContainsFunc(t.files, func(file string) bool {
		return !terraform.Skipped(file) && (terraform.Configuration(file) || strings.Contains(path.Base(file), ".tofu"))
	})

	data, err := c.read(path.Join(prefix, kit.ProjectFile))
	if err != nil {
		return nil, err
	}

	if t.project, err = terraform.ParseProject(data); err != nil {
		return nil, err
	}

	switch {
	case t.project == nil && !config:
		return nil, inapplicable("no terraform section in " + kit.ProjectFile)
	case t.project == nil:
		return nil, fmt.Errorf("the project has Terraform files and %s has no terraform section to check them with. Write one, for example:\n\nterraform:\n  engine: opentofu", kit.ProjectFile)
	}

	if t.kit, err = terraform.Built(); err != nil {
		return nil, fmt.Errorf("load the Terraform kit: %w", err)
	}

	if err = t.kit.Check(t.project); err != nil {
		return nil, err
	}

	root, err := os.OpenRoot(c.module)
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

// terraformChecks runs the kit's own checks.
func (c *checker) terraformChecks(_ context.Context, t *tfProject) error {
	return t.kit.Lift(t.project, t.scan.Findings, t.roots(), t.kit.CheckIDs())
}

// terraformFormat runs the engine's fmt over the tracked files it formats.
func (c *checker) terraformFormat(ctx context.Context, t *tfProject) error {
	args := []string{"fmt", "-check", "-list=true", "-no-color"}

	for _, file := range t.files {
		if terraform.Formatted(file) && !terraform.Skipped(file) {
			args = append(args, "./"+file)
		}
	}

	if len(args) == 4 {
		return inapplicable("the project has no file fmt formats")
	}

	listed, said, err := execute(ctx, c.module, "", t.offline(), t.binary(), args...)
	if err != nil {
		return fmt.Errorf("these files are not formatted: run %s fmt on them\n%s", t.binary(), strings.TrimSpace(listed+"\n"+said))
	}

	return nil
}

// tflint runs TFLint with the rendered configuration in each directory of
// configuration, after checking the releases of TFLint and its rulesets.
func (c *checker) tflint(ctx context.Context, t *tfProject) (err error) {
	if len(t.scan.Dirs) == 0 {
		return inapplicable("the project has no configuration file")
	}

	config := filepath.Join(c.module, terraform.ConfigFile)
	if _, err = os.Stat(config); err != nil {
		return fmt.Errorf("%s is missing: run `kit sync`", terraform.ConfigFile)
	}

	plugins, err := linkPlugins(t)
	defer func() { err = errors.Join(err, os.RemoveAll(plugins)) }()

	if err != nil {
		return err
	}

	env := append(t.offline(), "TFLINT_PLUGIN_DIR="+plugins, "TFLINT_LOG=error")

	if err = tflintVersions(ctx, c.module, env, config, t); err != nil {
		return err
	}

	var findings []terraform.Finding

	for _, d := range t.scan.Dirs {
		out, warned, runErr := execute(ctx, c.module, "", env, "tflint", "--chdir", d.Path, "--config", config, "--format", "json", "--no-color")

		var exit *exec.ExitError
		// TFLint exits with 2 when it finds issues, and with 1 when it fails.
		if runErr != nil && (!errors.As(runErr, &exit) || exit.ExitCode() != 2) {
			return failure(out, warned, runErr)
		}

		found, parseErr := terraform.ParseTFLint([]byte(out), d.Path)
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
	version, said, err := execute(ctx, dir, "", env, "tflint", "--version", "--config", config)
	if err != nil {
		return failure(version, said, err)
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

// userCacheDir is the folder of the cache; tests move it.
var userCacheDir = os.UserCacheDir

func tfCache(t *tfProject) (cacheDirs, error) {
	user, err := userCacheDir()
	if err != nil {
		return cacheDirs{}, fmt.Errorf("find the cache folder: %w", err)
	}

	e := t.kit.Engines[t.project.Engine]
	base := filepath.Join(user, "agentic-kit", "terraform", t.project.Engine+"-"+e.Version)

	return cacheDirs{base: base, plugins: filepath.Join(base, "plugins")}, nil
}

// data is the engine's working folder for a root module, outside the project.
func (d cacheDirs) data(c *checker, dir string) string {
	sum := sha256.Sum256([]byte(filepath.Join(c.module, dir)))

	return filepath.Join(d.base, "data", hex.EncodeToString(sum[:8]))
}

// locked returns the directories with a tracked lock file, which validate
// and init read.
func (t *tfProject) locked() []*terraform.Dir {
	return slices.DeleteFunc(slices.Clone(t.scan.Dirs), func(d *terraform.Dir) bool { return !d.Lock })
}

// terraformValidate runs the engine's validate in each directory with a lock
// file, with the providers and modules kit audit installed in the cache. A
// lock file or module call that changed since shows as an error.
func (c *checker) terraformValidate(ctx context.Context, t *tfProject) error {
	dirs := t.locked()
	if len(dirs) == 0 {
		return inapplicable("the project has no directory with a lock file")
	}

	cache, err := tfCache(t)
	if err != nil {
		return err
	}

	var findings []terraform.Finding

	for _, d := range dirs {
		// A data folder kit audit has not filled shows as validate's errors:
		// a provider or a module that is not installed.
		data := cache.data(c, d.Path)

		env := append(t.offline(), "TF_DATA_DIR="+data)

		out, said, runErr := execute(ctx, filepath.Join(c.module, d.Path), "", env, t.binary(), "validate", "-json", "-no-color")
		// validate exits with 1 when the configuration is invalid, and prints why.
		if runErr != nil && !strings.Contains(out, `"diagnostics"`) {
			return failure(out, said, runErr)
		}

		found, parseErr := terraform.ParseValidate([]byte(out), d.Path)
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

// terraformInit installs, for each directory with a lock file, the providers
// the lock file pins and the modules the configuration calls into the cache
// that kit check's validate reads. The lock file is read, never written: a
// provider it does not pin fails.
func (c *checker) terraformInit(ctx context.Context, t *tfProject) error {
	dirs := t.locked()
	if len(dirs) == 0 {
		return inapplicable("the project has no directory with a lock file")
	}

	cache, err := tfCache(t)
	if err != nil {
		return err
	}

	var failed []error

	for _, d := range dirs {
		env := []string{
			"PLUGIN_UNIX_SOCKET_DIR=" + t.sockets, "TMPDIR=" + t.sockets, "TF_CLI_CONFIG_FILE=" + os.DevNull, "CHECKPOINT_DISABLE=1", "TF_IN_AUTOMATION=1",
			"TF_DATA_DIR=" + cache.data(c, d.Path), "TF_PLUGIN_CACHE_DIR=" + cache.plugins,
		}

		out, said, runErr := execute(ctx, filepath.Join(c.module, d.Path), "", env, t.binary(),
			"init", "-backend=false", "-input=false", "-lockfile=readonly", "-no-color")
		if runErr != nil {
			failed = append(failed, fmt.Errorf("%s:\n%w", d.Path, failure(out, said, runErr)))
		}
	}

	return errors.Join(failed...)
}

// syncTerraform renders .tflint.hcl from the terraform section of the
// project file, or with check compares the two.
func syncTerraform(root *os.Root, check bool, out io.Writer) error {
	data, _, err := projectFile(root)
	if err != nil {
		return err
	}

	project, err := terraform.ParseProject(data)
	if err != nil || project == nil {
		return err
	}

	k, err := terraform.Built()
	if err != nil {
		return fmt.Errorf("load the Terraform kit: %w", err)
	}

	if err = k.Check(project); err != nil {
		return err
	}

	want := k.Config(project)
	have, err := root.ReadFile(terraform.ConfigFile)

	switch {
	case errors.Is(err, fs.ErrNotExist) && check:
		return fmt.Errorf("%s is missing: run `kit sync`", terraform.ConfigFile)
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("read %s: %w", terraform.ConfigFile, err)
	case !bytes.HasPrefix(have, []byte(terraform.ConfigMarker)):
		return fmt.Errorf("%s was not written by kit sync: move what the project still needs into the terraform section of %s, then remove it",
			terraform.ConfigFile, kit.ProjectFile)
	case check && !bytes.Equal(have, want):
		return fmt.Errorf("%s is not what the kit renders from %s: run `kit sync` and review the change.\n%s",
			terraform.ConfigFile, kit.ProjectFile, harness.Difference(have, want))
	case bytes.Equal(have, want):
		return say(out, "%s is up to date\n", terraform.ConfigFile)
	}

	if err = root.WriteFile(terraform.ConfigFile, want, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", terraform.ConfigFile, err)
	}

	return say(out, "wrote %s\n", terraform.ConfigFile)
}
