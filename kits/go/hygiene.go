package kit

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

// ReleaseAge is how old every module version a project requires directly, and
// every tool it pins, must be before kit audit accepts it. A compromised
// release is usually found and pulled within days. Seven days is zizmor's
// default for a Dependabot cooldown, and 44 of the 53 surveyed repositories
// that set one chose it (atlases/github-actions/recurring-checks.md).
const ReleaseAge = 7 * 24 * time.Hour

// Skip is a test that may skip, with the reason. Any other skip fails the
// go test step: a run that tested less is reported as a pass.
type Skip struct {
	// Test is a pattern over the test's name, such as ^TestOnline$, or
	// ^TestStore/postgres$ for a subtest.
	Test string `yaml:"test"`
	// Why is the reason, as one sentence.
	Why string `yaml:"why"`
}

// TestTimeout is how long each test binary of the unit lane may run, in place
// of the kit's two minutes, with the reason.
type TestTimeout struct {
	// Duration is a duration as Go writes one, such as 5m.
	Duration string `yaml:"duration"`
	// Why is the reason, as one sentence.
	Why string `yaml:"why"`
}

// Unreachable is a function deadcode reports that the project keeps, with the
// reason: one called through reflection, a linkname or cgo, which deadcode
// does not see.
type Unreachable struct {
	// Func is a pattern over the function's package path, a dot and its
	// name, as deadcode names it: example.com/app/plugin.Register.
	Func string `yaml:"func"`
	// Why is the reason, as one sentence.
	Why string `yaml:"why"`
}

// NewRelease is a release kit audit accepts before it is ReleaseAge old, such
// as the one that fixes a vulnerability: a module version, or a tool that
// tools/tools.tsv pins.
type NewRelease struct {
	// Module is the module's path. For a tool, it is the GitHub repository
	// that publishes the release, such as github.com/cli/cli.
	Module string `yaml:"module"`
	// Version is the exact version go.mod requires, or the tag tools.tsv
	// pins. The exception ends when the version changes.
	Version string `yaml:"version"`
	// Published is when the release was published, as kit audit prints it.
	// kit sync removes the exception once the release is ReleaseAge old.
	Published time.Time `yaml:"published"`
	// Why is the reason, as one sentence.
	Why string `yaml:"why"`
}

// AgedOut says whether the release r names is ReleaseAge old at now, so its
// exception has ended.
func (r NewRelease) AgedOut(now time.Time) bool {
	return now.Sub(r.Published) >= ReleaseAge
}

// Layout is where the project's packages live, and which of its slices may
// import each other.
type Layout struct {
	// Folders are the folders a package may sit in, relative to go.mod: `.`,
	// a folder, or `x/*` for any folder directly under x.
	Folders []string `yaml:"folders"`
	// Slices are folders, written the same way, whose packages import
	// another slice only through an edge. A package belongs to the slice
	// whose folder holds it.
	Slices []string `yaml:"slices"`
	// Edges are the imports one slice may make of another.
	Edges []Edge `yaml:"edges"`
}

// Edge lets the packages of one slice import those of another.
type Edge struct {
	// From is the folder of the slice that imports.
	From string `yaml:"from"`
	// To is the folder of the slice it imports.
	To string `yaml:"to"`
	// Why is the reason, as one sentence.
	Why string `yaml:"why"`
}

// Holds returns the folder a pattern of Folders or Slices gives the folder
// dir, relative to go.mod, and whether the pattern names it. With under, a
// folder below the named one counts too, as a slice holds its packages.
func Holds(pattern, dir string, under bool) (string, bool) {
	top, wild := strings.CutSuffix(pattern, "/*")
	if pattern == "*" {
		top, wild = ".", true
	}

	rest, inside := strings.CutPrefix(dir, top+"/")
	if top == "." {
		rest, inside = dir, dir != "."
	}

	switch {
	case !wild && dir == pattern:
		return dir, true
	case !wild && under && inside:
		return pattern, true
	case !wild || !inside:
		return "", false
	}

	first, deeper, _ := strings.Cut(rest, "/")
	if deeper != "" && !under {
		return "", false
	}

	return path.Join(top, first), true
}

