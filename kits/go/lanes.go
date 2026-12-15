package kit

import (
	"go/build/constraint"
	"path"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// laneTags are the build tags of the test lanes beside the unit lane. kit-vet's
// testclock leaves a file of these lanes alone by its tag or by its name, so
// the two have to agree.
func laneTags() []string { return []string{"integration", "e2e"} }

// lanes checks that a test file behind a lane's tag is named for the lane,
// that a file named for a lane is behind its tag, and that its build line is
// false when no lane's tag is set: a line such as `integration || linux`
// also builds the file in the unit lane, where it runs without its services.
func lanes(r *step.Repo, packages []goPackage) ([]string, error) {
	var found []string

	for _, p := range packages {
		for _, name := range slices.Concat(p.testFiles(), p.IgnoredGoFiles) {
			if !strings.HasSuffix(name, "_test.go") {
				continue
			}

			rel := path.Join(p.Dir, name)

			source, err := r.ReadModule(rel)
			if err != nil {
				return nil, err
			}

			exprs := readHeader(rel, source).constraints
			tagged := slices.ContainsFunc(exprs, func(expr constraint.Expr) bool { return namesAny(expr, laneTags()) })
			named := strings.HasSuffix(name, "_integration_test.go") || strings.HasSuffix(name, "_e2e_test.go")

			switch {
			case tagged && !named:
				found = append(found, rel+": it is behind the integration or e2e tag: name it *_integration_test.go or *_e2e_test.go, as testclock reads its lane from either")
			case named && !tagged:
				found = append(found, rel+": it is named for the integration or e2e lane and has no //go:build line with that tag, so the unit lane builds it: add //go:build integration or //go:build e2e")
			case tagged && unitBuilds(exprs):
				found = append(found, rel+": its build line is true with neither integration nor e2e set, so the unit lane builds it too: write //go:build integration or //go:build e2e, alone or joined with &&")
			}
		}
	}

	return found, nil
}

// namesAny reports whether a build constraint names one of the tags.
func namesAny(expr constraint.Expr, tags []string) bool {
	found := false

	visitTags(expr, func(tag string) { found = found || slices.Contains(tags, tag) })

	return found
}

// visitTags calls visit for every tag of a build constraint.
func visitTags(expr constraint.Expr, visit func(string)) {
	switch e := expr.(type) {
	case *constraint.TagExpr:
		visit(e.Tag)
	case *constraint.NotExpr:
		visitTags(e.X, visit)
	case *constraint.AndExpr:
		visitTags(e.X, visit)
		visitTags(e.Y, visit)
	case *constraint.OrExpr:
		visitTags(e.X, visit)
		visitTags(e.Y, visit)
	}
}

// unitBuilds reports whether the constraints all hold, with no lane's tag set,
// for some setting of their other tags.
func unitBuilds(exprs []constraint.Expr) bool {
	var others []string

	for _, expr := range exprs {
		visitTags(expr, func(tag string) {
			if !slices.Contains(laneTags(), tag) && !slices.Contains(others, tag) {
				others = append(others, tag)
			}
		})
	}

	// A build line names a few tags; past this many, the file is reported
	// as built, which a shorter line fixes.
	const most = 12
	if len(others) > most {
		return true
	}

	for set := range 1 << len(others) {
		holds := func(tag string) bool {
			i := slices.Index(others, tag)

			return i >= 0 && set&(1<<i) != 0
		}

		if !slices.ContainsFunc(exprs, func(expr constraint.Expr) bool { return !expr.Eval(holds) }) {
			return true
		}
	}

	return false
}
