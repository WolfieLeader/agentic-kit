package kit

import (
	"fmt"
	"go/build/constraint"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// buildTag matches a build tag a project may list. The go command also takes
// letters outside ASCII; the kit asks for plain ones.
var buildTag = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.]*$`)

// release is the minor number of the Go release the kit targets. The
// toolchain sets go1.1 up to this one.
const release = 27

// maxPlatformTags is how many of the toolchain's tags the check works through
// in one build line: it tries every combination of them.
const maxPlatformTags = 16

// platforms returns the operating systems and the architectures the pinned
// Go release builds for (`go tool dist list`).
func platforms() (systems, architectures []string) {
	return []string{
		"aix", "android", "darwin", "dragonfly", "freebsd", "illumos", "ios", "js", "linux",
		"netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows",
	}, []string{
		"386", "amd64", "arm", "arm64", "loong64", "mips", "mips64", "mips64le", "mipsle",
		"ppc64", "ppc64le", "riscv64", "s390x", "wasm",
	}
}

// features returns the architecture feature tags of `go help buildconstraint`.
func features() []string {
	list := []string{
		"386.387", "386.sse2", "amd64.v1", "amd64.v2", "amd64.v3", "arm.5", "arm.6", "arm.7",
		"riscv64.rva20u64", "riscv64.rva22u64", "riscv64.rva23u64", "wasm.satconv", "wasm.signext",
	}

	for minor := range 10 {
		list = append(list, "arm64.v8."+strconv.Itoa(minor))
	}

	for minor := range 6 {
		list = append(list, "arm64.v9."+strconv.Itoa(minor))
	}

	for _, arch := range []string{"mips", "mipsle", "mips64", "mips64le"} {
		list = append(list, arch+".hardfloat", arch+".softfloat")
	}

	for _, arch := range []string{"ppc64", "ppc64le"} {
		list = append(list, arch+".power8", arch+".power9", arch+".power10")
	}

	return list
}

// experiments returns the experiments of the pinned Go release, the fields of
// internal/goexperiment.Flags. Each sets the tag goexperiment.<name>.
func experiments() []string {
	return []string{
		"fieldtrack", "preemptibleloops", "staticlockranking", "boringcrypto", "regabiwrappers", "regabiargs",
		"heapminimum512kib", "arenas", "cgocheck2", "loopvar", "newinliner", "dwarf5", "jsonv2", "greenteagc",
		"randomizedheapbase64", "runtimefreegc", "sizespecializedmalloc", "simd", "runtimesecret", "mapsplitgroup",
	}
}

// toolchainTag reports whether the toolchain decides a build tag by itself:
// a platform, the compiler, cgo, a sanitizer, a Go release, an architecture
// feature or an experiment (`go help buildconstraint`). A project does not
// list such a tag. A name that only looks like one, such as go1.99, is a tag
// nobody sets.
func toolchainTag(tag string) bool {
	systems, architectures := platforms()

	// go/build reads boringcrypto as goexperiment.boringcrypto.
	if slices.Contains([]string{"unix", "gc", "gccgo", "cgo", "race", "msan", "asan", "boringcrypto"}, tag) {
		return true
	}

	if minor, isRelease := strings.CutPrefix(tag, "go1."); isRelease {
		n, err := strconv.Atoi(minor)

		return err == nil && n >= 1 && n <= release && strconv.Itoa(n) == minor
	}

	if name, isExperiment := strings.CutPrefix(tag, "goexperiment."); isExperiment {
		return slices.Contains(experiments(), name)
	}

	return slices.Contains(systems, tag) || slices.Contains(architectures, tag) || slices.Contains(features(), tag)
}

// handTags are tags that keep a file out of every build on purpose. Setting
// one for the linter would put the file in a package it does not belong to.
func handTags() map[string]string {
	return map[string]string{
		"ignore": "marks a program that is run by hand: move it to a package of its own",
		"tools":  "marks a file that imports programs: name the tools in go.mod with tool directives",
	}
}

// Unlinted says why golangci-lint, run with the project's build tags, never
// lints a file with the given build constraint, or returns "". The tags the
// project lists are set; a tag of the toolchain may be either, since some
// platform sets it; every other tag is one nobody sets.
func Unlinted(expr constraint.Expr, listed []string) string {
	var free, unset []string

	tags(expr, func(tag string) {
		switch {
		case slices.Contains(listed, tag):
		case toolchainTag(tag):
			free = append(free, tag)
		default:
			unset = append(unset, tag)
		}
	})

	slices.Sort(free)
	free = slices.Compact(free)

	if len(free) > maxPlatformTags {
		return fmt.Sprintf("its build line names %d platform tags, more than the check works through: shorten the line", len(free))
	}

	for set := range 1 << len(free) {
		built := expr.Eval(func(tag string) bool {
			at := slices.Index(free, tag)

			return slices.Contains(listed, tag) || (at >= 0 && set&(1<<at) != 0)
		})
		if built {
			return ""
		}
	}

	slices.Sort(unset)
	unset = slices.Compact(unset)

	switch {
	case len(unset) == 0:
		return "`//go:build " + expr.String() + "` is false when the project's build tags are set: a tag adds files to a run, it takes none away"
	case handTags()[unset[0]] != "" && len(unset) == 1:
		return "is behind the build tag " + unset[0] + ", which " + handTags()[unset[0]]
	case len(unset) == 1:
		return "is behind the build tag " + unset[0] + ", which is not under build-tags: list it"
	default:
		return "is behind the build tags " + strings.Join(unset, ", ") + ", which are not under build-tags: list the ones the project sets"
	}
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
