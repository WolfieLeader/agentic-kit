package main

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	hc "github.com/WolfieLeader/agentic-kit/kits/html-css"
)

// htmlSteps are the HTML and CSS kit's steps, and the sync they start from.
func htmlSteps() []string {
	return []string{"kit sync", "html-css toolchain", "html-css format", "stylelint", "html-validate"}
}

const htmlManifest = `{
  "name": "site",
  "private": true,
  "devDependencies": {
    "html-validate": "11.29.0",
    "oxfmt": "0.83.0",
    "stylelint": "18.2.0",
    "stylelint-plugin-use-baseline": "1.5.0"
  },
  "packageManager": "pnpm@12.29.0"
}
`

const htmlPage = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Site</title>
    <link rel="stylesheet" href="css/site.css" />
  </head>
  <body>
    <main id="content">
      <h1>Site</h1>
      <p>Hello.</p>
    </main>
  </body>
</html>
`

const htmlStyles = `@layer base {
  .card {
    padding-inline: 1rem;

    &:has(> img) {
      display: grid;
    }
  }
}
`

// htmlProjects are projects that pass every HTML and CSS step: a static
// site, and the same site with Tailwind.
func htmlProjects() map[string]map[string]string {
	site := map[string]string{
		"agentic-kit.yaml":    "html-css:\n  baseline: widely\n",
		"package.json":        htmlManifest,
		"pnpm-workspace.yaml": tsWorkspace,
		".gitignore":          "node_modules\n",
		"index.html":          htmlPage,
		"css/site.css":        htmlStyles,
	}

	tailwind := maps.Clone(site)
	tailwind["agentic-kit.yaml"] = "html-css:\n  baseline: widely\n  tailwind: css/app.css\n"
	tailwind["package.json"] = strings.Replace(htmlManifest, "    \"stylelint-plugin-use-baseline\": \"1.5.0\"\n",
		"    \"stylelint-plugin-use-baseline\": \"1.5.0\",\n    \"tailwindcss\": \"4.3.5\"\n", 1)
	tailwind["css/app.css"] = "@import \"tailwindcss\";\n\n@theme {\n  --color-brand: oklch(60% 0.2 250);\n}\n\n" +
		".button {\n  @apply rounded-md px-4;\n\n  padding-block: --spacing(2);\n}\n"
	tailwind["index.html"] = strings.Replace(htmlPage, "<p>Hello.</p>", "<p class=\"px-4 text-lg\">Hello.</p>", 1)

	return map[string]map[string]string{"static site": site, "tailwind site": tailwind}
}

// htmlRepository is a repository for an HTML and CSS project, with the tools
// the kit pins installed: CI installs them in kits/html-css/testdata/tools
// before the tests.
func htmlRepository(t *testing.T, files map[string]string) string {
	t.Helper()

	modules, err := filepath.Abs(filepath.Join("..", "..", "html-css", "testdata", "tools", "node_modules"))
	if err == nil {
		_, err = os.Stat(modules)
	}

	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("the HTML and CSS tools are not installed: %v", err)
		}

		t.Skip("the HTML and CSS tools are not installed: run pnpm install --frozen-lockfile in kits/html-css/testdata/tools")
	}

	dir := repository(t, ".", files)
	if err = os.Symlink(modules, filepath.Join(dir, "node_modules")); err != nil {
		t.Fatalf("link the tools: %v", err)
	}

	return dir
}

// runHTML runs the HTML and CSS steps over the project and returns what they
// printed and the steps that failed.
func runHTML(t *testing.T, dir string) (string, []string) {
	t.Helper()

	c, err := newChecker(t.Context(), dir, false, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	var out bytes.Buffer

	err = c.run(t.Context(), only(htmlSteps()...), &out)
	if failed := failures(out.String()); (err != nil) != (len(failed) > 0) {
		t.Errorf("the run returned %v, and the steps that failed are %v", err, failed)
	}

	return out.String(), failures(out.String())
}

// TestHTMLCSSCheckPasses runs the HTML and CSS steps over each passing
// project. Every step must have had something to check.
func TestHTMLCSSCheckPasses(t *testing.T) {
	t.Parallel()

	for name, files := range htmlProjects() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			out, failed := runHTML(t, htmlRepository(t, files))
			if len(failed) > 0 {
				t.Fatalf("failed steps: %v\n%s", failed, out)
			}

			for _, stepName := range htmlSteps() {
				if !strings.Contains(out, "ok    "+stepName+"\n") {
					t.Errorf("%s did not pass:\n%s", stepName, out)
				}
			}
		})
	}
}

// TestHTMLCSSWithTypeScript leaves formatting, pnpm and Node.js to the
// TypeScript kit when the project has both sections, and folds Tailwind's
// class sorting into the TypeScript kit's oxfmt configuration.
func TestHTMLCSSWithTypeScript(t *testing.T) {
	t.Parallel()

	files := maps.Clone(htmlProjects()["tailwind site"])
	files["agentic-kit.yaml"] = "typescript:\n  runtime: node\n  style: plain\n  role: library\n" + files["agentic-kit.yaml"]
	delete(files, "pnpm-workspace.yaml")

	dir := htmlRepository(t, files)

	format, err := os.ReadFile(filepath.Join(dir, ".oxfmtrc.json"))
	if err != nil || !strings.Contains(string(format), `"stylesheet": "./css/app.css"`) {
		t.Errorf("the TypeScript kit's oxfmt configuration does not sort Tailwind classes: %v\n%s", err, format)
	}

	out, failed := runHTML(t, dir)
	if len(failed) > 0 {
		t.Fatalf("failed steps: %v\n%s", failed, out)
	}

	if !strings.Contains(out, "skip  html-css format: the TypeScript kit's oxfmt step formats them\n") {
		t.Errorf("html-css format ran beside the TypeScript kit's oxfmt:\n%s", out)
	}
}

// TestHTMLCSSCheckFindsEachDefect plants one defect at a time in the static
// site. The steps that own it must fail, and no other.
func TestHTMLCSSCheckFindsEachDefect(t *testing.T) {
	t.Parallel()

	site := htmlProjects()["static site"]
	every := []string{"html-css toolchain", "html-css format", "stylelint", "html-validate"}

	tests := []struct {
		name, file, content string
		steps               []string
	}{
		{"edited configuration", hc.StylelintConfig, hc.ConfigMarker + "\nrules: {}\n", []string{"kit sync"}},
		{"configuration of its own", ".stylelintrc.json", "{}\n", []string{"html-css toolchain"}},
		{"refused preprocessor file", "css/theme.scss", "$gap: 1rem;\n", []string{"html-css toolchain"}},
		{"refused package", "package.json", strings.Replace(htmlManifest, "    \"oxfmt\"", "    \"sass\": \"2.0.0\",\n    \"oxfmt\"", 1), []string{"html-css toolchain"}},
		{"another layer's package", "package.json", strings.Replace(htmlManifest, "    \"oxfmt\"", "    \"tailwindcss\": \"4.3.5\",\n    \"oxfmt\"", 1), []string{"html-css toolchain"}},
		{"range for a pin", "package.json", strings.Replace(htmlManifest, "\"18.2.0\"", "\"^18.2.0\"", 1), []string{"html-css toolchain"}},
		{"another pnpm", "package.json", strings.Replace(htmlManifest, "pnpm@12.29.0", "pnpm@11.0.0", 1), []string{"html-css toolchain"}},
		{"pnpm setting missing", "pnpm-workspace.yaml", strings.Replace(tsWorkspace, "trustPolicy: no-downgrade\n", "", 1), []string{"html-css toolchain"}},
		{"stylelint disable comment", "css/site.css", "/* stylelint-disable block-no-empty */\n" + htmlStyles, []string{"html-css toolchain"}},
		// html-validate 11.29.0 crashes on a directive while no-unused-disable
		// is off, so a directive fails its step as well.
		{"html-validate directive", "index.html", strings.Replace(htmlPage, "    <main", "    <!-- [html-validate-disable-next no-dup-id] -->\n    <main", 1), []string{"html-css toolchain", "html-validate"}},
		{"unformatted CSS", "css/site.css", "a{color:red}\n", []string{"html-css format"}},
		{"unknown property", "css/site.css", "a {\n  colr: red;\n}\n", []string{"stylelint"}},
		{"beyond the Baseline target", "css/site.css", "textarea {\n  field-sizing: content;\n}\n", []string{"stylelint"}},
		{"duplicate id", "index.html", strings.Replace(htmlPage, "<p>Hello.</p>", "<p id=\"content\">Hello.</p>", 1), []string{"html-validate"}},
		{"no section", "agentic-kit.yaml", "docker: {}\n", every},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := htmlRepository(t, site)
			write(t, dir, tt.file, tt.content)
			git(t, dir, "add", "-A")

			if out, got := runHTML(t, dir); !slices.Equal(got, tt.steps) {
				t.Errorf("failed steps: %v, want %v\n%s", got, tt.steps, out)
			}
		})
	}
}

// TestHTMLCSSTailwindStylesheetMissing removes the stylesheet the tailwind
// setting names: only the toolchain step fails.
func TestHTMLCSSTailwindStylesheetMissing(t *testing.T) {
	t.Parallel()

	dir := htmlRepository(t, htmlProjects()["tailwind site"])
	git(t, dir, "rm", "-q", "css/app.css")

	if out, failed := runHTML(t, dir); !slices.Equal(failed, []string{"html-css toolchain"}) {
		t.Errorf("failed steps: %v, want html-css toolchain\n%s", failed, out)
	}
}

// TestHTMLCSSExceptions lifts a rule of each tool in the files an exception
// names, and nowhere else.
func TestHTMLCSSExceptions(t *testing.T) {
	t.Parallel()

	files := maps.Clone(htmlProjects()["static site"])
	files["agentic-kit.yaml"] = "html-css:\n  baseline: widely\n  exceptions:\n" +
		"    - rule: no-dup-id\n      files: [legacy/*.html]\n      why: The legacy pages are a vendor export the team does not edit.\n" +
		"    - rule: selector-type-no-unknown\n      files: [legacy/*.css]\n      why: The legacy stylesheet styles the vendor's custom tags.\n"
	files["legacy/page.html"] = strings.Replace(htmlPage, "<p>Hello.</p>", "<p id=\"content\">Hello.</p>", 1)
	files["legacy/vendor.css"] = "widget {\n  display: block;\n}\n"

	dir := htmlRepository(t, files)

	if out, failed := runHTML(t, dir); len(failed) > 0 {
		t.Fatalf("failed steps with the exceptions: %v\n%s", failed, out)
	}

	write(t, dir, "index.html", files["legacy/page.html"])
	write(t, dir, "css/site.css", files["legacy/vendor.css"])
	git(t, dir, "add", "-A")

	if out, failed := runHTML(t, dir); !slices.Equal(failed, []string{"stylelint", "html-validate"}) {
		t.Errorf("failed steps outside the exceptions' files: %v, want stylelint and html-validate\n%s", failed, out)
	}
}

// TestHTMLCSSFix formats the HTML and CSS, after which the check passes.
func TestHTMLCSSFix(t *testing.T) {
	t.Parallel()

	dir := htmlRepository(t, htmlProjects()["static site"])
	write(t, dir, "css/site.css", "a{color:red}\n")

	var out bytes.Buffer
	if err := run(t.Context(), []string{"fix"}, dir, &out); err != nil {
		t.Fatalf("kit fix: %v\n%s", err, out.String())
	}

	git(t, dir, "add", "-A")

	if printed, failed := runHTML(t, dir); len(failed) > 0 {
		t.Errorf("the check fails after kit fix: %v\n%s", failed, printed)
	}
}
