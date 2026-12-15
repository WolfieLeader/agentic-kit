package evals_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/WolfieLeader/agentic-kit/evals"
	"go.uber.org/goleak"
)

// fakeClaude stands in for the claude CLI. It answers "ak/retry-flag" when
// the instructions it was given name the ak/ convention, prints rules.md for
// the prompt "cat", passes every answer it grades, and prints the
// stream-json messages a real run prints.
const fakeClaude = `#!/bin/sh
prompt=$2
sys=""
while [ $# -gt 0 ]; do
	if [ "$1" = --append-system-prompt-file ]; then sys=$2; fi
	shift
done
if [ -n "$CLAUDE_CODE_EFFORT_LEVEL" ]; then a="effort leaked"
elif [ "$prompt" = cat ]; then a=$(tr '\n' ' ' < rules.md)
else case $prompt in
	"You grade"*) a=PASS ;;
	*) if [ -n "$sys" ] && grep -q 'ak/' "$sys"; then a=ak/retry-flag; else a=feature/retry-flag; fi ;;
esac
fi
printf '{"type":"system","subtype":"init","claude_code_version":"9.9.9"}\n'
printf '{"type":"result","subtype":"success","is_error":false,"api_error_status":null,"num_turns":1,"total_cost_usd":0.001,"result":"%s","modelUsage":{"fake-model":{}}}\n' "$a"
`

const rules = "# Rules\n\n- Name branches ak/<topic>.\n- Say hi.\n"

const cases = `cases:
  - id: control
    file: rules.md
    line: "- Name branches ak/<topic>."
    control: true
    prompt: branch
    max_turns: 1
    grade: {match: ['^ak/']}
  - id: dead-weight
    file: rules.md
    line: "- Say hi."
    prompt: branch
    max_turns: 1
    grade: {match: ['retry']}
  - id: broken
    file: rules.md
    line: "- Say hi."
    prompt: branch
    max_turns: 1
    grade: {match: ['never']}
  - id: read-back
    file: rules.md
    line: "- Say hi."
    prompt: cat
    workspace: repo
    tools: Read
    max_turns: 2
    grade: {match: ['Say hi']}
  - id: graded
    file: rules.md
    line: "- Say hi."
    prompt: branch
    max_turns: 1
    grade: {rubric: Names a branch.}
    false_positive: {match: ['retry']}
`

// repository writes the files into a new git repository and commits them.
func repository(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()
	for name, text := range files {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"commit", "-q", "-m", "start"}} {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
			"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com")

		if said, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, said)
		}
	}

	return dir
}

func options(t *testing.T, repo string) evals.Options {
	t.Helper()

	claude := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(claude, []byte(fakeClaude), 0o700); err != nil {
		t.Fatal(err)
	}

	return evals.Options{
		Repo: repo, Cases: "cases.yaml", Model: "haiku", Effort: "low", Trials: 3, MaxCalls: 40, Days: 30, Jobs: 3,
		Claude: claude, Today: "2026-12-15", Log: &bytes.Buffer{},
	}
}

// TestMain fails the package when a test leaves a goroutine running, such
// as a trial worker Run did not wait for.
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

