package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

// testZone is the local time zone the tests run in: 12:45 or 13:45 ahead of
// UTC, so a test that reads local time as UTC, or as whole hours, fails on
// every machine and not only on one abroad.
const testZone = "Pacific/Chatham"

// testTimeout bounds each test binary, unless the project names another
// duration under test-timeout. Without it go test waits its default 10
// minutes for a test that hangs (`go help testflag`), and then prints a
// goroutine dump in place of the failure.
const testTimeout = "2m"

// tests runs the tests in testZone with the race detector, then every
// benchmark once, so a benchmark that no longer runs fails too. It fails a
// package whose tests did not run: one with test files in which no test,
// example, fuzz target or benchmark ran, and one whose TestMain returned
// before m.Run, which the test binary reports with the exit code 0 only m.Run
// sets (go1.27.5, src/cmd/go/internal/load/test.go:884), so go test says ok.
// It fails a test that skipped, unless the project lists it under skips with
// the reason: a run that tested less is still reported as a pass.
//
// Fuzz targets run with their seed corpus here, as go test runs them. New
// inputs come from a scheduled lane: -fuzz takes one target of one package
// per run and runs until -fuzztime ends, and kit check gives the same answer
// every run.
func (c *checker) tests(ctx context.Context) error {
	project, err := c.project()
	if err != nil {
		return err
	}

	skips, err := skipPatterns(project.Skips)
	if err != nil {
		return err
	}

	timeout := "-timeout=" + testTimeout
	if project.TestTimeout != nil {
		timeout = "-timeout=" + project.TestTimeout.Duration
	}

	env := "env TZ=" + testZone
	stdout, stderr, err := execute(ctx, c.module, "", nil, "go", "test", "-json", "-race", "-count=1", "-shuffle=on", timeout, "-exec", env, "./...")
	unit := readTests(stdout, skips)

	var problems []error
	if err != nil {
		problems = append(problems, failure(unit.text, stderr, err))
	}

	stdout, stderr, err = execute(ctx, c.module, "", nil, "go", "test", "-json", "-run=^$", "-bench=.", "-benchtime=1x", "-count=1", timeout, "-exec", env, "./...")
	bench := readTests(stdout, skips)

	if err != nil {
		problems = append(problems, failure(bench.text, stderr, err))
	}

	for _, pkg := range unit.passed {
		switch {
		case unit.ran[pkg] || bench.ran[pkg]:
		case unit.none[pkg]:
			problems = append(problems, fmt.Errorf("%s: no test ran, and the package has test files: write a test of the package, or delete the files", pkg))
		default:
			problems = append(problems, fmt.Errorf("%s: its TestMain returned before m.Run, so its tests did not run: call m.Run on every path through TestMain", pkg))
		}
	}

	for _, test := range slices.Concat(unit.skipped, bench.skipped) {
		problems = append(problems, fmt.Errorf("%s\nThe test skipped, so it tested nothing and the run still passed: make it run, or list it under skips in %s with the reason", test, kit.ProjectFile))
	}

	return errors.Join(problems...)
}

// skipPatterns returns the patterns of the tests the project lets skip.
func skipPatterns(skips []kit.Skip) ([]*regexp.Regexp, error) {
	patterns := make([]*regexp.Regexp, 0, len(skips))

	for _, s := range skips {
		re, err := regexp.Compile(s.Test)
		if err != nil {
			return nil, fmt.Errorf("%s: skips: %w", kit.ProjectFile, err)
		}

		patterns = append(patterns, re)
	}

	return patterns, nil
}

// project reads the project's Go section, checked as kit sync checks it.
func (c *checker) project() (*kit.Project, error) {
	root, err := os.OpenRoot(c.module)
	if err != nil {
		return nil, fmt.Errorf("open the project folder: %w", err)
	}

	project, _, _, err := render(root)
	if err = errors.Join(err, root.Close()); err != nil {
		return nil, err
	}

	return project, nil
}

// testEvent is a line of go test -json: a test event (`go doc test2json`), or
// a build event, which names its package in ImportPath (`go help buildjson`).
type testEvent struct {
	Action  string `json:"Action"`
	Package string `json:"Package"`
	Test    string `json:"Test"`
	Output  string `json:"Output"`
}

// noTestsToRun is the line m.Run prints when it finds no test to run
// (go1.27.5, src/testing/testing.go:2607). go test looks for the same line
// (src/cmd/go/internal/test/test.go:1395).
const noTestsToRun = "testing: warning: no tests to run\n"

// testRun is what the events of one go test -json say.
type testRun struct {
	// text is what plain go test prints: the output of a test that failed or
	// never ended, everything a package that failed printed, the last line of
	// every other package, and the build's output.
	text string
	// passed are the packages that passed.
	passed []string
	// ran are the packages in which a test, example, fuzz target or
	// benchmark ran, and none those whose m.Run said it found none.
	ran, none map[string]bool
	// skipped are the tests that skipped and the project does not let skip,
	// each after its package and with what it printed.
	skipped []string
}

// readTests reads the events of go test -json. A test package that go test
// skips has no test files; a test that skips is reported unless a pattern of
// skips matches its name.
func readTests(stream string, skips []*regexp.Regexp) testRun {
	type key struct{ pkg, test string }

	var (
		events []testEvent
		shown  = map[key]bool{}
		ended  = map[key]bool{}
		last   = map[string]int{}
		run    = testRun{ran: map[string]bool{}, none: map[string]bool{}}
		said   = map[key]string{}
	)

	for line := range strings.Lines(stream) {
		var e testEvent
		if json.Unmarshal([]byte(line), &e) != nil {
			e = testEvent{Action: "output", Output: line}
		}

		allowed := slices.ContainsFunc(skips, func(re *regexp.Regexp) bool { return re.MatchString(e.Test) })

		switch {
		case e.Action == "run":
			run.ran[e.Package] = true
		case e.Output == noTestsToRun:
			run.none[e.Package] = true
		case e.Action == "fail":
			shown[key{e.Package, e.Test}] = true
		case e.Action == "skip" && e.Test != "" && !allowed:
			run.skipped = append(run.skipped, e.Package+" "+e.Test+":\n"+indent(said[key{e.Package, e.Test}]))
		case e.Action == "pass" && e.Test == "":
			run.passed = append(run.passed, e.Package)
		}

		if e.Action == "pass" || e.Action == "fail" || e.Action == "skip" {
			ended[key{e.Package, e.Test}] = true
		}

		if e.Test == "" && e.Output != "" {
			last[e.Package] = len(events)
		}

		if e.Test != "" {
			said[key{e.Package, e.Test}] += e.Output
		}

		events = append(events, e)
	}

	var text strings.Builder

	for i, e := range events {
		k := key{e.Package, e.Test}
		// A test that never ended was running when the binary stopped: its
		// output holds the panic of a timeout, which ends no test.
		if e.Package == "" || shown[k] || e.Test != "" && !ended[k] || e.Test == "" && last[e.Package] == i {
			text.WriteString(e.Output)
		}
	}

	run.text = text.String()

	return run
}
