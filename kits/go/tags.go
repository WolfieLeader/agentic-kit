package kit

import (
	"go/build/constraint"
	"regexp"
	"slices"
	"strings"
)

// buildTag matches a build tag a project may list: the characters the go
// command allows in one.
var buildTag = regexp.MustCompile(`^[A-Za-z0-9_.]+$`)

// Platforms returns the operating systems and the architectures the pinned Go
// release builds for (`go tool dist list`). Each is a build tag the toolchain
// sets by itself.
func Platforms() (systems, architectures []string) {
	return []string{
		"aix", "android", "darwin", "dragonfly", "freebsd", "illumos", "ios", "js", "linux",
		"netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows",
	}, []string{
		"386", "amd64", "arm", "arm64", "loong64", "mips", "mips64", "mips64le", "mipsle",
		"ppc64", "ppc64le", "riscv64", "s390x", "wasm",
	}
}

// ToolchainTag reports whether the toolchain decides a build tag by itself:
// the platform, the compiler, cgo, a Go release, an architecture feature, an
// experiment or a sanitizer (`go help buildconstraint`). A project does not
// list such a tag, and the kit cannot say whether a run sets it.
func ToolchainTag(tag string) bool {
	systems, architectures := Platforms()
	family, _, feature := strings.Cut(tag, ".")

	switch {
	case slices.Contains(systems, tag), slices.Contains(architectures, tag):
		return true
	case slices.Contains([]string{"unix", "gc", "gccgo", "cgo", "race", "msan", "asan"}, tag):
		return true
	case feature && (family == "go1" || family == "goexperiment" || slices.Contains(architectures, family)):
		return true
	default:
		return false
	}
}

// Constraint reads a file's //go:build line against the tags a project
// lists. unknown are the tags that are neither listed nor the toolchain's:
// no run sets them, so the file is never linted. linted says whether the
// file is built on some platform when every listed tag is set, which is how
// the project's configuration runs golangci-lint.
func Constraint(expr constraint.Expr, listed []string) (unknown []string, linted bool) {
	var free []string

	tags(expr, func(tag string) {
		switch {
		case slices.Contains(listed, tag):
		case ToolchainTag(tag):
			free = append(free, tag)
		default:
			unknown = append(unknown, tag)
		}
	})

	slices.Sort(unknown)
	unknown = slices.Compact(unknown)

	slices.Sort(free)
	free = slices.Compact(free)

	// The toolchain's tags are few in one line, so every combination is tried.
	for set := range 1 << len(free) {
		built := expr.Eval(func(tag string) bool {
			at := slices.Index(free, tag)

			return slices.Contains(listed, tag) || (at >= 0 && set&(1<<at) != 0)
		})
		if built {
			return unknown, true
		}
	}

	return unknown, false
}

// tags calls visit for every tag of a build constraint.
func tags(expr constraint.Expr, visit func(tag string)) {
	switch x := expr.(type) {
	case *constraint.TagExpr:
		visit(x.Tag)
	case *constraint.NotExpr:
		tags(x.X, visit)
	case *constraint.AndExpr:
		tags(x.X, visit)
		tags(x.Y, visit)
	case *constraint.OrExpr:
		tags(x.X, visit)
		tags(x.Y, visit)
	}
}
