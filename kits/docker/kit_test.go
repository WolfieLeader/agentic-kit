package docker

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// lines reads a rule list of testdata/rules: one rule a line, then words
// about it.
func lines(t *testing.T, name string) map[string]string {
	t.Helper()

	data, err := os.ReadFile("testdata/rules/" + name)
	if err != nil {
		t.Fatalf("read the rule list: %v", err)
	}

	rules := map[string]string{}

	for line := range strings.Lines(string(data)) {
		rule, note, _ := strings.Cut(strings.TrimSpace(line), " ")
		rules[rule] = note
	}

	return rules
}

func load(t *testing.T) *Kit {
	t.Helper()

	k, err := Load()
	if err != nil {
		t.Fatalf("load the kit: %v", err)
	}

	return k
}

// TestEveryRuleIsDecided compares the decisions with the rules each tool has
// at the pinned release, which rules.sh writes: a rule an upgrade adds fails
// until it is decided, and one it removes fails until its decision goes.
func TestEveryRuleIsDecided(t *testing.T) {
	t.Parallel()

	k := load(t)

	var codes []string

	for _, g := range k.Groups {
		for _, c := range g.Codes {
			codes = append(codes, strconv.Itoa(c))
		}
	}

	for _, tt := range []struct {
		list    string
		decided []string
	}{
		{"hadolint.txt", slices.Concat(Named(k.Rules, stateOn), Named(k.Rules, stateOff))},
		{"buildkit.txt", slices.Concat(Named(k.Checks, stateOn), Named(k.Checks, stateOff))},
		{"shellcheck.txt", codes},
	} {
		has := lines(t, tt.list)

		for rule := range has {
			if !slices.Contains(tt.decided, rule) {
				t.Errorf("%s: %s is not decided", tt.list, rule)
			}
		}

		for _, rule := range tt.decided {
			if _, ok := has[rule]; !ok {
				t.Errorf("%s: %s is decided and the tool has no such rule", tt.list, rule)
			}
		}
	}
}

// TestOptionalCodesAreOff: hadolint turns on none of ShellCheck's optional
// checks, so a code only they report is decided off, and the reason says so.
func TestOptionalCodesAreOff(t *testing.T) {
	t.Parallel()

	k := load(t)
	off := k.Codes(stateOff)

	for code := range lines(t, "shellcheck-optional.txt") {
		// SC2154 is a default check too; an optional one reuses its code.
		if code != "2154" && !slices.Contains(off, "SC"+code) {
			t.Errorf("SC%s is reported only by an optional check, which hadolint never runs: decide it off", code)
		}
	}
}

// TestExperimentalChecksAreOff: BuildKit runs an experimental check only when
// its settings name it, and the kit names none.
func TestExperimentalChecksAreOff(t *testing.T) {
	t.Parallel()

	k := load(t)

	for rule, note := range lines(t, "buildkit.txt") {
		if note == "experimental" && k.On(rule) {
			t.Errorf("%s is experimental and on: BuildKit does not run it", rule)
		}
	}
}

func TestHadolintConfig(t *testing.T) {
	t.Parallel()

	k := load(t)
	config := string(k.HadolintConfig())

	for _, want := range []string{"failure-threshold: style\n", "disable-ignore-pragma: true\n", "  - DL3008\n", "  - SC2016\n"} {
		if !strings.Contains(config, want) {
			t.Errorf("the settings lack %q:\n%s", want, config)
		}
	}

	for _, on := range []string{"DL3013", "DL3016", "SC2086"} {
		if strings.Contains(config, "- "+on+"\n") {
			t.Errorf("the settings ignore %s, which is on", on)
		}
	}
}

