// Command kit runs the agentic-kit kits over a project.
//
// A project describes its use of the kits in agentic-kit.yaml, one section per
// kit: for the Go kit, next to its go.mod, its role, the choices it takes, and
// its exceptions; for the TypeScript kit, next to the root package.json, its
// layers and exceptions. The checks that are not about one language (secrets,
// spelling, links, Markdown, skills, workflows, shell, Dockerfiles, Makefiles,
// migrations, Protocol Buffers) read the whole repository, with or without a
// go.mod. Run from the project's folder:
//
//	kit sync           writes .golangci.yml, for TypeScript .oxlintrc.json,
//	                   .oxfmtrc.json and tsconfig.kit.json, and when
//	                   agentic-kit.yaml at the top of the repository has a
//	                   harness section, the agent harness there: Claude
//	                   Code's and Codex's settings and hooks, .mcp.json, the
//	                   kit's section of AGENTS.md, the CI workflows, and the
//	                   branch rules; and it installs the kit the agent hooks
//	                   run in git's common folder
//	kit sync -check    fails when a file is not what sync would write,
//	                   when a directive goes around agentic-kit.yaml,
//	                   or when golangci-lint skips code that agentic-kit.yaml
//	                   does not account for
//	kit check          runs every offline check of the project: sync -check,
//	                   the linters, the tests, and the secret scan. It gives
//	                   the same answer on every run
//	kit check -fast    runs the checks that only read files
//	kit check -quiet   prints only the steps that fail
//	kit audit          runs the checks that ask the network: known
//	                   vulnerabilities in the dependencies
//	kit fix            syncs .golangci.yml and applies safe mechanical fixes
//	kit hooks          writes git hooks: check -fast before a commit,
//	                   commit-msg hygiene, protected-branch, private-name
//	                   and full checks before a push, and a fresh install of the kit the
//	                   agent hooks run after a checkout, merge or rebase;
//	                   it installs that kit too
//	kit guard          the agent guard, as the agent hooks run it
//	kit findings       counts the Finding: trailers in the history, most
//	                   repeated first; -classes lists the classes
//	kit ci <step>      runs a step of the CI workflow kit sync writes:
//	                   contract (the critical label), base (a stacked pull
//	                   request's base passed), tree (a passing run already
//	                   checked this tree)
//	kit eval run       runs the two-arm evals of instruction lines and
//	                   skills: it calls the model, so it is a manual lane
//	kit eval verify    refuses an eval result that is malformed, expired,
//	                   stale, or missing an arm
//	kit verify-binary  verifies a built Go binary's Go version, CGO, trimpath,
//	                   race flag, and VCS cleanliness
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	guardhook "github.com/WolfieLeader/agentic-kit/guard/hook"
	"github.com/WolfieLeader/agentic-kit/harness"
	kit "github.com/WolfieLeader/agentic-kit/kits/go"
	hc "github.com/WolfieLeader/agentic-kit/kits/html-css"
)

const usage = "usage: kit sync [-check] | kit check [-fast] [-quiet] | kit audit [-quiet] | kit fix | kit hooks | kit findings [-classes] | kit ci contract|base|tree | kit eval run|verify | kit verify-binary [-allow-cgo] [-allow-dirty] <binary>"

func main() {
	// The guard answers with its exit code: 2 blocks the agent's call.
	if len(os.Args) > 1 && os.Args[1] == "guard" {
		os.Exit(guardhook.Run(context.Background(), os.Args[2:], os.Stdin, os.Stderr))
	}

	if err := run(context.Background(), os.Args[1:], ".", os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "kit:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, dir string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}

	flags := flag.NewFlagSet("kit", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var (
		checkFlag   *bool
		fastFlag    *bool
		quietFlag   *bool
		classesFlag *bool
	)

	switch args[0] {
	case "sync":
		checkFlag = flags.Bool("check", false, "fail when "+kit.ConfigFile+" is not what sync would write")
	case "check":
		fastFlag = flags.Bool("fast", false, "run the checks that only read files")
		quietFlag = flags.Bool("quiet", false, "print only the steps that fail")
	case "audit":
		quietFlag = flags.Bool("quiet", false, "print only the steps that fail")
	case "findings":
		classesFlag = flags.Bool("classes", false, "list the finding classes")
	case "fix", "hooks":
	case "verify-binary":
		binPath, opts, err := parseVerifyBinaryArgs(args[1:])
		if err != nil {
			return err
		}

		return verifyBinary(binPath, opts, out)
	case "hook-commit-msg":
		if len(args) != 2 {
			return errors.New("usage: kit hook-commit-msg <commit-msg-file>")
		}

		return hookCommitMsg(ctx, dir, args[1])
	case "hook-pre-push":
		// git passes the remote's name and URL (githooks(5), pre-push).
		remote := ""
		if len(args) > 1 {
			remote = args[1]
		}

		return hookPrePush(ctx, dir, remote, githubAPI{&http.Client{Timeout: 10 * time.Second}, githubAPIURL}, os.Stdin, out)
	case "hook-stop":
		return hookStop(ctx, dir, os.Stdin, out)
	case "hook-install":
		return hookInstall(ctx, dir, out)
	case "ci":
		return ci(ctx, dir, args[1:], out)
	case "eval":
		return evalCommand(ctx, args[1:], dir, out)
	default:
		return errors.New(usage)
	}

	if err := flags.Parse(args[1:]); err != nil || flags.NArg() > 0 {
		return errors.New(usage)
	}

	switch args[0] {
	case "check":
		return check(ctx, dir, *fastFlag, *quietFlag, out)
	case "audit":
		return audit(ctx, dir, *quietFlag, out)
	case "fix":
		return fix(ctx, dir, out)
	case "hooks":
		return hooks(ctx, dir, out)
	case "findings":
		return findingCounts(ctx, dir, *classesFlag, out)
	}

	return sync(ctx, dir, *checkFlag, out)
}

// sync writes what every kit in use renders, and the agent harness at the
// top of the repository, or with check compares them with the files.
func sync(ctx context.Context, dir string, check bool, out io.Writer) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("open the project folder: %w", err)
	}

	// Every kit reads the file; one error says it is missing.
	if _, _, err = projectFile(root); err != nil {
		return errors.Join(err, root.Close())
	}

	return errors.Join(syncKits(root, check, out), syncTerraform(root, check, out), syncHarness(ctx, dir, check, out), root.Close())
}

