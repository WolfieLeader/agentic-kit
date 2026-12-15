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
//	kit sync           writes .golangci.yml, and for TypeScript .oxlintrc.json,
//	                   .oxfmtrc.json and tsconfig.kit.json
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
//	                   commit-msg hygiene, and protected-branch, private-name
//	                   and full checks before a push
//	kit verify-binary  verifies a built Go binary's Go version, CGO, trimpath,
//	                   race flag, and VCS cleanliness
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"time"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
	hc "github.com/WolfieLeader/agentic-kit/kits/html-css"
	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
	"github.com/WolfieLeader/agentic-kit/kits/terraform"
	ts "github.com/WolfieLeader/agentic-kit/kits/typescript"
)

const usage = "usage: kit sync [-check] | kit check [-fast] [-quiet] | kit audit [-quiet] | kit fix | kit hooks | kit verify-binary [-allow-cgo] [-allow-dirty] <binary>"

func main() {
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
		checkFlag *bool
		fastFlag  *bool
		quietFlag *bool
	)

	switch args[0] {
	case "sync":
		checkFlag = flags.Bool("check", false, "fail when "+kit.ConfigFile+" is not what sync would write")
	case "check":
		fastFlag = flags.Bool("fast", false, "run the checks that only read files")
		quietFlag = flags.Bool("quiet", false, "print only the steps that fail")
	case "audit":
		quietFlag = flags.Bool("quiet", false, "print only the steps that fail")
	case "fix", "hooks":
	case "verify-binary":
		return kit.VerifyBinary(args[1:], out)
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

		return hookPrePush(ctx, dir, remote, githubAPI{&http.Client{Timeout: 10 * time.Second}, step.GitHubAPI}, os.Stdin, out)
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
	}

	return sync(dir, *checkFlag, out)
}

// sync writes what every kit in use renders, or with check compares it with
// the files.
func sync(dir string, check bool, out io.Writer) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("open the project folder: %w", err)
	}

	// Every kit reads the file; one error says it is missing.
	if _, _, err = projectFile(root); err != nil {
		return errors.Join(err, root.Close())
	}

	return errors.Join(syncKits(root, check, out), terraform.Sync(root, check, out), root.Close())
}

// syncKits renders the configuration of each kit the project uses and
// writes it, or with check compares it with the one in the folder.
func syncKits(root *os.Root, check bool, out io.Writer) error {
	data, keys, err := projectFile(root)
	if err != nil {
		return err
	}

	typescript, htmlCSS := slices.Contains(keys, "typescript"), slices.Contains(keys, hc.Section)

	err = kit.Sync(root, check, out)
	if errors.Is(err, kit.ErrNoGoModule) {
		err = nil
		if !typescript && !htmlCSS {
			err = step.Say(out, "no go.mod here: the Go kit has nothing to write\n")
		}
	}

	if typescript {
		// The HTML and CSS kit adds Tailwind class sorting and its generated
		// files to oxfmt's one configuration.
		html, parseErr := hc.ParseSection(data)
		if parseErr != nil {
			return errors.Join(err, parseErr)
		}

		err = errors.Join(err, ts.Sync(root, check, out, html.FormatOptions(), html.Generated))
	}

	if htmlCSS {
		err = errors.Join(err, hc.Sync(root, typescript, check, out))
	}

	return err
}
