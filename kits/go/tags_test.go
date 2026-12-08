package kit

import (
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// goCommand runs the go command and returns what it prints.
func goCommand(t *testing.T, args ...string) string {
	t.Helper()

	out, err := exec.CommandContext(t.Context(), "go", args...).Output()
	if err != nil {
		t.Fatalf("go %s: %v", strings.Join(args, " "), err)
	}

	return string(out)
}

// TestToolchainTags checks which tags count as set by the toolchain. A name
// that only looks like one is a tag nobody sets.
func TestToolchainTags(t *testing.T) {
	t.Parallel()

	for tag, want := range map[string]bool{
		"linux": true, "amd64": true, "unix": true, "cgo": true, "gc": true, "race": true, "boringcrypto": true,
		"go1.1": true, "go1.27": true, "amd64.v3": true, "arm64.v8.3": true, "ppc64le.power10": true,
		"goexperiment.jsonv2": true, "goexperiment.simd": true,
		"go1.28": false, "go1.99": false, "go1.07": false, "go1.": false, "go2.1": false,
		"amd64.v9": false, "arm64.anything": false, "goexperiment.nope": false, "goexperiment.": false,
		"integration": false, "ignore": false, "purego": false, "Linux": false,
	} {
		if got := toolchainTag(tag); got != want {
			t.Errorf("toolchainTag(%q) = %t, want %t", tag, got, want)
		}
	}
}

// TestTagsAreTheToolchains fails when the installed Go release has a
// platform, an experiment or a release tag that the kit's lists do not, or
// the other way round.
func TestTagsAreTheToolchains(t *testing.T) {
	t.Parallel()

	k := load(t)
	if want := "1." + strconv.Itoa(release); k.Go != want {
		t.Errorf("the kit targets Go %s and tags.go knows releases up to %s", k.Go, want)
	}

	var wantSystems, wantArchitectures []string

	for platform := range strings.FieldsSeq(goCommand(t, "tool", "dist", "list")) {
		system, architecture, _ := strings.Cut(platform, "/")
		wantSystems, wantArchitectures = append(wantSystems, system), append(wantArchitectures, architecture)
	}

	systems, architectures := platforms()

	for what, lists := range map[string][2][]string{
		"operating systems": {systems, wantSystems},
		"architectures":     {architectures, wantArchitectures},
	} {
		got, want := slices.Clone(lists[0]), slices.Compact(slices.Sorted(slices.Values(lists[1])))
		slices.Sort(got)

		if !slices.Equal(got, want) {
			t.Errorf("%s: tags.go has %v, `go tool dist list` has %v", what, got, want)
		}
	}

	var wantExperiments []string

	for _, field := range regexp.MustCompile(`(?m)^\s+([A-Z]\w*)\s+bool$`).FindAllStringSubmatch(goCommand(t, "doc", "internal/goexperiment.Flags"), -1) {
		wantExperiments = append(wantExperiments, strings.ToLower(field[1]))
	}

	if got := experiments(); !slices.Equal(got, wantExperiments) {
		t.Errorf("experiments: tags.go has %v, internal/goexperiment.Flags has %v", got, wantExperiments)
	}

	// The help text writes ranges and pairs in prose, so every feature tag is
	// looked up by its feature, next to its architecture's name.
	help := goCommand(t, "help", "buildconstraint")

	for _, tag := range features() {
		architecture, feature, _ := strings.Cut(tag, ".")
		if !strings.Contains(help, "GOARCH="+architecture) && !strings.Contains(help, architecture+".") {
			t.Errorf("%s: `go help buildconstraint` does not name the architecture", tag)
		}

		if family, _, ranged := strings.Cut(feature, "."); ranged {
			feature = family + ".{"
		}

		if !strings.Contains(help, feature) {
			t.Errorf("%s: `go help buildconstraint` does not name the feature %s", tag, feature)
		}
	}
}
