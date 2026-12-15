package kit

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// Sync renders the Go kit's configuration and writes it, or with check
// compares it with the one in the folder and reads the code for directives
// that go around the project file. Without a go.mod it returns ErrNoGoModule.
func Sync(root *os.Root, check bool, out io.Writer) error {
	// An exception for a new release ends when the release is old enough.
	// Only a plain sync removes it, so the check gives the same answer
	// every day.
	if !check {
		if err := removeEnded(root, time.Now(), out); err != nil {
			return err
		}
	}

	project, want, modulePath, err := render(root)
	if err != nil {
		return err
	}

	// A plain sync writes the configuration; only the check reads the code.
	if !check {
		project = nil
	}

	found, err := search(root.FS(), project, modulePath)
	if err != nil {
		return err
	}

	if len(found.configs) > 0 {
		return fmt.Errorf("golangci-lint would read %s instead of %s: remove it", strings.Join(found.configs, ", "), ConfigFile)
	}

	if len(found.godoclint) > 0 {
		return fmt.Errorf("godoclint would read %s instead of %s: remove it", strings.Join(found.godoclint, ", "), ConfigFile)
	}

	have, err := root.ReadFile(ConfigFile)

	switch {
	case errors.Is(err, fs.ErrNotExist) && check:
		return fmt.Errorf("%s is missing: run `kit sync`", ConfigFile)
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("read %s: %w", ConfigFile, err)
	case !bytes.HasPrefix(have, []byte(ConfigMarker)):
		return fmt.Errorf("%s was not written by kit sync: move what the project still needs into %s as exceptions, then remove it",
			ConfigFile, ProjectFile)
	case check:
		return checked(have, want, found, out)
	case bytes.Equal(have, want):
		return step.Say(out, "%s is up to date\n", ConfigFile)
	}

	if err = root.WriteFile(ConfigFile, want, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", ConfigFile, err)
	}

	return step.Say(out, "wrote %s\n", ConfigFile)
}

// checked reports everything the check found, in one run: whoever fixes one
// kind of problem sees the others too.
func checked(have, want []byte, found findings, out io.Writer) error {
	var problems []error

	if !bytes.Equal(have, want) {
		problems = append(problems, fmt.Errorf("%s is not what the kit renders from %s: run `kit sync` and review the change.\n%s",
			ConfigFile, ProjectFile, step.Difference(have, want)))
	}

	if len(found.comments) > 0 {
		problems = append(problems, fmt.Errorf("the check refuses these comments:\n%s", strings.Join(found.comments, "\n")))
	}

	if len(found.unlinted) > 0 {
		problems = append(problems, fmt.Errorf("%s does not say what golangci-lint leaves out:\n%s", ProjectFile, strings.Join(found.unlinted, "\n")))
	}

	if err := errors.Join(problems...); err != nil {
		return err
	}

	return step.Say(out, "%s is up to date\n", ConfigFile)
}

// render reads the project file and returns it with the configuration the
// kit renders from it and the module path declared in go.mod. Without a
// go.mod it returns ErrNoGoModule.
func render(root *os.Root) (*Project, []byte, string, error) {
	// Paths in the configuration are relative to go.mod, so both files live next to it.
	project, modData, err := goModule(root)
	if err != nil {
		return nil, nil, "", err
	}

	k, err := Built()
	if err != nil {
		return nil, nil, "", fmt.Errorf("load the kit: %w", err)
	}

	module := parseModulePath(modData)
	config, err := k.Config(project, module)

	return project, config, module, err
}

// parseModulePath returns the module path from a go.mod file, or "".
func parseModulePath(data []byte) string {
	for line := range strings.Lines(string(data)) {
		text, _, _ := strings.Cut(line, "//")

		fields := strings.Fields(text)
		if len(fields) >= 2 && fields[0] == "module" {
			if unquoted, err := strconv.Unquote(fields[1]); err == nil {
				return unquoted
			}

			return fields[1]
		}
	}

	return ""
}

// configExtensions are the file types golangci-lint v2.16.0 looks for, in the
// order it tries them in a folder (viper v1.12.0, SupportedExts). The kit's
// .golangci.yml comes after json, toml and yaml, so each of those would be
// read instead of it.
func configExtensions() []string {
	return []string{"json", "toml", "yaml", "yml", "properties", "props", "prop", "hcl", "tfvars", "dotenv", "env", "ini"}
}

// godoclintFiles are the files godoclint v0.11.4 reads its rules from
// (pkg/config/default.go). It looks for one before it takes the settings
// golangci-lint hands it (pkg/config/builder.go): next to go.mod the file
// replaces the kit's settings for the module, and in a folder below, there.
func godoclintFiles() []string {
	return []string{".godoc-lint.yaml", ".godoc-lint.yml", ".godoc-lint.json", ".godoclint.yaml", ".godoclint.yml", ".godoclint.json"}
}

