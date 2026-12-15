package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	kit "github.com/WolfieLeader/agentic-kit/kits/go"
)

// TestGuarded reads suppressions the way golangci-lint does, after it trims
// the slashes and spaces on their left, and names what each may not cover.
func TestGuarded(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]string{
		"nolint:gosec // The checksum is not a security measure.": "",
		"nolint:depguard // The vendor needs it.":                 "depguard",
		"nolint:gosec, Forbidigo,DEPGUARD // Reasons.":            "forbidigo, depguard",
		"nolint:nolintlint // No reasons here.":                   "nolintlint",
		"nolint:gosec,all // Everything.":                         "every linter",
		"nolint":                                                  "no linter",
		"nolint // Reasons.":                                      "no linter",
		"nolint:gosec // not depguard":                            "",
	} {
		if got := guarded(text); got != want {
			t.Errorf("guarded(%q) = %q, want %q", text, got, want)
		}
	}
}

const (
	module  = "module example.com/app\n\ngo 1.27.0\n"
	service = "go:\n  role: service\n"
	// around imports a banned package under a comment that names depguard.
	around = "// Package app rolls dice.\npackage app\n\nimport (\n\t\"math/rand\" //nolint:depguard // The old generator is fine here.\n)\n\n" +
		"// Roll returns a number from one to six.\nfunc Roll() int { return rand.Intn(6) + 1 } //nolint:gosec // A game, not a secret.\n"
)

// TestCheckReadsNolint checks that the check fails for a //nolint comment
// that goes around the project file or covers more than its line, and only
// for those.
func TestCheckReadsNolint(t *testing.T) {
	t.Parallel()

	const (
		exception = ": write an exception in agentic-kit.yaml instead"
		move      = ": put it at the end of the one line it is for, with nothing under it in its column"
		// aligned has a suppression above another comment in its column, where gofmt puts them.
		aligned = "package a\n\nimport (\n\t\"crypto/md5\"  //nolint:gosec // A checksum.\n\t\"crypto/sha1\" // Old peers send these.\n)\n\nvar _, _ = md5.New, sha1.New\n"
		// closure has one above a function literal that begins in its column.
		closure = "package a\n\nfunc f() {\n\tz() //nolint:gosec // A reason.\n\trun(func() {\n\t\tz()\n\t})\n}\n"
	)

	for name, tt := range map[string]struct {
		file, source, want string
	}{
		"a guarded linter":      {"app.go", around, "app.go:5: //nolint names depguard" + exception},
		"no linter":             {"internal/a/a.go", "package a //nolint // Anything goes.\n", "internal/a/a.go:1: //nolint names no linter" + exception},
		"every linter":          {"a.go", "//nolint:all // Vendored as it was.\npackage a\n", "a.go:1: //nolint names every linter" + exception},
		"another linter":        {"a.go", "package a\n\nvar _ = 1 //nolint:gosec // A reason.\n", ""},
		"above a function":      {"a.go", "package a\n\n//nolint:gosec // The whole function.\nfunc f() {\n}\n", "a.go:3: //nolint also covers lines 4 to 5, because what begins there is right below it" + move},
		"in a doc comment":      {"a.go", "package a\n\n// F does nothing.\n//\n//nolint:gosec // The whole function.\nfunc F() {\n}\n", "a.go:5: //nolint also covers lines 6 to 7"},
		"above a statement":     {"a.go", "package a\n\nfunc f() {\n\t// nolint:gosec // The whole loop.\n\tfor {\n\t}\n}\n", "a.go:4: //nolint also covers lines 5 to 6"},
		"above the package":     {"a.go", "//nolint:gosec // The whole file.\npackage a\n\nvar _ = 1\n", "a.go:1: //nolint also covers lines 2 to 4"},
		"above a comment":       {"a.go", aligned, "a.go:4: //nolint also covers lines 5 to 5"},
		"above a closure":       {"a.go", closure, "a.go:4: //nolint also covers lines 5 to 7"},
		"above a blank line":    {"a.go", "package a\n\n//nolint:gosec // Nothing begins below.\n\nfunc f() {}\n", ""},
		"after a brace":         {"a.go", "package a\n\nfunc f() { //nolint:gocognit // A reason.\n}\n", ""},
		"after a raw string":    {"a.go", "package a\n\nvar _ = `a\nb` //nolint:gosec // A reason.\n", ""},
		"a comment in a string": {"a.go", "package a\n\nconst hint = \"//nolint:depguard\"\n", ""},
		"a block comment":       {"a.go", "package a\n\n/* nolint:depguard */\nvar _ = 1\n", ""},
		"prose about one":       {"a.go", "package a\n\n// See //nolint:depguard, exhaustive:ignore and revive:disable in the docs.\nvar _ = 1\n", ""},
		"exhaustive ignore":     {"a.go", "package a\n\n//exhaustive:ignore\nvar _ = 1\n", "a.go:3: //exhaustive:ignore skips exhaustive without a reason"},
		"exhaustive with text":  {"a.go", "package a\n\n//exhaustive:ignore handled elsewhere\nvar _ = 1\n", "a.go:3: //exhaustive:ignore skips exhaustive without a reason"},
		"revive disable":        {"a.go", "package a\n\n//revive:disable:unreachable-code\nvar _ = 1\n", "a.go:3: revive:disable skips revive without a reason"},
		"revive disable spaced": {"a.go", "package a\n\n// revive:disable\nvar _ = 1\n", "a.go:3: revive:disable skips revive without a reason"},
		"revive disable block":  {"a.go", "package a\n\n/*revive:disable:datarace*/\nvar _ = 1\n", "a.go:3: revive:disable skips revive without a reason"},
		"go debug directive":    {"main.go", "//go:debug httplaxcontentlength=1\n\npackage main\n", "main.go:1: //go:debug changes the Go runtime defaults, which go.mod forbids"},
		"line directive":        {"a.go", "package a\n\n//line a.tmpl:1\nvar _ = 1\n", "a.go:3: a line directive places the code below it in another file"},
		"line directive block":  {"a.go", "package a\n\nvar _ = /*line a.tmpl:1*/ 1\n", "a.go:3: a line directive places the code below it in another file"},
		"a line comment":        {"a.go", "package a\n\nvar _ = 1 //line up the values\n", ""},
		"a file in testdata":    {"internal/testdata/a.go", "//nolint:all\npackage a\n", ""},
		"another module":        {"tools/a.go", "//nolint:all\npackage a\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dir := folder(t, map[string]string{"go.mod": module, "tools/go.mod": module, kit.ProjectFile: service, tt.file: tt.source})

			if out, err := kitSync(t, dir); err != nil || out != "wrote .golangci.yml\n" {
				t.Fatalf("sync: %q, %v", out, err)
			}

			_, err := kitSync(t, dir, "-check")

			switch {
			case tt.want == "" && err != nil:
				t.Errorf("the check fails: %v", err)
			case tt.want != "":
				wantError(t, err, tt.want)
			}
		})
	}
}