// checkHygiene checks the keys of the test, dead code, release and layout
// rules: every exception has its reason, and every pattern narrows.
func (p *Project) checkHygiene() []error {
	var problems []error

	for i, s := range p.Skips {
		if err := narrowPattern(s.Test, "TestAnything", "TestOther/sub"); err != nil {
			problems = append(problems, fmt.Errorf("skips %d: test %w", i+1, err))
		}

		if !sentence(s.Why) {
			problems = append(problems, fmt.Errorf("skips %d: why must be a sentence that ends with a period", i+1))
		}
	}

	for i, u := range p.Unreachable {
		if err := narrowPattern(u.Func, "example.com/a.F", "example.com/b/c.T.M"); err != nil {
			problems = append(problems, fmt.Errorf("unreachable %d: func %w", i+1, err))
		}

		if !sentence(u.Why) {
			problems = append(problems, fmt.Errorf("unreachable %d: why must be a sentence that ends with a period", i+1))
		}
	}

	for i, r := range p.NewReleases {
		switch {
		case !importPath.MatchString(r.Module):
			problems = append(problems, fmt.Errorf("new-releases %d: %q is not a module path", i+1, r.Module))
		case !strings.ContainsAny(r.Version, "0123456789") || strings.ContainsFunc(r.Version, unicode.IsSpace):
			problems = append(problems, fmt.Errorf("new-releases %d: version %q is not a release: write the version go.mod requires, or the tag tools/tools.tsv pins",
				i+1, r.Version))
		case r.Published.IsZero():
			problems = append(problems, fmt.Errorf("new-releases %d: published is missing: write the time kit audit prints for the release", i+1))
		case !sentence(r.Why):
			problems = append(problems, fmt.Errorf("new-releases %d: why must be a sentence that ends with a period", i+1))
		}
	}

	if t := p.TestTimeout; t != nil {
		if d, err := time.ParseDuration(t.Duration); err != nil || d <= 0 {
			problems = append(problems, fmt.Errorf("test-timeout: duration %q is not a duration above zero, such as 5m", t.Duration))
		}

		if !sentence(t.Why) {
			problems = append(problems, errors.New("test-timeout: why must be a sentence that ends with a period"))
		}
	}

	if p.Layout != nil {
		problems = append(problems, p.Layout.check()...)
	}

	return problems
}

// narrowPattern checks that a pattern compiles and leaves out one of the samples.
func narrowPattern(pattern string, samples ...string) error {
	if _, err := regexp.Compile(pattern); err != nil {
		return err
	}

	if !narrows(pattern, samples...) {
		return fmt.Errorf("%q matches everything; name what the exception is for", pattern)
	}

	return nil
}

// folder is a folder pattern: `.`, `*`, or slash-separated names with `/*`
// at most at the end.
var folder = regexp.MustCompile(`^(\.|\*|[^*/.][^*/]*(/[^*/]+)*(/\*)?)$`)

func (l *Layout) check() []error {
	var problems []error

	if len(l.Folders) == 0 {
		problems = append(problems, errors.New("layout: folders is required: list the folders the packages sit in"))
	}

	for key, patterns := range map[string][]string{"folders": l.Folders, "slices": l.Slices} {
		for i, pattern := range patterns {
			trimmed := strings.TrimSuffix(pattern, "/*")

			switch {
			case !folder.MatchString(pattern) || pattern != "*" && path.Clean(trimmed) != trimmed:
				problems = append(problems, fmt.Errorf("layout: %s: %q is not a folder relative to go.mod, such as internal/store or cmd/*", key, pattern))
			case slices.Index(patterns, pattern) < i:
				problems = append(problems, fmt.Errorf("layout: %s: %q is listed twice", key, pattern))
			}
		}
	}

	for i, e := range l.Edges {
		for _, end := range []string{e.From, e.To} {
			if !slices.ContainsFunc(l.Slices, func(pattern string) bool {
				root, ok := Holds(pattern, end, false)

				return ok && root == end
			}) {
				problems = append(problems, fmt.Errorf("layout: edges %d: %q is not a slice: name a folder that slices lists", i+1, end))
			}
		}

		switch {
		case e.From == e.To:
			problems = append(problems, fmt.Errorf("layout: edges %d: a slice imports itself freely", i+1))
		case !sentence(e.Why):
			problems = append(problems, fmt.Errorf("layout: edges %d: why must be a sentence that ends with a period", i+1))
		case slices.IndexFunc(l.Edges, func(other Edge) bool { return other.From == e.From && other.To == e.To }) < i:
			problems = append(problems, fmt.Errorf("layout: edges %d: %s to %s is listed twice", i+1, e.From, e.To))
		}
	}

	return problems
}
