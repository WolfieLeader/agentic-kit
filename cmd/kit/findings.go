package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

// findingClass is a kind of mistake a review finds. A commit that fixes one
// names its class in a Finding: trailer, so a count shows which kind repeats,
// and a kind that repeats gets a check that stops it.
type findingClass struct {
	name, meaning string
}

// findingClasses is the closed list every project shares. A project adds its
// own under findings: in agentic-kit.yaml.
var findingClasses = []findingClass{
	{"check-bypass", "A change got past a check by turning it off, not by fixing the cause."},
	{"check-false-positive", "A check flagged correct code."},
	{"check-misses-shape", "A check missed a form of what it targets: an alias, a wrapper, another syntax."},
	{"check-not-run", "A check that should have run did not, or passed on empty input."},
	{"check-too-loose", "A check's threshold or scope let a real defect through."},
	{"check-weakened", "A check was loosened or removed without a reason."},
	{"test-gap", "A behavior had no test that fails when it breaks."},
	{"weak-test", "A test passes when the code is wrong."},
	{"flaky-test", "A test passes or fails without a change to the code."},
	{"test-leak", "A test leaves state, files, processes or time behind."},
	{"record-contradiction", "Docs, comments or instructions disagree with the code or with each other."},
	{"record-gap", "A decision, limit or behavior the code depends on is written nowhere."},
	{"unsourced-claim", "A stated fact has no source, or a wrong one."},
	{"silent-failure", "An error is swallowed or reported as success."},
	{"failure-misclassified", "An error is reported as the wrong kind: status, retryable, the caller's fault or the system's."},
	{"misleading-message", "A message names the wrong cause or the wrong fix."},
	{"race", "Two actors interleave into a wrong result."},
	{"lock-misuse", "A lock is too weak, too strong, or taken in an order that can deadlock."},
	{"resource-leak", "A connection, file, goroutine or timer is not released."},
	{"network-call-in-transaction", "A call to another system runs inside a database transaction."},
	{"unsafe-retry", "A retry repeats a side effect, or retries what cannot succeed."},
	{"contract-mismatch", "Two sides disagree on a type, schema, status or protocol."},
	{"time-zone", "Local time is read as UTC, or a wall-clock time is converted wrongly."},
	{"unbounded-deadline", "A call to another system has no deadline."},
	{"unbounded-input", "Input has no limit on its size, count or rate."},
	{"unbounded-scan", "A query, loop or read has no limit on how much it reads."},
	{"round-trips", "Several calls to another system where one would do."},
	{"access-control", "A caller reaches data or an action it may not."},
	{"input-trust", "Untrusted input reaches a query, a path, a command or markup without validation."},
	{"sensitive-value-leak", "A secret or personal value reaches a log, an error, a URL or a response."},
	{"version-pin", "A dependency, tool or action is not pinned, or is pinned to a ref that moves."},
	{"approval-bypass", "An action that needs a person's approval ran without it."},
	{"dead-code", "Code that nothing uses."},
	{"duplicate-helper", "A second copy of logic that already exists."},
	{"readability", "Code a reader cannot follow on first read."},
	{"naming", "A name that says something other than what the thing is."},
	{"simplicity", "A design more complex than the job needs."},
	{"requirement-gap", "The change does not do what was asked."},
	{"missing-proof", "Work called done without the test, run or output that shows it."},
	{"abandoned-work", "Work left half done."},
	{"a11y", "Content or a control that a keyboard, a screen reader or zoom cannot use."},
	{"layout-overflow", "Content cut off or overflowing at a supported screen size."},
	{"ux-copy", "Text a user reads that is wrong, unclear or claims too much."},
}