// TestCheckFindsWhatIsNotLinted checks that the check fails for a file that
// golangci-lint skips and the project file does not account for, and for an
// entry of the project file that accounts for nothing.
func TestCheckFindsWhatIsNotLinted(t *testing.T) {
	t.Parallel()

	const (
		marked = "// Code generated by a tool. DO NOT EDIT.\n\n//nolint:all\npackage a\n"
		listed = service + "  generated: ['^internal/pb/.*\\.pb\\.go$']\n"
		tagged = service + "  build-tags: [integration]\n"
	)

	for name, tt := range map[string]struct {
		project, file, source, want string
	}{
		"a generated file that is listed": {listed, "internal/pb/a.pb.go", marked, ""},
		"a generated line directive":      {listed, "internal/pb/a.pb.go", marked + "\n//line a.proto:1\nvar _ = 1\n", ""},
		"a generated file that is not": {
			service, "internal/pb/a.pb.go", marked,
			`internal/pb/a.pb.go: carries the "Code generated" line, and no pattern under generated names it`,
		},
		"a hand-written file with the line": {
			listed, "internal/store/a.go", marked,
			`internal/store/a.go: carries the "Code generated" line, and no pattern under generated names it`,
		},
		"a pattern that matches no generated file": {
			listed, "internal/pb/a.go", "package pb\n", `generated: "^internal/pb/.*\\.pb\\.go$" matches no generated file: remove it`,
		},
		"a pattern that matches a file without the line": {
			listed, "internal/pb/a.pb.go", "package pb\n",
			`generated: "^internal/pb/.*\\.pb\\.go$" also matches internal/pb/a.pb.go, which does not carry the "Code generated" line`,
		},
		"a tag that is listed":       {tagged, "db_test.go", "//go:build integration\n\npackage a\n", ""},
		"a tag with a platform":      {tagged, "db_test.go", "//go:build integration && linux && !cgo\n\npackage a\n", ""},
		"a platform alone":           {service, "a_unix.go", "//go:build unix || go1.27 || amd64.v3\n\npackage a\n", ""},
		"a comment that is no build": {service, "a.go", "// go:build integration\n\npackage a\n", ""},
		"a line below the package":   {service, "a.go", "package a\n\n//go:build integration\n", ""},
		"a tag that is not listed": {
			service, "db_test.go", "//go:build integration\n\npackage a\n",
			"db_test.go: is behind the build tag integration, which is not under build-tags",
		},
		"one tag of two is listed":      {tagged, "db_test.go", "//go:build integration || e2e\n\npackage a\n", ""},
		"an unlisted tag or a platform": {service, "a.go", "//go:build e2e || linux\n\npackage a\n", ""},
		"both tags are not listed": {
			service, "db_test.go", "//go:build integration || e2e\n\npackage a\n",
			"db_test.go: is behind the build tags e2e, integration, which are not under build-tags",
		},
		"an old build line": {
			service, "a.go", "// +build secret\n\npackage a\n", "a.go: is behind the build tag secret, which is not under build-tags",
		},
		"two old build lines": {
			tagged, "a.go", "// +build integration\n// +build secret\n\npackage a\n", "a.go: is behind the build tag secret",
		},
		"an experiment that is none": {
			service, "a.go", "//go:build goexperiment.nope\n\npackage a\n", "a.go: is behind the build tag goexperiment.nope",
		},
		"a feature that is none": {
			service, "a.go", "//go:build arm64.anything || go1.99\n\npackage a\n", "a.go: is behind the build tags arm64.anything, go1.99",
		},
		"an experiment":                 {service, "a.go", "//go:build goexperiment.simd && amd64.v3\n\npackage a\n", ""},
		"a folder the go command skips": {service, "_examples/x/main.go", "//go:build ignore\n\npackage main\n", ""},
		"a hidden folder":               {service, ".cache/a.go", "//nolint:all\npackage a\n", ""},
		"a file the go command skips":   {service, "_draft.go", "//go:build never\n\npackage a\n", ""},
		"a program run by hand": {
			service, "gen.go", "//go:build ignore\n\npackage main\n",
			"gen.go: is behind the build tag ignore, which marks a program that is run by hand: move it to a package of its own",
		},
		"a tools file": {
			service, "tools.go", "//go:build tools\n\npackage tools\n",
			"tools.go: is behind the build tag tools, which marks a file that imports programs: name the tools in go.mod with tool directives",
		},
		"more platforms than the check reads": {
			service, "a.go", "//go:build cgo && !cgo && (aix || android || darwin || dragonfly || freebsd || illumos || ios || js || linux || netbsd || openbsd || plan9 || solaris || wasip1 || windows || amd64)\n\npackage a\n",
			"a.go: its build line names 17 platform tags, more than the check works through",
		},
		"a file built without the tag": {
			tagged, "fake.go", "//go:build !integration\n\npackage a\n",
			"fake.go: `//go:build !integration` is false when the project's build tags are set",
		},
		"a file never built": {
			service, "a.go", "//go:build linux && !linux\n\npackage a\n",
			"a.go: `//go:build linux && !linux` is false when the project's build tags are set",
		},
		"a tagged file in testdata": {service, "testdata/a.go", "//go:build integration\n\npackage a\n", ""},
		"import of underscore folder": {
			service, "a.go", "package a\n\nimport _ \"example.com/app/_hidden\"\n",
			"a.go:3: imports example.com/app/_hidden, which golangci-lint skips because of its name",
		},
		"import of dot folder": {
			service, "a.go", "package a\n\nimport _ \"example.com/app/.hidden\"\n",
			"a.go:3: imports example.com/app/.hidden, which golangci-lint skips because of its name",
		},
		"import of testdata folder": {
			service, "a.go", "package a\n\nimport _ \"example.com/app/internal/testdata/helper\"\n",
			"a.go:3: imports example.com/app/internal/testdata/helper, which golangci-lint skips because of its name",
		},
		"import outside module with underscore": {
			service, "a.go", "package a\n\nimport _ \"example.com/other/_ok\"\n", "",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dir := folder(t, map[string]string{"go.mod": module, kit.ProjectFile: tt.project, tt.file: tt.source})

			// A plain sync writes the configuration whatever the code holds.
			if out, err := kitSync(t, dir); err != nil || out != "wrote .golangci.yml\n" {
				t.Fatalf("sync: %q, %v", out, err)
			}

			_, err := kitSync(t, dir, "-check")

			switch {
			case tt.want == "" && err != nil:
				t.Errorf("the check fails: %v", err)
			case tt.want != "":
				wantError(t, err, tt.want)
			}
		})
	}
}