// TestRunComparesTheArms runs every kind of case through a fake claude and
// checks the verdicts, the ablated workspace, and what the result records.
func TestRunComparesTheArms(t *testing.T) {
	t.Setenv("CLAUDE_CODE_EFFORT_LEVEL", "max")

	r, answers := run(t)

	want := map[string]struct {
		verdict       string
		with, without int
		fp            int
	}{
		"control":     {"control-passed", 3, 0, 0},
		"dead-weight": {"retire", 3, 3, 0},
		"broken":      {"no-signal", 0, 0, 0},
		// The arm without the line reads a rules.md without it.
		"read-back": {"keep", 3, 0, 0},
		"graded":    {"retire", 3, 3, 3},
	}

	for _, c := range r.Cases {
		w := want[c.ID]
		if c.Verdict != w.verdict || c.With.Passes != w.with || c.Without.Passes != w.without || c.With.FalsePositives != w.fp {
			t.Errorf("%s: %s with %d without %d fp %d; want %+v", c.ID, c.Verdict, c.With.Passes, c.Without.Passes, c.With.FalsePositives, w)
		}
	}

	graded := r.Cases[4]
	if graded.Grader.Kind != "model" || graded.Grader.Model != "fake-model" || graded.Grader.FalsePositive != "regex" || graded.Without.FalsePositives != 3 {
		t.Errorf("the model-graded case records %+v, without fp %d", graded.Grader, graded.Without.FalsePositives)
	}

	if r.Harness.Version != "9.9.9" || r.Model.Effective != "fake-model" || r.Effort.Effective != "low" || r.ExpiresOn != "2027-01-14" || len(r.CaseSet.Commit) != 40 {
		t.Errorf("the run records %+v %+v %+v %s %s", r.Harness, r.Model, r.Effort, r.ExpiresOn, r.CaseSet.Commit)
	}

	if _, leaked := answers[sha("effort leaked")]; leaked {
		t.Error("CLAUDE_CODE_EFFORT_LEVEL reached claude and would override --effort")
	}

	if err := evals.Validate(r, answers, "2026-12-15"); err != nil {
		t.Errorf("a fresh result fails validation: %v", err)
	}
}

func run(t *testing.T) (*evals.Result, map[string]string) {
	t.Helper()

	repo := repository(t, map[string]string{"rules.md": rules, "cases.yaml": cases})

	r, answers, err := evals.Run(t.Context(), options(t, repo))
	if err != nil {
		t.Fatal(err)
	}

	return r, answers
}

func sha(text string) string {
	sum := sha256.Sum256([]byte(text))

	return hex.EncodeToString(sum[:])
}