var (
	findingTrailer = regexp.MustCompile(`(?i)^finding:\s*(.*)$`)
	trailerLine    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*:`)
)

// kebabCase is a finding class name: lowercase words joined by hyphens.
var kebabCase = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// validateFindings checks the Finding: trailers of a commit message: each
// sits in the last paragraph, which holds trailers alone, so git reads it as
// one, and names a class from the list.
func validateFindings(text string, classes []string) []error {
	paragraphs := strings.Split(text, "\n\n")
	last := len(paragraphs) - 1

	var problems []error

	for i, paragraph := range paragraphs {
		lines := strings.Split(strings.TrimSpace(paragraph), "\n")
		if !slices.ContainsFunc(lines, findingTrailer.MatchString) {
			continue
		}

		if i != last || i == 0 {
			problems = append(problems, errors.New("a Finding: trailer goes in the last paragraph of the message, after the body"))

			continue
		}

		if !slices.ContainsFunc(lines, func(line string) bool { return !trailerLine.MatchString(line) }) {
			problems = append(problems, findingValues(lines, classes)...)

			continue
		}

		problems = append(problems, errors.New("the last paragraph holds a Finding: trailer, so each of its lines must be a trailer (Key: value)"))
	}

	return problems
}

func findingValues(lines, classes []string) []error {
	var problems []error

	for _, line := range lines {
		if m := findingTrailer.FindStringSubmatch(line); len(m) == 2 && !slices.Contains(classes, strings.TrimSpace(m[1])) {
			problems = append(problems, fmt.Errorf("%q is not a finding class: kit findings -classes lists them, and agentic-kit.yaml can add one under findings:",
				strings.TrimSpace(m[1])))
		}
	}

	return problems
}

// projectFindingClasses returns the shared classes and the ones the project
// file in dir adds, with their meanings.
func projectFindingClasses(dir string) ([]findingClass, error) {
	classes := slices.Clone(findingClasses)

	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open the project folder: %w", err)
	}

	data, err := root.ReadFile(kit.ProjectFile)
	if closeErr := root.Close(); err == nil {
		err = closeErr
	}

	if errors.Is(err, os.ErrNotExist) {
		return classes, nil
	}

	if err != nil {
		return nil, fmt.Errorf("read %s: %w", kit.ProjectFile, err)
	}

	var file struct {
		Findings map[string]string `yaml:"findings"`
	}

	if err = yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%s: findings: %w", kit.ProjectFile, err)
	}

	for _, name := range slices.Sorted(maps.Keys(file.Findings)) {
		if !kebabCase.MatchString(name) || slices.ContainsFunc(classes, func(c findingClass) bool { return c.name == name }) {
			return nil, fmt.Errorf("%s: findings: %q must be a new class in kebab-case", kit.ProjectFile, name)
		}

		classes = append(classes, findingClass{name, file.Findings[name]})
	}

	return classes, nil
}

func classNames(classes []findingClass) []string {
	names := make([]string, len(classes))
	for i, c := range classes {
		names[i] = c.name
	}

	return names
}

// findingCounts prints how often each class was named in the history of
// HEAD, most often first, and marks a class named more than once: a check
// should stop it. With listClasses, it prints the list instead.
func findingCounts(ctx context.Context, dir string, listClasses bool, out io.Writer) error {
	classes, err := projectFindingClasses(dir)
	if err != nil {
		return err
	}

	if listClasses {
		for _, c := range classes {
			if _, err = fmt.Fprintf(out, "%-28s %s\n", c.name, c.meaning); err != nil {
				return err
			}
		}

		return nil
	}

	log, err := output(ctx, dir, "git", "log", "--format=%(trailers:key=Finding,valueonly,separator=%x0A)", "HEAD")
	if err != nil {
		return fmt.Errorf("read the history: %w", err)
	}

	counts := map[string]int{}

	for line := range strings.Lines(log) {
		if name := strings.TrimSpace(line); name != "" {
			counts[name]++
		}
	}

	names := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})

	for _, name := range names {
		note := ""
		if counts[name] > 1 {
			note = "  repeated: add or extend a check that stops it"
		}

		if _, err = fmt.Fprintf(out, "%5d  %s%s\n", counts[name], name, note); err != nil {
			return err
		}
	}

	return nil
}