func TestParseProject(t *testing.T) {
	t.Parallel()

	k := load(t)

	tests := []struct {
		name, data, err string
	}{
		{"no section", "go:\n  role: cli\n", ""},
		{"an empty section", "docker: {}\n", ""},
		{"an exception", "docker:\n  exceptions:\n    - rule: final-user\n      path: ^tools/Dockerfile$\n      why: The tool runs as root to bind port 80 in the test network.\n", ""},
		{"an unknown field", "docker:\n  except: []\n", "field except not found"},
		{"a rule that is off", "docker:\n  exceptions:\n    - rule: DL3008\n      path: ^Dockerfile$\n      why: The packages are pinned elsewhere.\n", "no rule the Docker kit has on"},
		{"no path", "docker:\n  exceptions:\n    - rule: DL3004\n      why: The image builds as a user.\n", "path is missing"},
		{"a path for every file", "docker:\n  exceptions:\n    - rule: DL3004\n      path: .*\n      why: The image builds as a user.\n", "matches every file"},
		{"no reason", "docker:\n  exceptions:\n    - rule: DL3004\n      path: ^Dockerfile$\n", "why must say"},
		{"twice", "docker:\n  exceptions:\n    - rule: DL3004\n      path: ^Dockerfile$\n      why: The image builds as a user.\n    - rule: DL3004\n      path: ^Dockerfile$\n      why: Again.  Twice over.\n", "lifts the same"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := k.ParseProject([]byte(tt.data), "agentic-kit.yaml")
			if tt.err == "" && err != nil || tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)) {
				t.Errorf("got %v, want %q", err, tt.err)
			}
		})
	}
}

func TestLift(t *testing.T) {
	t.Parallel()

	k := load(t)

	p, err := k.ParseProject([]byte("docker:\n  exceptions:\n"+
		"    - rule: final-user\n      path: ^tools/\n      why: The tools image runs as root to bind port 80.\n"+
		"    - rule: DL3004\n      path: ^old/\n      why: The old image is built by hand.\n"), "agentic-kit.yaml")
	if err != nil {
		t.Fatal(err)
	}

	kept, unused := p.Lift([]Finding{
		{File: "tools/Dockerfile", Rule: "final-user"},
		{File: "Dockerfile", Rule: "final-user"},
		{File: "tools/Dockerfile", Rule: "DL3004"},
	})

	if len(kept) != 2 || kept[0].File != "Dockerfile" || kept[1].Rule != "DL3004" {
		t.Errorf("kept %v, want the finding in Dockerfile and the DL3004 one", kept)
	}

	if len(unused) != 1 || !strings.Contains(unused[0].Error(), "exception 2 lifts nothing") {
		t.Errorf("unused: %v, want exception 2", unused)
	}
}

func TestDockerignore(t *testing.T) {
	t.Parallel()

	k := load(t)

	tests := []struct {
		file  string
		has   []string
		flags bool
	}{
		{"Dockerfile", nil, true},
		{"Dockerfile", []string{".dockerignore"}, false},
		{"deploy/api/Dockerfile", []string{".dockerignore"}, false},
		{"deploy/api/Dockerfile", []string{"deploy/api/Dockerfile.dockerignore"}, false},
		{"deploy/api/Dockerfile", []string{"deploy/web/.dockerignore", "deploy/api/other.dockerignore"}, true},
	}

	for _, tt := range tests {
		got := k.Dockerignore(tt.file, func(name string) bool { return slices.Contains(tt.has, name) })
		if (len(got) > 0) != tt.flags {
			t.Errorf("%s with %v: %v, want flagged %v", tt.file, tt.has, got, tt.flags)
		}
	}
}

func TestPinned(t *testing.T) {
	t.Parallel()

	const sum = "@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	for ref, want := range map[string]bool{
		"golang:1.27.5" + sum:             true,
		"ghcr.io/org/app:v1" + sum:        true,
		"localhost:5000/app:1" + sum:      true,
		"golang:1.27.5":                   false,
		"golang" + sum:                    false,
		"golang:latest" + sum:             false,
		"golang:1.27.5@sha256:0123":       false,
		"not a reference":                 false,
		"localhost:5000/app" + sum:        false,
		"registry.example.com:443/app:v2": false,
	} {
		if got := Pinned(ref); got != want {
			t.Errorf("Pinned(%q) = %v, want %v", ref, got, want)
		}
	}
}

func TestNonRoot(t *testing.T) {
	t.Parallel()

	for user, want := range map[string]bool{
		"65532:65532": true, "1001:0": true, "1001": true, "1001:app": true,
		"0": false, "0:1000": false, "000": false, "root": false, "app": false, "": false, "-1": false, ":1000": false,
	} {
		if got := nonRoot(user); got != want {
			t.Errorf("nonRoot(%q) = %v, want %v", user, got, want)
		}
	}
}
