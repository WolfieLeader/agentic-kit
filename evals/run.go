package evals

import (
	"archive/tar"
	"bytes"
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// Options configure a run.
type Options struct {
	// Repo is the repository's top folder.
	Repo string
	// Cases is the case file, relative to Repo.
	Cases  string
	Model  string
	Effort string
	Trials int
	// MaxCalls refuses a run that would call the model more often.
	MaxCalls int
	// Days is how long the result stands.
	Days int
	Jobs int
	// Claude is the claude program.
	Claude string
	// Today is the run's date, as YYYY-MM-DD in UTC.
	Today string
	// Log receives one line per finished trial.
	Log io.Writer
}

const (
	// harnessName is the harness a run drives.
	harnessName = "claude-code"
	// debugLog is the debug log's name in a trial's scratch folder.
	debugLog = "debug.log"
)

// effortMention finds a debug-log line about effort: the CLI writes its
// notice that an organization cap lowered the effort there when the output
// is JSON (code.claude.com/docs/en/model-config#organization-effort-limits).
var effortMention = regexp.MustCompile(`(?i)effort`)

// Run runs every case of the set, with and without its line, opts.Trials
// times each, and returns the result and the raw answers by SHA-256.
func Run(ctx context.Context, opts Options) (*Result, map[string]string, error) {
	set, err := Load(opts.Repo, opts.Cases)
	if err != nil {
		return nil, nil, err
	}

	if calls := plannedCalls(set, opts.Trials); calls > opts.MaxCalls {
		return nil, nil, fmt.Errorf("the run needs %d model calls, over the cap of %d: lower -trials or raise -max-calls", calls, opts.MaxCalls)
	}

	commit, err := committed(ctx, opts.Repo)
	if err != nil {
		return nil, nil, err
	}

	today, err := time.Parse(time.DateOnly, opts.Today)
	if err != nil {
		return nil, nil, err
	}

	r := &Result{
		Schema:    Schema,
		CreatedOn: opts.Today,
		ExpiresOn: today.AddDate(0, 0, opts.Days).Format(time.DateOnly),
		Harness:   Harness{Name: harnessName},
		Model:     Setting{Requested: opts.Model, Evidence: "the models the result message bills (modelUsage)"},
		Effort: Setting{
			Requested: opts.Effort, Effective: opts.Effort,
			Evidence: "--effort with CLAUDE_CODE_EFFORT_LEVEL unset; no debug-log line names an effort cap",
		},
		CaseSet:  Digest{Path: set.Path, SHA256: set.Digest, Commit: commit},
		Trials:   opts.Trials,
		KeepRule: KeepRule,
	}

	trials, err := runAll(ctx, opts, set)
	if err != nil {
		return nil, nil, err
	}

	answers := map[string]string{}
	versions := map[string]bool{}
	models := map[string]bool{}

	for i, c := range set.Cases {
		o := Outcome{ID: c.ID, File: c.File, Line: c.Line, Control: c.Control, Grader: Grader{Kind: c.Grade.Kind()}}
		if c.FalsePositive != nil {
			o.Grader.FalsePositive = c.FalsePositive.Kind()
		}

		for _, t := range trials[i] {
			answers[t.Trial.AnswerSHA256] = t.answer
			versions[t.version] = true
			models[t.Trial.Models] = true

			if t.grader != "" {
				o.Grader.Model = t.grader
			}

			if t.with {
				o.With.add(t.Trial)
			} else {
				o.Without.add(t.Trial)
			}
		}

		o.PValue = fisher(o.With.Passes, o.Without.Passes, opts.Trials)
		o.Verdict = verdict(c.Control, o.With, o.Without, opts.Trials)
		r.Cases = append(r.Cases, o)
	}

	if len(versions) != 1 {
		return nil, nil, fmt.Errorf("the harness changed during the run: %s", strings.Join(slices.Sorted(maps.Keys(versions)), ", "))
	}

	r.Harness.Version = slices.Collect(maps.Keys(versions))[0]
	r.Model.Effective = strings.Join(slices.Sorted(maps.Keys(models)), " | ")

	return r, answers, nil
}

// plannedCalls counts the model calls a run makes: one per trial, and one
// more per model-graded check.
func plannedCalls(set *CaseSet, trials int) int {
	n := 0

	for _, c := range set.Cases {
		per := 1 + c.Grade.modelCalls()
		if c.FalsePositive != nil {
			per += c.FalsePositive.modelCalls()
		}

		n += 2 * trials * per
	}

	return n
}

// committed returns the commit a run reads, and refuses a tree with changes
// to tracked files: the result must say what it ran.
func committed(ctx context.Context, repo string) (string, error) {
	status, err := git(ctx, repo, "status", "--porcelain", "--untracked-files=no")
	if err != nil {
		return "", err
	}

	if strings.TrimSpace(status) != "" {
		return "", fmt.Errorf("commit or stash the changes to tracked files first: a result names the commit it ran\n%s", status)
	}

	head, err := git(ctx, repo, "rev-parse", "HEAD")

	return strings.TrimSpace(head), err
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	var out, said bytes.Buffer

	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Stdout = &out
	cmd.Stderr = &said

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(said.String()))
	}

	return out.String(), nil
}

