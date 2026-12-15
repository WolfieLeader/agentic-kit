package kit

import (
	"debug/buildinfo"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

type binaryOptions struct {
	allowCGO   bool
	allowDirty bool
}

// verifyBinary inspects a compiled Go binary using debug/buildinfo and checks
// release hygiene: pinned Go toolchain release, CGO_ENABLED=0, -trimpath,
// no -race instrumentation, and clean VCS state.
func verifyBinary(path string, opts binaryOptions, out io.Writer) error {
	info, err := buildinfo.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read Go build info from %s: %w", path, err)
	}

	k, err := Built()
	if err != nil {
		return fmt.Errorf("load the kit: %w", err)
	}

	problems := checkBuildInfo(info, k.Go, opts)
	if len(problems) > 0 {
		return fmt.Errorf("%s failed binary verification:\n%s", path, strings.Join(problems, "\n"))
	}

	return step.Say(out, "ok    %s (%s)\n", path, info.GoVersion)
}

func checkBuildInfo(info *buildinfo.BuildInfo, wantGo string, opts binaryOptions) []string {
	var problems []string

	wantPrefix := "go" + wantGo
	if info.GoVersion != wantPrefix && !strings.HasPrefix(info.GoVersion, wantPrefix+".") {
		problems = append(problems, fmt.Sprintf("Go version is %q, want %s.x", info.GoVersion, wantPrefix))
	}

	settings := map[string]string{}
	for _, s := range info.Settings {
		settings[s.Key] = s.Value
	}

	if !opts.allowCGO && settings["CGO_ENABLED"] != "0" {
		problems = append(problems, fmt.Sprintf("CGO_ENABLED=%q, want \"0\" (build with CGO_ENABLED=0 or pass -allow-cgo)", settings["CGO_ENABLED"]))
	}

	if settings["-trimpath"] != "true" {
		problems = append(problems, "binary was built without -trimpath (leaks local filesystem paths)")
	}

	if settings["-race"] == "true" {
		problems = append(problems, "binary was built with -race (do not ship race-instrumented binaries)")
	}

	if !opts.allowDirty && settings["vcs.modified"] == "true" {
		problems = append(problems, "binary was built from a dirty working tree (vcs.modified=true)")
	}

	return problems
}

// VerifyBinary is kit verify-binary: it checks the release hygiene of the
// compiled Go binary its arguments name.
func VerifyBinary(args []string, out io.Writer) error {
	path, opts, err := parseVerifyBinaryArgs(args)
	if err != nil {
		return err
	}

	return verifyBinary(path, opts, out)
}

// parseVerifyBinaryArgs parses `kit verify-binary [-allow-cgo] [-allow-dirty] <path>`.
func parseVerifyBinaryArgs(args []string) (string, binaryOptions, error) {
	var (
		opts binaryOptions
		path string
	)

	for _, a := range args {
		switch a {
		case "-allow-cgo", "--allow-cgo":
			opts.allowCGO = true
		case "-allow-dirty", "--allow-dirty":
			opts.allowDirty = true
		default:
			if strings.HasPrefix(a, "-") || path != "" {
				return "", opts, errors.New("usage: kit verify-binary [-allow-cgo] [-allow-dirty] <binary>")
			}

			path = a
		}
	}

	if path == "" {
		return "", opts, errors.New("usage: kit verify-binary [-allow-cgo] [-allow-dirty] <binary>")
	}

	return path, opts, nil
}