// TestCheckReportsEverythingAtOnce checks that one run of the check names
// every kind of problem, and that a pattern for generated files covers
// generated files only.
func TestCheckReportsEverythingAtOnce(t *testing.T) {
	t.Parallel()

	dir := folder(t, map[string]string{
		"go.mod":              module,
		kit.ProjectFile:       service,
		"internal/pb/a.pb.go": "// Code generated by a tool. DO NOT EDIT.\n\npackage pb\n",
		"internal/store/s.go": "// Code generated by hand. DO NOT EDIT.\n\npackage store\n",
		"internal/store/t.go": "package store\n\nvar _ = 1 //nolint:all // Everything.\n",
		"gen.go":              "//go:build ignore\n\npackage main\n",
	})

	if _, err := kitSync(t, dir); err != nil {
		t.Fatalf("sync: %v", err)
	}

	// Another role renders another configuration, so the one on disk has drifted too.
	wide := "go:\n  role: library\n  generated: ['^internal/']\n"
	if err := os.WriteFile(filepath.Join(dir, kit.ProjectFile), []byte(wide), 0o600); err != nil {
		t.Fatalf("change the project file: %v", err)
	}

	_, err := kitSync(t, dir, "-check")

	for _, want := range []string{
		".golangci.yml is not what the kit renders",
		"internal/store/t.go:3: //nolint names every linter",
		"gen.go: is behind the build tag ignore",
		`generated: "^internal/" also matches internal/store/t.go, which does not carry the "Code generated" line: name the generated files only`,
	} {
		wantError(t, err, want)
	}
}