// trial is one finished run of a case's arm.
type trial struct {
	Trial

	with    bool
	answer  string
	version string
	grader  string
}

// runAll runs every trial, opts.Jobs at a time, with the arms interleaved so
// time affects both alike. It stops at the first harness failure.
func runAll(ctx context.Context, opts Options, set *CaseSet) ([][]trial, error) {
	type job struct {
		c, n int
		with bool
	}

	var jobs []job

	for n := range opts.Trials {
		for c := range set.Cases {
			jobs = append(jobs, job{c, n, true}, job{c, n, false})
		}
	}

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	results := make([][]trial, len(set.Cases))
	queue := make(chan job)

	var (
		mu sync.Mutex
		wg sync.WaitGroup
	)

	for range max(opts.Jobs, 1) {
		wg.Go(func() {
			for j := range queue {
				c := set.Cases[j.c]

				t, err := runTrial(ctx, opts, set, c, j.with)
				if err != nil {
					cancel(fmt.Errorf("case %q: %w", c.ID, err))

					continue
				}

				mu.Lock()
				results[j.c] = append(results[j.c], t)
				_, err = fmt.Fprintf(opts.Log, "%-21s %-7s pass=%-5t fp=%-5t turns=%d %s\n", c.ID, armName(j.with), t.Pass, t.FalsePositive, t.Turns, t.Stop)
				mu.Unlock()

				if err != nil {
					cancel(err)
				}
			}
		})
	}

	for _, j := range jobs {
		if ctx.Err() != nil {
			break
		}

		queue <- j
	}

	close(queue)
	wg.Wait()

	if err := context.Cause(ctx); err != nil {
		return nil, err
	}

	return results, nil
}

func armName(with bool) string {
	if with {
		return "with"
	}

	return "without"
}

// runTrial runs one arm of a case once and grades the answer.
func runTrial(ctx context.Context, opts Options, set *CaseSet, c Case, with bool) (_ trial, err error) {
	scratch, err := os.MkdirTemp("", "kit-eval-")
	if err != nil {
		return trial{}, err
	}

	defer func() { err = errors.Join(err, os.RemoveAll(scratch)) }()

	return trialIn(ctx, opts, set, c, with, scratch)
}

// trialIn runs one arm of a case in the scratch folder.
func trialIn(ctx context.Context, opts Options, set *CaseSet, c Case, with bool, scratch string) (trial, error) {
	workspace := filepath.Join(scratch, "workspace")

	withText, withoutText := set.arms(c)

	text := withoutText
	if with {
		text = withText
	}

	if err := prepare(ctx, opts.Repo, workspace, c, text); err != nil {
		return trial{}, err
	}

	answer, err := ask(ctx, opts, scratch, workspace, c.Prompt, c.File, text, c.Tools, c.MaxTurns)
	if err != nil {
		return trial{}, err
	}

	t := trial{
		AnswerSHA256: sha(answer.text), Models: answer.models, Turns: answer.turns, Stop: answer.stop, CostUSD: answer.cost,
		with: with, answer: answer.text, version: answer.version,
	}

	t.Pass, t.grader, err = grade(ctx, opts, scratch, workspace, c.Grade, answer.text)
	if err != nil {
		return trial{}, err
	}

	if c.FalsePositive != nil {
		var grader string

		t.FalsePositive, grader, err = grade(ctx, opts, scratch, workspace, *c.FalsePositive, answer.text)
		if err != nil {
			return trial{}, err
		}

		t.grader = cmp.Or(t.grader, grader)
	}

	return t, nil
}

// prepare makes the folder a trial runs in: empty, or the committed tree
// with the file under test holding the arm's text, so the arm without the
// line cannot read it back.
func prepare(ctx context.Context, repo, workspace string, c Case, text string) error {
	if err := os.Mkdir(workspace, 0o700); err != nil {
		return err
	}

	if c.Workspace != workspaceRepo {
		return nil
	}

	if err := extract(ctx, repo, workspace); err != nil {
		return err
	}

	target := filepath.Join(workspace, filepath.FromSlash(c.File))
	if text == "" {
		return os.Remove(target)
	}

	return os.WriteFile(target, []byte(text), 0o600)
}

