package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

// sample reads the hand-made eval result in evals/testdata and its answers.
func sample(t *testing.T) (result, answers string) {
	t.Helper()

	return mustRead(t, "evals/testdata/sample.json"), mustRead(t, "evals/testdata/sample.answers.json")
}

// TestCheckValidatesEvalResults runs the eval results step over no result,
// a valid one, and one whose verdict its arms do not give.
func TestCheckValidatesEvalResults(t *testing.T) {
	t.Parallel()

	result, answers := sample(t)

	for _, tt := range []struct {
		name  string
		files map[string]string
		want  string
		fails bool
	}{
		{"none", map[string]string{}, "skip  eval results: the repository has no eval result\n", false},
		{"valid", map[string]string{"evals/results/run.json": result, "evals/results/run.answers.json": answers}, "ok    eval results\n", false},
		{"broken", map[string]string{
			"evals/results/run.json":         strings.Replace(result, `"verdict": "control-passed"`, `"verdict": "keep"`, 1),
			"evals/results/run.answers.json": answers,
		}, `the verdict is "keep"; the arms give "control-passed"`, true},
		{"no answers", map[string]string{"evals/results/run.json": result}, "run.answers.json", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tt.files[kit.ProjectFile] = ""
			dir := repository(t, ".", tt.files)

			c, err := newChecker(t.Context(), dir, true, false)
			if err != nil {
				t.Fatalf("read the repository: %v", err)
			}

			var out bytes.Buffer

			err = c.run(t.Context(), only("eval results"), &out)

			if (err != nil) != tt.fails || !strings.Contains(out.String(), tt.want) {
				t.Errorf("want %q in:\n%s", tt.want, out.String())
			}
		})
	}
}

// TestEvalVerifyRefusesAStaleResult checks that kit eval verify refuses the
// sample: its case-set digest names no real case set, and it expires.
func TestEvalVerifyRefusesAStaleResult(t *testing.T) {
	result, answers := sample(t)

	dir := repository(t, ".", map[string]string{
		kit.ProjectFile:                  "",
		"evals/cases.yaml":               mustRead(t, "evals/cases.yaml"),
		"evals/control.md":               mustRead(t, "evals/control.md"),
		"CLAUDE.md":                      mustRead(t, "CLAUDE.md"),
		"AGENTS.md":                      mustRead(t, "AGENTS.md"),
		"evals/results/run.json":         result,
		"evals/results/run.answers.json": answers,
	})

	var out bytes.Buffer

	if err := run(t.Context(), []string{"eval", "verify"}, dir, &out); err == nil || !strings.Contains(err.Error(), "run the evals again") {
		t.Errorf("got %v, want a stale or expired result refused\n%s", err, out.String())
	}
}

func mustRead(t *testing.T, name string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}