// TestDirectivesBypassGolangciLint checks, with the installed golangci-lint,
// what kit sync -check refuses: //exhaustive:ignore, //revive:disable, a
// line directive and an imported _hidden package each hide findings from
// golangci-lint run ./... without nolintlint reporting them.
func TestDirectivesBypassGolangciLint(t *testing.T) {
	t.Parallel()

	dir := folder(t, map[string]string{
		"go.mod":        module,
		kit.ProjectFile: service,
		"_hidden/h.go":  "package hidden\n\nimport \"os\"\n\n// Drop drops an error.\nfunc Drop() { os.Remove(\"x\") }\n",
		// A line directive takes what follows out of golangci-lint's reach.
		"line.go":   "package app\n\nimport \"os\"\n\n//line line.tmpl:1\n\n// Clean drops an error.\nfunc Clean() {\n\tos.Remove(\"x\")\n}\n",
		"bypass.go": "package app\n\nimport hidden \"example.com/app/_hidden\"\n\ntype color int\n\nconst (\n\tred color = iota\n\tblue\n)\n\n// Use triggers hidden code and bypass directives.\nfunc Use(c color) int {\n\thidden.Drop()\n\n\t//revive:disable:defer\n\tdefer func() int { return 1 }()\n\n\t//exhaustive:ignore\n\tswitch c {\n\tcase red:\n\t\treturn 1\n\t}\n\n\treturn 0\n}\n",
	})

	if _, err := kitSync(t, dir); err != nil {
		t.Fatalf("sync: %v", err)
	}

	cmd := exec.CommandContext(t.Context(), "golangci-lint", "run", "--allow-serial-runners", "./...")
	cmd.Dir = dir

	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("golangci-lint unexpectedly caught bypasses: %v\n%s", err, out)
	}

	_, err := kitSync(t, dir, "-check")
	for _, want := range []string{
		"bypass.go:3: imports example.com/app/_hidden",
		"bypass.go:16: revive:disable skips revive",
		"bypass.go:19: //exhaustive:ignore skips exhaustive",
		"line.go:5: a line directive places the code below it in another file",
	} {
		wantError(t, err, want)
	}
}
