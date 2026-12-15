package main

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/WolfieLeader/agentic-kit/kits/go/analyzers"
	"github.com/WolfieLeader/agentic-kit/kits/internal/step"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

// fakeTools puts scripts on a PATH of their own: each name runs its script.
func fakeTools(t *testing.T, scripts map[string]string) {
	t.Helper()

	bin := t.TempDir()

	root, err := os.OpenRoot(bin)
	if err != nil {
		t.Fatal(err)
	}

	for name, script := range scripts {
		if err = root.WriteFile(name, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	if err = root.Close(); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", bin)
}

func TestVetFailsWithoutKitVet(t *testing.T) {
	fakeTools(t, nil)

	c := &checker{Module: folder(t, map[string]string{"go.mod": "module example.com/app\n\ngo 1.27\n"})}

	var nothing step.Inapplicable
	if err := kit.Vet(t.Context(), &c.Repo); err == nil || errors.As(err, &nothing) || !strings.Contains(err.Error(), "go get -tool github.com/WolfieLeader/agentic-kit/kits/go/analyzers/cmd/kit-vet") {
		t.Errorf("vet without kit-vet = %v, want a failure that says how to add it", err)
	}
}

func TestVetRunsTheProjectsKitVet(t *testing.T) {
	// The project's go.mod pins its kit-vet; another one on PATH is not it.
	fakeTools(t, map[string]string{"kit-vet": "exit 1", "go": `[ "$1 $2" = "tool kit-vet" ]`})

	c := &checker{Module: folder(t, map[string]string{
		"go.mod":           "module example.com/app\n\ngo 1.27\n\ntool github.com/WolfieLeader/agentic-kit/kits/go/analyzers/cmd/kit-vet\n",
		"agentic-kit.yaml": "go:\n  role: service\n",
	})}

	if err := kit.Vet(t.Context(), &c.Repo); err != nil {
		t.Errorf("vet with kit-vet in go.mod = %v, want go tool kit-vet to run", err)
	}
}

// TestVetPassesTheRole checks that kit-vet learns the project's role, which
// an outer environment cannot change.
func TestVetPassesTheRole(t *testing.T) {
	fakeTools(t, map[string]string{"kit-vet": `[ "$` + analyzers.RoleEnv + `" = cli ]`})
	t.Setenv(analyzers.RoleEnv, "service")

	c := &checker{Module: folder(t, map[string]string{
		"go.mod":           "module example.com/app\n\ngo 1.27\n",
		"agentic-kit.yaml": "go:\n  role: cli\n",
	})}

	// The fake kit-vet reads the variable by the analyzers' name, so this also
	// fails when kit check sets another one.
	if err := kit.Vet(t.Context(), &c.Repo); err != nil {
		t.Errorf("vet = %v, want kit-vet to run with %s=cli", err, analyzers.RoleEnv)
	}
}