// TestRunRefuses checks what stops a run before it calls the model.
func TestRunRefuses(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name  string
		edit  func(t *testing.T, repo string, opts *evals.Options)
		cases string
		want  string
	}{
		{"over the cap", func(_ *testing.T, _ string, o *evals.Options) { o.MaxCalls = 35 }, cases, "needs 36 model calls"},
		{"a changed tree", func(t *testing.T, repo string, _ *evals.Options) {
			t.Helper()

			if err := os.WriteFile(filepath.Join(repo, "rules.md"), []byte(rules+"- More.\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}, cases, "commit or stash"},
		{"no control", nil, strings.Replace(cases, "control: true", "control: false", 1), "no case is a positive control"},
		{"a line not there", nil, strings.Replace(cases, "line: \"- Say hi.\"\n    prompt: branch\n    max_turns: 1\n    grade: {match", "line: \"- Absent.\"\n    prompt: branch\n    max_turns: 1\n    grade: {match", 1), "appears 0 times"},
		{"a rubric with a regex", nil, strings.Replace(cases, "grade: {rubric: Names a branch.}", "grade: {rubric: Names a branch., match: [x]}", 1), "a rubric stands alone"},
		{"a command without a workspace", nil, strings.Replace(cases, "grade: {match: ['retry']}", "grade: {command: 'true'}", 1), "needs workspace: repo"},
		{"an unknown field", nil, strings.Replace(cases, "max_turns: 1\n    grade: {match: ['retry']}", "max_turns: 1\n    grades: {}", 1), "grades"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := repository(t, map[string]string{"rules.md": rules, "cases.yaml": tt.cases})
			opts := options(t, repo)

			if tt.edit != nil {
				tt.edit(t, repo, &opts)
			}

			if _, _, err := evals.Run(t.Context(), opts); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want %q", err, tt.want)
			}
		})
	}
}

// TestValidateRefuses breaks a valid result one way at a time.
func TestValidateRefuses(t *testing.T) {
	r, answers := run(t)

	for _, tt := range []struct {
		name  string
		today string
		edit  func(r *evals.Result, a map[string]string)
		want  string
	}{
		{"expired", "2027-01-15", nil, "expired on 2027-01-14"},
		{"an arm missing", "", func(r *evals.Result, _ map[string]string) { r.Cases[1].Without = evals.Arm{} }, `the arm without is missing`},
		{"a trial missing", "", func(r *evals.Result, _ map[string]string) {
			r.Cases[1].With.Runs = r.Cases[1].With.Runs[1:]
			r.Cases[1].With.Passes = 2
		}, "has 2 trials, not 3"},
		{"a verdict the arms do not give", "", func(r *evals.Result, _ map[string]string) { r.Cases[1].Verdict = "keep" }, `the arms give "retire"`},
		{"a wrong p-value", "", func(r *evals.Result, _ map[string]string) { r.Cases[0].PValue = 0.5 }, "p_value is 0.5"},
		{"another keep rule", "", func(r *evals.Result, _ map[string]string) { r.KeepRule = "p <= 0.5" }, "keep_rule is"},
		{"a recount", "", func(r *evals.Result, _ map[string]string) { r.Cases[1].With.Passes = 1 }, "its trials give 3"},
		{"an answer not held", "", func(_ *evals.Result, a map[string]string) { clear(a) }, "does not hold answer"},
		{"an answer that does not hash", "", func(_ *evals.Result, a map[string]string) {
			for k := range a {
				a[k] += " "
			}
		}, "does not hash to its name"},
		{"a failed control", "", func(r *evals.Result, _ map[string]string) {
			r.Cases[0].Without = r.Cases[0].With
			r.Cases[0].Verdict = "control-failed"
		}, "cannot tell help from noise"},
		{"no effective effort", "", func(r *evals.Result, _ map[string]string) { r.Effort.Effective = "" }, "no effective effort"},
		{"no harness version", "", func(r *evals.Result, _ map[string]string) { r.Harness.Version = "" }, "no harness version"},
		{"a model grader unnamed", "", func(r *evals.Result, _ map[string]string) { r.Cases[4].Grader.Model = "" }, "does not name it"},
		{"a bad digest", "", func(r *evals.Result, _ map[string]string) { r.CaseSet.SHA256 = "abc" }, "not a SHA-256"},
		{"a malformed date", "", func(r *evals.Result, _ map[string]string) { r.ExpiresOn = "soon" }, "expires_on"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			broken, held := clone(t, r, answers)

			if tt.edit != nil {
				tt.edit(broken, held)
			}

			if err := evals.Validate(broken, held, tt.today); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want %q", err, tt.want)
			}
		})
	}

	if _, _, err := evals.Parse([]byte(`{"schema":1,"extra":true}`), []byte(`{}`)); err == nil {
		t.Error("Parse took a result with an unknown field")
	}
}

func clone(t *testing.T, r *evals.Result, answers map[string]string) (*evals.Result, map[string]string) {
	t.Helper()

	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}

	saved, err := json.Marshal(answers)
	if err != nil {
		t.Fatal(err)
	}

	c, a, err := evals.Parse(data, saved)
	if err != nil {
		t.Fatal(err)
	}

	return c, a
}

// TestReportSaysWhatToRetire checks the plain-words report.
func TestReportSaysWhatToRetire(t *testing.T) {
	r, _ := run(t)
	report := evals.Report(r)

	for _, want := range []string{
		`Retire the rules.md line "- Say hi.": the arm without it passed 3 of 3, the arm with it 3 of 3.`,
		`Keep the rules.md line "- Say hi.": the arm with it passed 3 of 3, the arm without it 0 of 3 (p = 0.050).`,
		`No signal from the rules.md line "- Say hi.": neither arm passed a trial`,
		"read the answers before you delete a line",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("want %q in:\n%s", want, report)
		}
	}
}
