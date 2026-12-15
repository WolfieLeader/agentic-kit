package evals

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"path"
	"regexp"
	"strings"
	"time"
)

// Schema is the version of the result format.
const Schema = 2

const graderModel = "model"

// Verdicts. A line is retired when the arm without it scores at least as
// well. It is kept only when the arm with it passes more often than chance
// explains (KeepRule), and a control must clear the same bar. Between the two
// a case is inconclusive. A case that no trial of either arm passed gives no
// signal: the task or its grade is wrong, and the line would be retired for
// a broken case.
const (
	verdictKeep          = "keep"
	verdictRetire        = "retire"
	verdictInconclusive  = "inconclusive"
	verdictNoSignal      = "no-signal"
	verdictControlPassed = "control-passed"
	verdictControlFailed = "control-failed"
)

// KeepRule is the bar for a keep, recorded in every result. Fisher's exact
// test is exact for the small samples a manual eval affords; one-sided, it
// asks only whether the line helps. At 5 trials per arm it takes 4/5 against
// 0/5, or 5/5 against 1/5; 1/3 against 0/3 gives p = 0.5.
const (
	KeepRule  = "one-sided Fisher exact test on passes, p <= 0.05"
	keepAlpha = 0.05
)

var (
	shaPattern  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	gradeKinds  = regexp.MustCompile(`^(model|(regex|words|command)(\+(regex|words|command))*)$`)
	resultsPath = "evals/results"
)

// Result is one run of a case set.
type Result struct {
	Schema    int    `json:"schema"`
	CreatedOn string `json:"created_on"`
	// ExpiresOn is the last day the result stands for: models and the
	// harness change, and so does what helps them.
	ExpiresOn string    `json:"expires_on"`
	Harness   Harness   `json:"harness"`
	Model     Setting   `json:"model"`
	Effort    Setting   `json:"effort"`
	CaseSet   Digest    `json:"case_set"`
	Trials    int       `json:"trials"`
	KeepRule  string    `json:"keep_rule"`
	Cases     []Outcome `json:"cases"`
}

// Harness is the agent harness that ran the model.
type Harness struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Setting is a setting as the run asked for it and as the harness applied it.
type Setting struct {
	Requested string `json:"requested"`
	Effective string `json:"effective"`
	// Evidence says where the effective value comes from.
	Evidence string `json:"evidence"`
}

// Digest names the case set and the commit the run read.
type Digest struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Commit string `json:"commit"`
}

// Outcome is what one case found.
type Outcome struct {
	ID      string `json:"id"`
	File    string `json:"file"`
	Line    string `json:"line,omitzero"`
	Control bool   `json:"control,omitzero"`
	Grader  Grader `json:"grader"`
	With    Arm    `json:"with"`
	Without Arm    `json:"without"`
	// PValue is the chance that the arm with the line passes at least as
	// often as it did if the line made no difference.
	PValue  float64 `json:"p_value"`
	Verdict string  `json:"verdict"`
}

// Grader names how each answer was graded.
type Grader struct {
	Kind string `json:"kind"`
	// Model is the model that graded, when one did.
	Model         string `json:"model,omitzero"`
	FalsePositive string `json:"false_positive,omitzero"`
}

// Arm is the trials of one arm.
type Arm struct {
	Passes         int     `json:"passes"`
	FalsePositives int     `json:"false_positives"`
	Runs           []Trial `json:"runs"`
}

// Trial is one answer.
type Trial struct {
	AnswerSHA256  string  `json:"answer_sha256"`
	Pass          bool    `json:"pass"`
	FalsePositive bool    `json:"false_positive"`
	Models        string  `json:"models"`
	Turns         int     `json:"turns"`
	Stop          string  `json:"stop"`
	CostUSD       float64 `json:"cost_usd"`
}

func (a *Arm) add(t Trial) {
	a.Runs = append(a.Runs, t)

	if t.Pass {
		a.Passes++
	}

	if t.FalsePositive {
		a.FalsePositives++
	}
}

// verdict decides a case from its arms, each of trials trials.
func verdict(control bool, with, without Arm, trials int) string {
	helps := fisher(with.Passes, without.Passes, trials) <= keepAlpha && with.FalsePositives <= without.FalsePositives

	switch {
	case control && helps:
		return verdictControlPassed
	case control:
		return verdictControlFailed
	case with.Passes == 0 && without.Passes == 0:
		return verdictNoSignal
	case without.Passes >= with.Passes && without.FalsePositives <= with.FalsePositives:
		return verdictRetire
	case helps:
		return verdictKeep
	default:
		return verdictInconclusive
	}
}