// search walks the module for golangci-lint configuration files other than
// the kit's: one next to it, or one in a folder below, which golangci-lint
// reads first when it runs there. It also finds the files godoclint reads
// for itself. With a project it also reads the Go files: for suppressions
// that go around the project file, and for files that golangci-lint does not
// lint. A folder with its own go.mod is another project.
func search(module fs.FS, project *Project, modulePath string) (findings, error) {
	var (
		found            findings
		generated, plain []string
	)

	err := fs.WalkDir(module, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			return skipped(module, name)
		}

		// A file system that ignores case finds .Golangci.JSON for golangci-lint too.
		ext, isConfig := strings.CutPrefix(strings.ToLower(entry.Name()), ".golangci.")
		if isConfig && slices.Contains(configExtensions(), ext) && name != ConfigFile {
			found.configs = append(found.configs, name)
		}

		if slices.Contains(godoclintFiles(), strings.ToLower(entry.Name())) {
			found.godoclint = append(found.godoclint, name)
		}

		if project == nil || path.Ext(name) != ".go" || unbuilt(name) {
			return nil
		}

		source, err := fs.ReadFile(module, name)
		if err != nil {
			return err
		}

		head := readHeader(name, source)
		if head.generated {
			generated = append(generated, name)

			return nil
		}

		plain = append(plain, name)

		if why := head.unlinted(project.Tags); why != "" {
			found.unlinted = append(found.unlinted, name+": "+why)
		}

		comments, hidden := inspectFile(name, source, modulePath)
		found.comments = append(found.comments, comments...)
		found.unlinted = append(found.unlinted, hidden...)

		return nil
	})
	if err != nil {
		return findings{}, fmt.Errorf("search the module: %w", err)
	}

	if project != nil {
		found.unlinted = append(found.unlinted, unlisted(project, generated, plain)...)
	}

	return found, nil
}

// unbuilt reports whether the go command leaves a file out of ./..., and so
// golangci-lint too: a file or a folder whose name begins with _ or a dot,
// and a testdata folder (`go help packages`).
func unbuilt(name string) bool {
	return slices.ContainsFunc(strings.Split(name, "/"), func(element string) bool {
		return element == "testdata" || strings.HasPrefix(element, "_") || strings.HasPrefix(element, ".")
	})
}

// unlisted compares the files of the module with the ones the project lists
// as generated. golangci-lint lints no file with the "Code generated" line,
// so a file that carries it and is not listed is code nobody checks. A
// pattern covers generated files and nothing else: one that matches a file
// without the line would let that file take the line and go unchecked.
func unlisted(project *Project, generated, plain []string) []string {
	var (
		problems []string
		used     = map[string]bool{}
		wide     = map[string]bool{}
	)

	for _, name := range generated {
		patterns := project.GeneratedBy(name)
		if len(patterns) == 0 {
			problems = append(problems, fmt.Sprintf("%s: carries the \"Code generated\" line, and no pattern under generated names it: "+
				"add one if a generator writes this file, or remove the line", name))
		}

		for _, pattern := range patterns {
			used[pattern] = true
		}
	}

	for _, name := range plain {
		for _, pattern := range project.GeneratedBy(name) {
			if !wide[pattern] {
				problems = append(problems, fmt.Sprintf("generated: %q also matches %s, which does not carry the \"Code generated\" line: "+
					"name the generated files only", pattern, name))
			}

			wide[pattern] = true
		}
	}

	for _, pattern := range project.Generated {
		if !used[pattern] && !wide[pattern] {
			problems = append(problems, fmt.Sprintf("generated: %q matches no generated file: remove it", pattern))
		}
	}

	return problems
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

// ErrNoGoModule says that the project folder has no go.mod: the Go kit has
// nothing to check or write there.
var ErrNoGoModule = errors.New("no go.mod here")

// goModule reads the project's go.mod and the Go section of its project file.
// It returns ErrNoGoModule when the folder has no go.mod and the project file
// has no Go section. A go.mod without a Go section, or the other way round,
// is an error: one of them is a mistake.
func goModule(root *os.Root) (*Project, []byte, error) {
	data, err := root.ReadFile(ProjectFile)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", ProjectFile, err)
	}

	keys, err := step.SectionNames(data)
	if err != nil {
		return nil, nil, err
	}

	hasSection := slices.Contains(keys, "go")

	modData, err := root.ReadFile("go.mod")

	switch {
	case errors.Is(err, fs.ErrNotExist) && hasSection:
		return nil, nil, fmt.Errorf("%s has a go section and there is no go.mod next to it: "+
			"run kit in the folder of the project's go.mod, or remove the section", ProjectFile)
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil, ErrNoGoModule
	case err != nil:
		return nil, nil, fmt.Errorf("read go.mod: %w", err)
	}

	project, err := ParseProject(data)
	if err != nil {
		return nil, nil, err
	}

	return project, modData, nil
}

// findings are what a search of the module turns up.
type findings struct {
	// configs are golangci-lint configuration files other than the kit's.
	configs []string
	// godoclint are godoclint's own configuration files.
	godoclint []string
	// comments are directives that go around the project file or nolintlint.
	comments []string
	// unlinted are files or imported packages golangci-lint does not lint and
	// the project file does not account for, and entries of the project file
	// that account for nothing.
	unlinted []string
}
