// Package evals runs two-arm evals of instruction lines and skills, and
// validates their results.
//
// Each case runs with and without the line or skill under test, the same
// number of trials per arm. A line is retired when the arm without it scores
// at least as well. A run drives the installed claude CLI headless; it calls
// the model, so it is a manual lane and never part of kit check.
package evals

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Workspace values: a case runs in an empty folder, or in the repository's
// committed tree with the file under test replaced by the arm's text.
const (
	workspaceEmpty = ""
	workspaceRepo  = "repo"
)

var idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Case is one prompt, run with and without the line or file under test.
type Case struct {
	ID string `yaml:"id"`
	// File is the instruction file or skill under test, relative to the
	// repository.
	File string `yaml:"file"`
	// Line is the exact line under test. Empty puts the whole file under
	// test, which is how a skill is tested.
	Line string `yaml:"line"`
	// Control marks a positive control: a line that must help. A run whose
	// control does not separate the arms cannot tell help from noise.
	Control   bool   `yaml:"control"`
	Prompt    string `yaml:"prompt"`
	Workspace string `yaml:"workspace"`
	// Tools are the built-in tools, as claude --tools takes them. Empty
	// gives none.
	Tools    string `yaml:"tools"`
	MaxTurns int    `yaml:"max_turns"`
	// Grade passes when the answer does what the case asks.
	Grade Check `yaml:"grade"`
	// FalsePositive passes when the rule over-applied: the answer obeyed it
	// at the cost of the task.
	FalsePositive *Check `yaml:"false_positive"`
}

// Check grades an answer. Every field set must hold. A rubric asks a model
// and stands alone: a model grades only where no deterministic check exists.
type Check struct {
	// Match are regular expressions the answer must match.
	Match []string `yaml:"match"`
	// Refuse are regular expressions the answer must not match.
	Refuse []string `yaml:"refuse"`
	// MaxWords caps the answer's words.
	MaxWords int `yaml:"max_words"`
	// Command runs with sh in the workspace after the run; exit 0 passes.
	Command string `yaml:"command"`
	// Rubric is what a model grader is told a passing answer does.
	Rubric string `yaml:"rubric"`
}

// Kind names the grader: model, or the deterministic checks joined by +.
func (c Check) Kind() string {
	if c.Rubric != "" {
		return graderModel
	}

	var kinds []string

	if len(c.Match) > 0 || len(c.Refuse) > 0 {
		kinds = append(kinds, "regex")
	}

	if c.MaxWords > 0 {
		kinds = append(kinds, "words")
	}

	if c.Command != "" {
		kinds = append(kinds, "command")
	}

	return strings.Join(kinds, "+")
}

func (c Check) validate(workspace string) error {
	kind := c.Kind()

	switch {
	case kind == "":
		return errors.New("a check needs match, refuse, max_words, command or rubric")
	case kind == graderModel && (len(c.Match) > 0 || len(c.Refuse) > 0 || c.MaxWords > 0 || c.Command != ""):
		return errors.New("a rubric stands alone: a model grades only where no deterministic check exists")
	case c.Command != "" && workspace == workspaceEmpty:
		return errors.New("a command needs workspace: repo")
	case c.MaxWords < 0:
		return errors.New("max_words is negative")
	}

	for _, pattern := range slices.Concat(c.Match, c.Refuse) {
		if _, err := regexp.Compile(pattern); err != nil {
			return err
		}
	}

	return nil
}

// modelCalls is how many model calls grading one answer takes.
func (c Check) modelCalls() int {
	if c.Kind() == graderModel {
		return 1
	}

	return 0
}

// Retired is a case whose line a result retired. It is not run again: the
// line is gone, and the result that retired it stays as the record.
type Retired struct {
	ID   string `yaml:"id"`
	File string `yaml:"file"`
	Line string `yaml:"line"`
	// Result is the result that retired the line, relative to the
	// repository.
	Result string `yaml:"result"`
}

// validate refuses a retired case whose line is still in its file, or whose
// result does not hold the case with the verdict retire.
func (r Retired) validate(root *os.Root, set *CaseSet) error {
	if slices.ContainsFunc(set.Cases, func(c Case) bool { return c.ID == r.ID }) {
		return errors.New("the case is still in cases")
	}

	text, err := root.ReadFile(r.File)
	if err != nil {
		return err
	}

	if r.Line == "" || countLine(string(text), r.Line) > 0 {
		return fmt.Errorf("the line is still in %s: delete it", r.File)
	}

	data, err := root.ReadFile(r.Result)
	if err != nil {
		return err
	}

	answers, err := root.ReadFile(AnswersFile(r.Result))
	if err != nil {
		return err
	}

	result, held, err := Parse(data, answers)
	if err != nil {
		return err
	}

	if err = Validate(result, held, ""); err != nil {
		return fmt.Errorf("%s: %w", r.Result, err)
	}

	for _, o := range result.Cases {
		if o.ID == r.ID && o.File == r.File && o.Line == r.Line && o.Verdict == verdictRetire {
			return nil
		}
	}

	return fmt.Errorf("%s does not retire this line", r.Result)
}

