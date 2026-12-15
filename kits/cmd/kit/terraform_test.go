package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
	terraform "github.com/WolfieLeader/agentic-kit/kits/terraform"
)

// tfSteps are the Terraform kit's steps of kit check and kit audit, in the
// order a project runs them: audit fills the cache that validate reads.
var tfSteps = []string{"kit sync", "terraform checks", "terraform fmt", "tflint", "terraform init", "terraform validate"}

// tfProjectFiles is a root module each engine checks clean, with no
// provider: terraform_data is the engines' own.
func tfProjectFiles(t *testing.T, engine string) map[string]string {
	t.Helper()

	k, err := terraform.Built()
	if err != nil {
		t.Fatal(err)
	}

	return map[string]string{
		kit.ProjectFile: "terraform:\n  engine: " + engine + "\n",
		"main.tf": "terraform {\n  required_version = \"" + k.Engines[engine].Version + "\"\n\n  backend \"pg\" {}\n}\n\n" +
			"resource \"terraform_data\" \"d\" {\n  input = \"x\"\n}\n",
		terraform.LockFile: "# No provider: terraform_data is built in.\n",
	}
}

// TestTerraformSteps runs the steps with each engine: they pass on a clean
// root module, and each fails on its defect. The cache kit audit fills is a
// folder of the test's.
func TestTerraformSteps(t *testing.T) {
	cache := t.TempDir()
	// os.UserCacheDir reads XDG_CACHE_HOME on Linux and HOME on macOS.
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache)

	for _, engine := range terraform.Engines() {
		dir := repository(t, ".", tfProjectFiles(t, engine))
		printed := runSteps(t, dir, tfSteps...)

		if failed := failures(printed); len(failed) > 0 {
			t.Fatalf("%s: clean project failed %v:\n%s", engine, failed, printed)
		}

		for _, tc := range []struct {
			step, file, content, want string
		}{
			{"terraform fmt", "main.tf", "resource \"terraform_data\" \"d\" {\ninput = \"x\"\n}\n", "main.tf"},
			{"terraform validate", "main.tf", "resource \"terraform_data\" \"d\" {\n  nope = \"x\"\n}\n", `Unsupported argument: An argument named "nope" is not expected here`},
			{"tflint", "vars.tf", "variable \"unused\" {\n  type = string\n}\n", "terraform_unused_declarations"},
			{"terraform checks", "vars.tf", "# tflint-ignore: all\nlocals {}\n", "inline-suppression"},
		} {
			broken := tfProjectFiles(t, engine)
			if tc.file == "main.tf" {
				broken["main.tf"] = strings.SplitAfter(broken["main.tf"], "}\n\n")[0] + tc.content
			} else {
				broken[tc.file] = tc.content
			}

			printed = runSteps(t, repository(t, ".", broken), tfSteps...)
			if failed := failures(printed); !slices.Equal(failed, []string{tc.step}) || !strings.Contains(printed, tc.want) {
				t.Errorf("%s: %s: want %s alone to fail with %q:\n%s", engine, tc.file, tc.step, tc.want, printed)
			}
		}
	}
}

func runSteps(t *testing.T, dir string, names ...string) string {
	t.Helper()

	c, err := newChecker(t.Context(), dir, false, false)
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer

	// kit audit fills the cache kit check's validate reads, so its step runs
	// first. A failing step is printed, and the callers read what is printed.
	if slices.Contains(names, "terraform init") {
		err = c.run(t.Context(), only("terraform init"), &out)
	}

	err = errors.Join(err, c.run(t.Context(), only(slices.DeleteFunc(slices.Clone(names), func(n string) bool { return n == "terraform init" })...), &out))
	if err != nil {
		t.Log(err)
	}

	return out.String()
}

// TestTerraformSection covers when the steps run: a project with Terraform
// files and no section fails, one with neither skips.
func TestTerraformSection(t *testing.T) {
	t.Parallel()

	dir := repository(t, ".", map[string]string{kit.ProjectFile: "", "main.tf": "locals {}\n"})
	if printed := runSteps(t, dir, "terraform checks"); !strings.Contains(printed, "has no terraform section") {
		t.Errorf("files without a section:\n%s", printed)
	}

	dir = repository(t, ".", map[string]string{kit.ProjectFile: "", "testdata/main.tf": "locals {}\n"})
	if printed := runSteps(t, dir, "terraform checks"); !strings.Contains(printed, "skip  terraform checks") {
		t.Errorf("test data alone:\n%s", printed)
	}

	dir = repository(t, ".", tfProjectFiles(t, "opentofu"))
	if err := os.WriteFile(filepath.Join(dir, terraform.ConfigFile), []byte("config {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if out, err := kitSync(t, dir, "-check"); err == nil || !strings.Contains(err.Error(), "was not written by kit sync") {
		t.Errorf("a hand-written %s: %v\n%s", terraform.ConfigFile, err, out)
	}
}