// extract writes the committed tree of repo into dir: tracked files only,
// so nothing git ignores reaches the model.
func extract(ctx context.Context, repo, dir string) error {
	cmd := exec.CommandContext(ctx, "git", "archive", "--format=tar", "HEAD")
	cmd.Dir = repo

	var said bytes.Buffer

	cmd.Stderr = &said

	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}

	if err = cmd.Start(); err != nil {
		return err
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return errors.Join(err, cmd.Wait())
	}

	err = untar(root, tar.NewReader(out))
	// Read to the end, so git archive never waits on a full pipe.
	_, drained := io.Copy(io.Discard, out)
	err = errors.Join(err, drained)

	if waitErr := cmd.Wait(); waitErr != nil {
		err = errors.Join(err, fmt.Errorf("git archive: %w: %s", waitErr, strings.TrimSpace(said.String())))
	}

	return errors.Join(err, root.Close())
}

func untar(root *os.Root, archive *tar.Reader) error {
	for {
		h, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return err
		}

		name := filepath.FromSlash(strings.TrimSuffix(h.Name, "/"))

		switch h.Typeflag {
		case tar.TypeDir:
			if err = root.MkdirAll(name, 0o700); err != nil {
				return err
			}
		case tar.TypeReg:
			data, readErr := io.ReadAll(archive)
			if readErr != nil {
				return readErr
			}

			if err = root.WriteFile(name, data, 0o600); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if err = root.Symlink(h.Linkname, name); err != nil {
				return err
			}
		}
	}
}

// answer is what one claude run said, and what the harness reported.
type answer struct {
	text    string
	version string
	models  string
	stop    string
	turns   int
	cost    float64
}

// ask runs claude headless once. Every flag is documented at
// code.claude.com/docs/en/cli-reference:
//   - -p prints the answer and exits; --output-format stream-json with
//     --verbose gives the init message (the harness version) and the result
//     message (the answer, the models billed, the turns, the stop reason).
//   - --model and --effort set the model and effort; CLAUDE_CODE_EFFORT_LEVEL
//     would win over --effort (code.claude.com/docs/en/model-config#adjust-effort-level),
//     so the run drops it from the environment.
//   - --safe-mode loads no CLAUDE.md, skill, plugin, hook or MCP server of
//     the person running it, so both arms see only the text under test;
//     --disable-slash-commands drops the built-in skills too, and
//     --strict-mcp-config with no --mcp-config loads no MCP server.
//   - --append-system-prompt-file adds the arm's instruction text.
//   - --tools limits the built-in tools; --max-turns caps the turns;
//     --permission-prompts none denies whatever would prompt.
//   - --no-session-persistence keeps no transcript; --no-chrome opens no
//     browser; --debug-file holds the debug log, read only for an effort
//     cap and deleted with the scratch folder.
func ask(ctx context.Context, opts Options, scratch, workspace, prompt, file, text, tools string, maxTurns int) (answer, error) {
	debug := filepath.Join(scratch, debugLog)
	args := []string{
		"-p", prompt,
		"--output-format", "stream-json", "--verbose",
		"--model", opts.Model, "--effort", opts.Effort,
		"--safe-mode", "--disable-slash-commands", "--strict-mcp-config",
		"--tools", tools,
		"--max-turns", fmt.Sprint(maxTurns),
		"--permission-prompts", "none",
		"--no-session-persistence", "--no-chrome",
		"--debug-file", debug,
	}

	if text != "" {
		instructions := filepath.Join(scratch, "instructions.md")
		framed := fmt.Sprintf("Contents of %s (project instructions, checked into the codebase):\n\n%s", file, text)

		if err := os.WriteFile(instructions, []byte(framed), 0o600); err != nil {
			return answer{}, err
		}

		args = append(args, "--append-system-prompt-file", instructions)
	}

	var out, said bytes.Buffer

	cmd := exec.CommandContext(ctx, opts.Claude, args...)
	cmd.Dir = workspace
	cmd.Stdout = &out
	cmd.Stderr = &said
	cmd.Env = slices.DeleteFunc(os.Environ(), func(v string) bool { return strings.HasPrefix(v, "CLAUDE_CODE_EFFORT_LEVEL=") })

	runErr := cmd.Run()

	a, err := parse(out.Bytes())

	switch {
	case runErr != nil && err != nil:
		return answer{}, fmt.Errorf("%s: %w: %s", opts.Claude, runErr, firstLine(said.String()))
	case err != nil:
		return answer{}, err
	}

	capped, err := effortCap(scratch)

	switch {
	case err != nil:
		return answer{}, err
	case capped != "":
		return answer{}, fmt.Errorf("the debug log names an effort cap, so the effective effort is unknown: %s", capped)
	}

	return a, nil
}

