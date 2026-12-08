// Command kit keeps a project's golangci-lint configuration in step with the
// Go kit.
//
// A project describes its use of the kit in agentic-kit.yaml, next to its
// go.mod: its role, the choices it takes, and its exceptions. Run from that
// folder:
//
//	kit sync          writes .golangci.yml
//	kit sync -check   fails when .golangci.yml is not what sync would write
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

const usage = "usage: kit sync [-check]"

func main() {
	if err := run(os.Args[1:], ".", os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "kit:", err)
		os.Exit(1)
	}
}

func run(args []string, dir string, out io.Writer) error {
	if len(args) == 0 || args[0] != "sync" {
		return errors.New(usage)
	}

	flags := flag.NewFlagSet("kit sync", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	check := flags.Bool("check", false, "fail when "+kit.ConfigFile+" is not what sync would write")

	if err := flags.Parse(args[1:]); err != nil || flags.NArg() > 0 {
		return errors.New(usage)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("open the project folder: %w", err)
	}

	return errors.Join(sync(root, *check, out), root.Close())
}

// sync renders the project's configuration and writes it, or with check
// compares it with the one in the folder.
func sync(root *os.Root, check bool, out io.Writer) error {
	want, err := render(root)
	if err != nil {
		return err
	}

	found, err := shadows(root.FS())
	if err != nil {
		return err
	}

	if len(found) > 0 {
		return fmt.Errorf("golangci-lint would read %s instead of %s: remove it", strings.Join(found, ", "), kit.ConfigFile)
	}

	have, err := root.ReadFile(kit.ConfigFile)

	switch {
	case errors.Is(err, fs.ErrNotExist) && check:
		return fmt.Errorf("%s is missing: run `kit sync`", kit.ConfigFile)
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("read %s: %w", kit.ConfigFile, err)
	case !bytes.HasPrefix(have, []byte(kit.ConfigMarker)):
		return fmt.Errorf("%s was not written by kit sync: move what the project still needs into %s as exceptions, then remove it",
			kit.ConfigFile, kit.ProjectFile)
	case bytes.Equal(have, want):
		return say(out, "%s is up to date\n", kit.ConfigFile)
	case check:
		return fmt.Errorf("%s is not what the kit renders from %s: run `kit sync` and review the change.\n%s",
			kit.ConfigFile, kit.ProjectFile, difference(have, want))
	}

	if err = root.WriteFile(kit.ConfigFile, want, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", kit.ConfigFile, err)
	}

	return say(out, "wrote %s\n", kit.ConfigFile)
}

func say(out io.Writer, format string, args ...any) error {
	if _, err := fmt.Fprintf(out, format, args...); err != nil {
		return fmt.Errorf("write the result: %w", err)
	}

	return nil
}

func render(root *os.Root) ([]byte, error) {
	// Paths in the configuration are relative to go.mod, so both files live next to it.
	if _, err := root.Stat("go.mod"); err != nil {
		return nil, fmt.Errorf("no go.mod here: run kit in the folder of the project's go.mod (%w)", err)
	}

	source, err := root.ReadFile(kit.ProjectFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("no %s here. Write one next to go.mod, for example:\n\ngo:\n  role: service\n\nThe roles are %s",
			kit.ProjectFile, strings.Join(kit.Roles(), ", "))
	}

	if err != nil {
		return nil, fmt.Errorf("read %s: %w", kit.ProjectFile, err)
	}

	project, err := kit.ParseProject(source)
	if err != nil {
		return nil, err
	}

	k, err := kit.Built()
	if err != nil {
		return nil, fmt.Errorf("load the kit: %w", err)
	}

	return k.Config(project)
}

// configExtensions are the file types golangci-lint v2.15.0 looks for, in the
// order it tries them in a folder (viper v1.21.0, SupportedExts). The kit's
// .golangci.yml comes after json, toml and yaml, so each of those would be
// read instead of it.
func configExtensions() []string {
	return []string{"json", "toml", "yaml", "yml", "properties", "props", "prop", "hcl", "tfvars", "dotenv", "env", "ini"}
}

// shadows returns the golangci-lint configuration files of the module other
// than the kit's: one next to it, or one in a folder below, which
// golangci-lint reads first when it runs there. A folder with its own go.mod
// is another project.
func shadows(module fs.FS) ([]string, error) {
	var found []string

	err := fs.WalkDir(module, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			return skipped(module, name)
		}

		ext, isConfig := strings.CutPrefix(entry.Name(), ".golangci.")
		if isConfig && slices.Contains(configExtensions(), ext) && name != kit.ConfigFile {
			found = append(found, name)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("search for other golangci-lint configurations: %w", err)
	}

	return found, nil
}

// skipped returns fs.SkipDir for a folder that holds no code of this module:
// version control, dependencies, and other modules.
func skipped(module fs.FS, name string) error {
	if name == "." {
		return nil
	}

	if slices.Contains([]string{".git", "vendor", "node_modules"}, path.Base(name)) {
		return fs.SkipDir
	}

	if _, err := fs.Stat(module, path.Join(name, "go.mod")); err == nil {
		return fs.SkipDir
	}

	return nil
}

// difference shows the first line where two configurations differ.
func difference(have, want []byte) string {
	haveLines, wantLines := strings.Split(string(have), "\n"), strings.Split(string(want), "\n")

	for i := range max(len(haveLines), len(wantLines)) {
		var a, b string

		if i < len(haveLines) {
			a = haveLines[i]
		}

		if i < len(wantLines) {
			b = wantLines[i]
		}

		if a != b {
			return fmt.Sprintf("line %d\n  in the file: %s\n  rendered:    %s", i+1, a, b)
		}
	}

	return ""
}