// fisher is the one-sided p-value of Fisher's exact test that an arm with a
// passes of n beats one with b passes of n: the chance, with a+b passes
// spread over 2n trials at random, that the first arm holds a or more.
func fisher(a, b, n int) float64 {
	k := a + b
	p := 0.0

	for x := a; x <= min(k, n); x++ {
		p += choose(n, x) * choose(n, k-x) / choose(2*n, k)
	}

	return p
}

func choose(n, k int) float64 {
	if k < 0 || k > n {
		return 0
	}

	c := 1.0
	for i := range min(k, n-k) {
		c = c * float64(n-i) / float64(i+1)
	}

	return c
}

// ResultFile says whether a repository file is an eval result: the current
// ones in evals/results, and older ones kept in folders below it as the
// record of a retirement.
func ResultFile(name string) bool {
	return strings.HasPrefix(name, resultsPath+"/") && path.Ext(name) == ".json" && !strings.HasSuffix(name, answersSuffix)
}

const answersSuffix = ".answers.json"

// AnswersFile is the file that holds a result's raw answers, by SHA-256.
func AnswersFile(result string) string {
	return strings.TrimSuffix(result, ".json") + answersSuffix
}

// Parse reads a result and its answers.
func Parse(result, answers []byte) (*Result, map[string]string, error) {
	var r Result
	if err := json.Unmarshal(result, &r, json.RejectUnknownMembers(true)); err != nil {
		return nil, nil, fmt.Errorf("malformed result: %w", err)
	}

	var a map[string]string
	if err := json.Unmarshal(answers, &a); err != nil {
		return nil, nil, fmt.Errorf("malformed answers: %w", err)
	}

	return &r, a, nil
}

// Validate refuses a result that is malformed, misses an arm or a trial,
// carries a verdict its arms do not give, cites an answer it does not hold,
// or whose control did not separate the arms. With today set, it also
// refuses a result that has expired.
func Validate(r *Result, answers map[string]string, today string) error {
	var problems []error

	fail := func(format string, args ...any) { problems = append(problems, fmt.Errorf(format, args...)) }

	created, createdErr := time.Parse(time.DateOnly, r.CreatedOn)
	expires, expiresErr := time.Parse(time.DateOnly, r.ExpiresOn)

	switch {
	case r.Schema != Schema:
		fail("schema is %d, not %d", r.Schema, Schema)
	case createdErr != nil:
		fail("created_on: %v", createdErr)
	case expiresErr != nil:
		fail("expires_on: %v", expiresErr)
	case !expires.After(created):
		fail("expires_on %s is not after created_on %s", r.ExpiresOn, r.CreatedOn)
	case today != "" && today > r.ExpiresOn:
		fail("expired on %s: run the evals again", r.ExpiresOn)
	}

	for name, v := range map[string]string{
		"harness name": r.Harness.Name, "harness version": r.Harness.Version,
		"requested model": r.Model.Requested, "effective model": r.Model.Effective, "model evidence": r.Model.Evidence,
		"requested effort": r.Effort.Requested, "effective effort": r.Effort.Effective, "effort evidence": r.Effort.Evidence,
		"case set path": r.CaseSet.Path, "commit": r.CaseSet.Commit,
	} {
		if strings.TrimSpace(v) == "" {
			fail("no %s", name)
		}
	}

	if !shaPattern.MatchString(r.CaseSet.SHA256) {
		fail("the case-set digest is not a SHA-256")
	}

	if r.Trials < 1 {
		fail("trials is %d", r.Trials)
	}

	if r.KeepRule != KeepRule {
		fail("keep_rule is %q, not %q", r.KeepRule, KeepRule)
	}

	if len(r.Cases) == 0 {
		fail("no cases")
	}

	seen := map[string]bool{}
	controls := 0

	for _, c := range r.Cases {
		if seen[c.ID] {
			fail("case %q appears twice", c.ID)
		}

		seen[c.ID] = true

		if c.Control {
			controls++
		}

		for _, err := range validateCase(c, r.Trials, answers) {
			fail("case %q: %w", c.ID, err)
		}
	}

	if len(r.Cases) > 0 && controls == 0 {
		fail("no case is a positive control")
	}

	return errors.Join(problems...)
}

func validateCase(c Outcome, trials int, answers map[string]string) []error {
	var problems []error

	fail := func(format string, args ...any) { problems = append(problems, fmt.Errorf(format, args...)) }

	if !idPattern.MatchString(c.ID) || c.File == "" {
		fail("no kebab-case id or no file")
	}

	if !gradeKinds.MatchString(c.Grader.Kind) || c.Grader.FalsePositive != "" && !gradeKinds.MatchString(c.Grader.FalsePositive) {
		fail("unknown grader %q", c.Grader.Kind)
	}

	if (c.Grader.Kind == graderModel || c.Grader.FalsePositive == graderModel) && c.Grader.Model == "" {
		fail("a model graded and the result does not name it")
	}

	problems = append(problems, validateArm("with", c.With, trials, answers)...)
	problems = append(problems, validateArm("without", c.Without, trials, answers)...)

	if p := fisher(c.With.Passes, c.Without.Passes, trials); math.Abs(c.PValue-p) > 1e-9 {
		fail("p_value is %g; the arms give %g", c.PValue, p)
	}

	switch want := verdict(c.Control, c.With, c.Without, trials); {
	case c.Verdict != want:
		fail("the verdict is %q; the arms give %q", c.Verdict, want)
	case want == verdictControlFailed:
		fail("the positive control did not separate the arms: this run cannot tell help from noise")
	}

	return problems
}