// syncKits renders the configuration of each kit the project uses and
// writes it, or with check compares it with the one in the folder.
func syncKits(root *os.Root, check bool, out io.Writer) error {
	_, keys, err := projectFile(root)
	if err != nil {
		return err
	}

	typescript, htmlCSS := slices.Contains(keys, "typescript"), slices.Contains(keys, hc.Section)

	err = syncGo(root, check, out)
	if errors.Is(err, errNoGoModule) {
		err = nil
		if !typescript && !htmlCSS {
			err = say(out, "no go.mod here: the Go kit has nothing to write\n")
		}
	}

	if typescript {
		err = errors.Join(err, syncTypeScript(root, check, out))
	}

	if htmlCSS {
		err = errors.Join(err, syncHTMLCSS(root, typescript, check, out))
	}

	return err
}

// syncGo renders the Go kit's configuration and writes it, or with check
// compares it with the one in the folder and reads the code for directives
// that go around the project file. Without a go.mod it returns errNoGoModule.
func syncGo(root *os.Root, check bool, out io.Writer) error {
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
		return fmt.Errorf("golangci-lint would read %s instead of %s: remove it", strings.Join(found.configs, ", "), kit.ConfigFile)
	}

	if len(found.godoclint) > 0 {
		return fmt.Errorf("godoclint would read %s instead of %s: remove it", strings.Join(found.godoclint, ", "), kit.ConfigFile)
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
	case check:
		return checked(have, want, found, out)
	case bytes.Equal(have, want):
		return say(out, "%s is up to date\n", kit.ConfigFile)
	}

	if err = root.WriteFile(kit.ConfigFile, want, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", kit.ConfigFile, err)
	}

	return say(out, "wrote %s\n", kit.ConfigFile)
}

// checked reports everything the check found, in one run: whoever fixes one
// kind of problem sees the others too.
func checked(have, want []byte, found findings, out io.Writer) error {
	var problems []error

	if !bytes.Equal(have, want) {
		problems = append(problems, fmt.Errorf("%s is not what the kit renders from %s: run `kit sync` and review the change.\n%s",
			kit.ConfigFile, kit.ProjectFile, harness.Difference(have, want)))
	}

	if len(found.comments) > 0 {
		problems = append(problems, fmt.Errorf("the check refuses these comments:\n%s", strings.Join(found.comments, "\n")))
	}

	if len(found.unlinted) > 0 {
		problems = append(problems, fmt.Errorf("%s does not say what golangci-lint leaves out:\n%s", kit.ProjectFile, strings.Join(found.unlinted, "\n")))
	}

	if err := errors.Join(problems...); err != nil {
		return err
	}

	return say(out, "%s is up to date\n", kit.ConfigFile)
}

func say(out io.Writer, format string, args ...any) error {
	if _, err := fmt.Fprintf(out, format, args...); err != nil {
		return fmt.Errorf("write the result: %w", err)
	}

	return nil
}

// render reads the project file and returns it with the configuration the
// kit renders from it and the module path declared in go.mod. Without a
// go.mod it returns errNoGoModule.
func render(root *os.Root) (*kit.Project, []byte, string, error) {
	// Paths in the configuration are relative to go.mod, so both files live next to it.
	project, modData, err := goModule(root)
	if err != nil {
		return nil, nil, "", err
	}

	k, err := kit.Built()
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

// search walks the module for golangci-lint configuration files other than
// the kit's: one next to it, or one in a folder below, which golangci-lint
// reads first when it runs there. It also finds the files godoclint reads
// for itself. With a project it also reads the Go files: for suppressions
// that go around the project file, and for files that golangci-lint does not
// lint. A folder with its own go.mod is another project.
func search(module fs.FS, project *kit.Project, modulePath string) (findings, error) {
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
		if isConfig && slices.Contains(configExtensions(), ext) && name != kit.ConfigFile {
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
func unlisted(project *kit.Project, generated, plain []string) []string {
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
