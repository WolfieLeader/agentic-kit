package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyBinary(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	write(t, dir, "go.mod", "module example.com/bincheck\n\ngo 1.27.0\n")
	write(t, dir, "main.go", "package main\n\nfunc main() {}\n")

	build := func(name string, env []string, args ...string) string {
		t.Helper()

		bin := filepath.Join(dir, name)
		cmdArgs := append([]string{"build", "-o", bin}, args...)
		cmdArgs = append(cmdArgs, ".")

		cmd := exec.CommandContext(t.Context(), "go", cmdArgs...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), env...)

		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %s: %v\n%s", strings.Join(cmdArgs, " "), err, out)
		}

		return bin
	}

	goodBin := build("good", []string{"CGO_ENABLED=0"}, "-trimpath")

	var out bytes.Buffer
	if err := run(t.Context(), []string{"verify-binary", goodBin}, dir, &out); err != nil {
		t.Fatalf("verify-binary good: %v\n%s", err, out.String())
	}

	noTrimBin := build("notrim", []string{"CGO_ENABLED=0"})
	wantError(t, run(t.Context(), []string{"verify-binary", noTrimBin}, dir, &out), "without -trimpath")

	cgoBin := build("cgo", []string{"CGO_ENABLED=1"}, "-trimpath")
	wantError(t, run(t.Context(), []string{"verify-binary", cgoBin}, dir, &out), "CGO_ENABLED=")

	if err := run(t.Context(), []string{"verify-binary", "-allow-cgo", cgoBin}, dir, &out); err != nil {
		t.Errorf("verify-binary -allow-cgo: %v", err)
	}

	raceBin := build("race", []string{"CGO_ENABLED=1"}, "-trimpath", "-race")
	wantError(t, run(t.Context(), []string{"verify-binary", "-allow-cgo", raceBin}, dir, &out), "built with -race")
}