func validateArm(name string, arm Arm, trials int, answers map[string]string) []error {
	if len(arm.Runs) == 0 {
		return []error{fmt.Errorf("the arm %s is missing", name)}
	}

	var problems []error

	fail := func(format string, args ...any) { problems = append(problems, fmt.Errorf(format, args...)) }

	if len(arm.Runs) != trials {
		fail("the arm %s has %d trials, not %d", name, len(arm.Runs), trials)
	}

	var counted Arm
	for _, t := range arm.Runs {
		counted.add(t)

		if t.Models == "" || t.Stop == "" {
			fail("a trial of the arm %s names no model or stop reason", name)
		}

		text, ok := answers[t.AnswerSHA256]

		switch {
		case !shaPattern.MatchString(t.AnswerSHA256):
			fail("a trial of the arm %s has no answer SHA-256", name)
		case !ok:
			fail("the answers file does not hold answer %s", t.AnswerSHA256)
		case sha(text) != t.AnswerSHA256:
			fail("answer %s does not hash to its name", t.AnswerSHA256)
		}
	}

	if counted.Passes != arm.Passes || counted.FalsePositives != arm.FalsePositives {
		fail("the arm %s counts %d passes and %d false positives; its trials give %d and %d",
			name, arm.Passes, arm.FalsePositives, counted.Passes, counted.FalsePositives)
	}

	return problems
}

func sha(text string) string {
	sum := sha256.Sum256([]byte(text))

	return hex.EncodeToString(sum[:])
}

// Report says what a result found, in plain words.
func Report(r *Result) string {
	var b strings.Builder

	_, _ = fmt.Fprintf(&b, "%s %s, model %s (asked %s), effort %s, %d trials per arm, case set %.12s, expires %s\nkeep rule: %s\n\n",
		r.Harness.Name, r.Harness.Version, r.Model.Effective, r.Model.Requested, r.Effort.Effective, r.Trials, r.CaseSet.SHA256, r.ExpiresOn, r.KeepRule)

	for _, c := range r.Cases {
		_, _ = fmt.Fprintf(&b, "%-15s %-21s with %d/%d (fp %d)  without %d/%d (fp %d)  p %.3f  %s\n",
			c.Verdict, c.ID, c.With.Passes, r.Trials, c.With.FalsePositives, c.Without.Passes, r.Trials, c.Without.FalsePositives, c.PValue, c.Grader.Kind)
	}

	b.WriteString("\n")

	for _, c := range r.Cases {
		subject := c.File
		if c.Line != "" {
			subject = fmt.Sprintf("the %s line %q", c.File, c.Line)
		}

		switch c.Verdict {
		case verdictRetire:
			_, _ = fmt.Fprintf(&b, "Retire %s: the arm without it passed %d of %d, the arm with it %d of %d.\n",
				subject, c.Without.Passes, r.Trials, c.With.Passes, r.Trials)
		case verdictKeep:
			_, _ = fmt.Fprintf(&b, "Keep %s: the arm with it passed %d of %d, the arm without it %d of %d (p = %.3f).\n",
				subject, c.With.Passes, r.Trials, c.Without.Passes, r.Trials, c.PValue)
		case verdictInconclusive:
			_, _ = fmt.Fprintf(&b, "Inconclusive on %s: the arm with it passed %d of %d, the arm without it %d of %d (p = %.3f, a keep needs p <= %.2f). Run more trials.\n",
				subject, c.With.Passes, r.Trials, c.Without.Passes, r.Trials, c.PValue, keepAlpha)
		case verdictNoSignal:
			_, _ = fmt.Fprintf(&b, "No signal from %s: neither arm passed a trial, so the case cannot say whether it helps. Check the grade against the answers.\n", subject)
		case verdictControlFailed:
			_, _ = fmt.Fprintf(&b, "The control %s did not separate the arms: no verdict of this run stands.\n", c.ID)
		}
	}

	_, _ = fmt.Fprintf(&b, "A retire needs only that the arm without the line is not behind; with %d trials per arm, read the answers before you delete a line.\n", r.Trials)

	return b.String()
}
