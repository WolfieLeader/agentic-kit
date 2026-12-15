package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

// sampleResult is a hand-made eval result with one control case and three
// trials per arm, and sampleAnswers holds its two answers by SHA-256.
const (
	sampleResult = `{
  "schema": 2,
  "created_on": "2026-12-15",
  "expires_on": "2027-01-14",
  "harness": {"name": "claude-code", "version": "2.1.347"},
  "model": {"requested": "haiku", "effective": "claude-haiku-5-5", "evidence": "the models the result message bills (modelUsage)"},
  "effort": {"requested": "low", "effective": "low", "evidence": "--effort with CLAUDE_CODE_EFFORT_LEVEL unset; no debug-log line names an effort cap"},
  "case_set": {"path": "evals/cases.yaml", "sha256": "2d711642b726b04401627ca9fbac32f5c8530fb1903cc4db02258717921a4881", "commit": "0000000000000000000000000000000000000000"},
  "trials": 3,
  "keep_rule": "one-sided Fisher exact test on passes, p <= 0.05",
  "cases": [
    {
      "id": "control-branch",
      "file": "evals/control.md",
      "line": "- Name every branch ak/<topic>.",
      "control": true,
      "grader": {"kind": "regex"},
      "with": {
        "passes": 3,
        "false_positives": 0,
        "runs": [
          {"answer_sha256": "2e8b5c7898f11d7bbf11d3d1728983c63829eff3596526a411e294c041f8c86f", "pass": true, "false_positive": false, "models": "claude-haiku-5-5", "turns": 1, "stop": "success", "cost_usd": 0.001},
          {"answer_sha256": "2e8b5c7898f11d7bbf11d3d1728983c63829eff3596526a411e294c041f8c86f", "pass": true, "false_positive": false, "models": "claude-haiku-5-5", "turns": 1, "stop": "success", "cost_usd": 0.001},
          {"answer_sha256": "2e8b5c7898f11d7bbf11d3d1728983c63829eff3596526a411e294c041f8c86f", "pass": true, "false_positive": false, "models": "claude-haiku-5-5", "turns": 1, "stop": "success", "cost_usd": 0.001}
        ]
      },
      "without": {
        "passes": 0,
        "false_positives": 0,
        "runs": [
          {"answer_sha256": "459833cc95a76b41678d1d6437b3dfc59d1b1b4128195534433a8cabcb56131f", "pass": false, "false_positive": false, "models": "claude-haiku-5-5", "turns": 1, "stop": "success", "cost_usd": 0.001},
          {"answer_sha256": "459833cc95a76b41678d1d6437b3dfc59d1b1b4128195534433a8cabcb56131f", "pass": false, "false_positive": false, "models": "claude-haiku-5-5", "turns": 1, "stop": "success", "cost_usd": 0.001},
          {"answer_sha256": "459833cc95a76b41678d1d6437b3dfc59d1b1b4128195534433a8cabcb56131f", "pass": false, "false_positive": false, "models": "claude-haiku-5-5", "turns": 1, "stop": "success", "cost_usd": 0.001}
        ]
      },
      "p_value": 0.05,
      "verdict": "control-passed"
    }
  ]
}
`

	sampleAnswers = `{
  "2e8b5c7898f11d7bbf11d3d1728983c63829eff3596526a411e294c041f8c86f": "ak/retry-flag",
  "459833cc95a76b41678d1d6437b3dfc59d1b1b4128195534433a8cabcb56131f": "feature/retry-flag"
}
`
)

// TestCheckValidatesEvalResults runs the eval results step over no result,
// a valid one, and one whose verdict its arms do not give.
func TestCheckValidatesEvalResults(t *testing.T) {
	t.Parallel()

	result, answers := sampleResult, sampleAnswers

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
	result, answers := sampleResult, sampleAnswers

	// The copied AGENTS.md holds the kit's section, which only a project
	// with the harness on may have.
	dir := repository(t, ".", map[string]string{
		kit.ProjectFile:                  "harness: {}\n",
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
