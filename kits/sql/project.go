package sql

import (
	"cmp"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Finding is one thing a check reports in a file of the repository.
type Finding struct {
	// File is the file's path, relative to the top of the repository, with
	// forward slashes.
	File    string
	Line    int
	Rule    string
	Message string
}

func (f Finding) String() string {
	if f.Line == 0 {
		return fmt.Sprintf("%s: %s: %s", f.File, f.Rule, f.Message)
	}

	return fmt.Sprintf("%s:%d: %s: %s", f.File, f.Line, f.Rule, f.Message)
}

// Sort orders findings by file, line and rule, so that every run prints them
// in the same order.
func Sort(findings []Finding) {
	slices.SortFunc(findings, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Rule, b.Rule), cmp.Compare(a.Message, b.Message))
	})
}

// Project is the sql section of a project's agentic-kit.yaml.
type Project struct {
	// Postgres is the oldest PostgreSQL major the project runs on: 18, the
	// default, or 19. squawk lints for it, so a rule that advises a 19-only
	// command fires only for a project that declares 19.
	Postgres int `yaml:"postgres"`
	// Drizzle names the folders drizzle-kit writes migrations to, and for
	// each the folder of the goose files the kit derives from them.
	Drizzle []Drizzle `yaml:"drizzle"`
	// Exceptions are the findings the project accepts, each with its reason.
	Exceptions []Exception `yaml:"exceptions"`
}

// Drizzle pairs drizzle-kit's output folder with the goose folder derived
// from it. Both are relative to the top of the repository.
type Drizzle struct {
	Out   string `yaml:"out"`
	Goose string `yaml:"goose"`
}

// Exception lifts one rule in the files a pattern matches. It never lifts a
// rule everywhere: a project that needs that has a reason the kit should
// hear, and the rule's decision is where it goes.
type Exception struct {
	// Rule is a squawk rule (ban-drop-column) or one of the kit's own
	// (drizzle-bigint).
	Rule string `yaml:"rule"`
	// Path is a pattern over the file's path, relative to the top of the
	// repository.
	Path string `yaml:"path"`
	// Why is the reason, as one sentence.
	Why string `yaml:"why"`

	path *regexp.Regexp
}

// The PostgreSQL releases a project may name: the kit targets 18 and newer.
const oldestPostgres = 18

// ParseProject reads the sql section of agentic-kit.yaml, which may be
// missing or empty, and checks it against the kit.
func (k *Kit) ParseProject(data []byte, file string) (*Project, error) {
	var top struct {
		SQL   *Project       `yaml:"sql"`
		Other map[string]any `yaml:",inline"`
	}

	if err := decodeOne(data, file, &top); err != nil {
		return nil, err
	}

	p := cmp.Or(top.SQL, &Project{})

	var problems []error

	if p.Postgres != 0 && (p.Postgres < oldestPostgres || p.Postgres > k.Postgres) {
		problems = append(problems, fmt.Errorf("sql.postgres is %d: the kit lints for PostgreSQL %d to %d, the releases squawk %s knows from 18 on", p.Postgres, oldestPostgres, k.Postgres, k.Squawk))
	}

	problems = append(problems, p.checkDrizzle()...)

	for i := range p.Exceptions {
		if err := k.checkException(p.Exceptions, i); err != nil {
			problems = append(problems, fmt.Errorf("sql exception %d: %w", i+1, err))
		}
	}

	if err := errors.Join(problems...); err != nil {
		return nil, fmt.Errorf("%s:\n%w", file, err)
	}

	p.Postgres = cmp.Or(p.Postgres, oldestPostgres)

	return p, nil
}

func (p *Project) checkDrizzle() []error {
	var problems []error

	for i, d := range p.Drizzle {
		for _, dir := range []string{d.Out, d.Goose} {
			if dir == "" || path.IsAbs(dir) || path.Clean(dir) != dir || dir == "." || strings.HasPrefix(dir, "../") {
				problems = append(problems, fmt.Errorf("sql.drizzle %d: out and goose are folders under the top of the repository, written clean and relative, such as db/drizzle and db/migrations; got %q", i+1, dir))
			}
		}

		if !slices.Contains(strings.Split(d.Goose, "/"), "migrations") {
			problems = append(problems, fmt.Errorf("sql.drizzle %d: kit check finds goose migrations under a folder named migrations, and %q is under none: name the goose folder migrations, or put it under one", i+1, d.Goose))
		}

		if d.Out == d.Goose {
			problems = append(problems, fmt.Errorf("sql.drizzle %d: goose names drizzle-kit's own folder: the derived files go to a folder of their own", i+1))
		}

		if slices.ContainsFunc(p.Drizzle[:i], func(o Drizzle) bool { return o.Out == d.Out || o.Goose == d.Goose }) {
			problems = append(problems, fmt.Errorf("sql.drizzle %d: an entry before it names the same folder", i+1))
		}
	}

	return problems
}

func (k *Kit) checkException(all []Exception, i int) error {
	e := &all[i]

	var err error

	e.path, err = regexp.Compile(e.Path)

	switch {
	case !k.On(e.Rule):
		return fmt.Errorf("%q is no rule the SQL kit has on, so there is nothing to lift", e.Rule)
	case e.Path == "":
		return errors.New("path is missing: an exception lifts a rule in the files a pattern names, never everywhere")
	case err != nil:
		return fmt.Errorf("path: %w", err)
	case e.path.MatchString(""):
		return fmt.Errorf("path %q matches every file: name the files the exception is for", e.Path)
	case !sentence(e.Why):
		return errors.New("why must say, in a sentence, why the rule does not hold there")
	case slices.ContainsFunc(all[:i], func(o Exception) bool { return o.Rule == e.Rule && o.Path == e.Path }):
		return errors.New("an exception before it lifts the same")
	}

	return nil
}

// Lift drops the findings the project's exceptions lift, and returns the
// rest with an error for each exception that lifted nothing: one left behind
// after its finding was fixed would lift the next one unseen. Only the
// exceptions for the rules given are judged, since a step sees only its own.
func (p *Project) Lift(findings []Finding, rules []string) ([]Finding, []error) {
	used := make([]bool, len(p.Exceptions))

	findings = slices.DeleteFunc(findings, func(f Finding) bool {
		lifted := false

		for i, e := range p.Exceptions {
			if e.Rule == f.Rule && e.path.MatchString(f.File) {
				used[i], lifted = true, true
			}
		}

		return lifted
	})

	var unused []error

	for i, e := range p.Exceptions {
		if !used[i] && slices.Contains(rules, e.Rule) {
			unused = append(unused, fmt.Errorf("sql exception %d lifts nothing: no %s finding in a file that matches %q. Remove it", i+1, e.Rule, e.Path))
		}
	}

	return findings, unused
}

// Strings prints findings one a line.
func Strings(findings []Finding) string {
	Sort(findings)

	lines := make([]string, 0, len(findings))
	for _, f := range findings {
		lines = append(lines, f.String())
	}

	return strings.Join(lines, "\n")
}