// parse reads claude's stream-json output.
func parse(out []byte) (answer, error) {
	var (
		a      answer
		result bool
	)

	for line := range bytes.Lines(out) {
		var m struct {
			Type       string         `json:"type"`
			Subtype    string         `json:"subtype"`
			Version    string         `json:"claude_code_version"`
			Result     string         `json:"result"`
			IsError    bool           `json:"is_error"`
			APIError   any            `json:"api_error_status"`
			NumTurns   int            `json:"num_turns"`
			Cost       float64        `json:"total_cost_usd"`
			ModelUsage map[string]any `json:"modelUsage"`
		}

		if json.Unmarshal(line, &m) != nil {
			continue
		}

		switch {
		case m.Type == "system" && m.Subtype == "init":
			a.version = m.Version
		case m.Type == "result":
			result = true
			a.text, a.stop, a.turns, a.cost = m.Result, m.Subtype, m.NumTurns, m.Cost

			names := make([]string, 0, len(m.ModelUsage))
			for name := range m.ModelUsage {
				names = append(names, name)
			}

			slices.Sort(names)
			a.models = strings.Join(names, ",")

			// A turn cap ends the answer, and the trial counts as it stands;
			// an API error is the harness failing, not the model.
			if m.APIError != nil || m.IsError && m.Subtype == "success" {
				return answer{}, fmt.Errorf("the harness failed: %s", firstLine(m.Result))
			}
		}
	}

	switch {
	case !result:
		return answer{}, errors.New("claude wrote no result message")
	case a.version == "":
		return answer{}, errors.New("claude wrote no init message with its version")
	case a.models == "":
		return answer{}, errors.New("the result message bills no model")
	}

	return a, nil
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")

	return line
}

// effortCap returns the first debug-log line that names effort.
func effortCap(scratch string) (string, error) {
	root, err := os.OpenRoot(scratch)
	if err != nil {
		return "", err
	}

	data, err := root.ReadFile(debugLog)
	if errors.Is(err, fs.ErrNotExist) {
		return "", root.Close()
	}

	if err != nil {
		return "", errors.Join(err, root.Close())
	}

	for line := range strings.Lines(string(data)) {
		if effortMention.MatchString(line) {
			return strings.TrimSpace(line), root.Close()
		}
	}

	return "", root.Close()
}

// grade runs a check on an answer and returns whether it held, and the model
// that graded it when one did.
func grade(ctx context.Context, opts Options, scratch, workspace string, c Check, text string) (bool, string, error) {
	if c.Kind() == graderModel {
		return gradeByModel(ctx, opts, scratch, c.Rubric, text)
	}

	for _, pattern := range c.Match {
		if !regexp.MustCompile(pattern).MatchString(text) {
			return false, "", nil
		}
	}

	for _, pattern := range c.Refuse {
		if regexp.MustCompile(pattern).MatchString(text) {
			return false, "", nil
		}
	}

	if c.MaxWords > 0 && len(strings.Fields(text)) > c.MaxWords {
		return false, "", nil
	}

	if c.Command != "" {
		cmd := exec.CommandContext(ctx, "sh", "-c", c.Command)
		cmd.Dir = workspace

		var exit *exec.ExitError

		switch err := cmd.Run(); {
		case errors.As(err, &exit):
			return false, "", nil
		case err != nil:
			return false, "", err
		}
	}

	return true, "", nil
}

// gradeByModel asks the model whether the answer meets the rubric.
func gradeByModel(ctx context.Context, opts Options, scratch, rubric, text string) (bool, string, error) {
	folder, err := os.MkdirTemp(scratch, "grader-")
	if err != nil {
		return false, "", err
	}

	prompt := "You grade one answer against a rubric. Reply PASS or FAIL on the first line, then one sentence why.\n\n" +
		"Rubric:\n" + rubric + "\n\nAnswer:\n" + text

	a, err := ask(ctx, opts, folder, folder, prompt, "", "", "", 1)
	if err != nil {
		return false, "", fmt.Errorf("the grader: %w", err)
	}

	switch first := strings.ToUpper(strings.Trim(firstLine(a.text), " *.")); first {
	case "PASS":
		return true, a.models, nil
	case "FAIL":
		return false, a.models, nil
	default:
		return false, "", fmt.Errorf("the grader replied %q, not PASS or FAIL", first)
	}
}