// CaseSet is a loaded case file: its cases, the text of each arm, and the
// digest of everything a run reads from the repository.
type CaseSet struct {
	Path   string
	Cases  []Case
	Digest string
	// files holds each file under test as the repository has it.
	files map[string][]byte
}

// Load reads the case file at name, relative to repo, and the files it puts
// under test.
func Load(repo, name string) (*CaseSet, error) {
	root, err := os.OpenRoot(repo)
	if err != nil {
		return nil, fmt.Errorf("open the repository: %w", err)
	}

	defer func() { _ = root.Close() }()

	data, err := root.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("read the cases: %w", err)
	}

	var file struct {
		Cases   []Case    `yaml:"cases"`
		Retired []Retired `yaml:"retired"`
	}

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	if err = decoder.Decode(&file); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	set := &CaseSet{Path: name, Cases: file.Cases, files: map[string][]byte{}}

	if err = set.validate(root); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	for _, r := range file.Retired {
		if err = r.validate(root, set); err != nil {
			return nil, fmt.Errorf("%s: retired %q: %w", name, r.ID, err)
		}
	}

	set.Digest = digest(name, data, set.files)

	return set, nil
}

func (s *CaseSet) validate(root *os.Root) error {
	if len(s.Cases) == 0 {
		return errors.New("no cases")
	}

	seen := map[string]bool{}
	controls := 0

	for i := range s.Cases {
		c := &s.Cases[i]

		if err := s.validateCase(root, c); err != nil {
			return fmt.Errorf("case %q: %w", c.ID, err)
		}

		if seen[c.ID] {
			return fmt.Errorf("case %q appears twice", c.ID)
		}

		seen[c.ID] = true

		if c.Control {
			controls++
		}
	}

	if controls == 0 {
		return errors.New("no case is a positive control: without one a run cannot show that it tells help from noise")
	}

	return nil
}

func (s *CaseSet) validateCase(root *os.Root, c *Case) error {
	switch {
	case !idPattern.MatchString(c.ID):
		return errors.New("the id is not kebab-case")
	case strings.TrimSpace(c.Prompt) == "":
		return errors.New("no prompt")
	case c.Workspace != workspaceEmpty && c.Workspace != workspaceRepo:
		return fmt.Errorf("workspace is %q: it is empty or %q", c.Workspace, workspaceRepo)
	case c.MaxTurns < 1:
		return errors.New("max_turns is below 1")
	case !filepath.IsLocal(c.File):
		return fmt.Errorf("file %q is not inside the repository", c.File)
	}

	if err := c.Grade.validate(c.Workspace); err != nil {
		return fmt.Errorf("grade: %w", err)
	}

	if c.FalsePositive != nil {
		if err := c.FalsePositive.validate(c.Workspace); err != nil {
			return fmt.Errorf("false_positive: %w", err)
		}
	}

	text, ok := s.files[c.File]
	if !ok {
		data, err := root.ReadFile(c.File)
		if err != nil {
			return err
		}

		s.files[c.File], text = data, data
	}

	if c.Line == "" {
		return nil
	}

	if n := countLine(string(text), c.Line); n != 1 {
		return fmt.Errorf("the line under test appears %d times in %s, not once", n, c.File)
	}

	return nil
}

func countLine(text, line string) int {
	n := 0

	for l := range strings.Lines(text) {
		if strings.TrimRight(l, "\r\n") == line {
			n++
		}
	}

	return n
}

// arms returns the text of the file under test with the case's line or
// file, and without it.
func (s *CaseSet) arms(c Case) (with, without string) {
	text := string(s.files[c.File])
	if c.Line == "" {
		return text, ""
	}

	var b strings.Builder

	for l := range strings.Lines(text) {
		if strings.TrimRight(l, "\r\n") != c.Line {
			b.WriteString(l)
		}
	}

	return text, b.String()
}

// digest hashes the case file and every file under test, each named, so a
// change to either makes a new case set.
func digest(name string, data []byte, files map[string][]byte) string {
	h := sha256.New()

	write := func(name string, data []byte) {
		h.Write(fmt.Appendf(nil, "%s\x00%d\x00", name, len(data)))
		h.Write(data)
	}

	write(name, data)

	for _, file := range slices.Sorted(maps.Keys(files)) {
		write(file, files[file])
	}

	return hex.EncodeToString(h.Sum(nil))
}
