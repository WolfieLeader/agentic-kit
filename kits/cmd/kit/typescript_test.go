package main

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	ts "github.com/WolfieLeader/agentic-kit/kits/typescript"
)

// tsSteps are the TypeScript kit's steps, and the sync they start from.
func tsSteps() []string {
	return []string{"kit sync", "typescript toolchain", "oxfmt", "oxlint", "type check", "vitest"}
}

const tsWorkspace = `minimumReleaseAge: 1440
minimumReleaseAgeStrict: true
trustPolicy: no-downgrade
strictDepBuilds: true
dangerouslyAllowAllBuilds: false
blockExoticSubdeps: true
verifyDepsBeforeRun: error
savePrefix: ""
engineStrict: true
`

// tsManifest is a root package.json with the kit's packages and the given
// ones, in oxfmt's format: oxfmt sorts the packages by name.
func tsManifest(dependencies, dev map[string]string) string {
	dev = maps.Clone(dev)
	maps.Copy(dev, map[string]string{"oxfmt": "0.83.0", "oxlint": "1.98.0", "tsrs": "7.1.0-rc.4", "vitest": "5.1.2"})

	list := func(packages map[string]string) string {
		if len(packages) == 0 {
			return "{}"
		}

		lines := make([]string, 0, len(packages))
		for _, name := range slices.Sorted(maps.Keys(packages)) {
			lines = append(lines, "    \""+name+"\": \""+packages[name]+"\"")
		}

		return "{\n" + strings.Join(lines, ",\n") + "\n  }"
	}

	return "{\n  \"name\": \"app\",\n  \"private\": true,\n  \"type\": \"module\",\n" +
		"  \"dependencies\": " + list(dependencies) + ",\n  \"devDependencies\": " + list(dev) + ",\n" +
		"  \"packageManager\": \"pnpm@12.29.0\"\n}\n"
}

// tsProjects are projects that pass every TypeScript step, one for each
// layer the kit has outside the UI.
func tsProjects() map[string]map[string]string {
	common := map[string]string{
		"pnpm-workspace.yaml": tsWorkspace,
		"tsconfig.json":       "{\n  \"extends\": \"./tsconfig.kit.json\",\n  \"include\": [\"src\"]\n}\n",
		".gitignore":          "node_modules\n",
	}

	project := func(kit, manifest string, files map[string]string) map[string]string {
		all := maps.Clone(common)
		maps.Copy(all, files)
		all["agentic-kit.yaml"] = kit
		all["package.json"] = manifest

		return all
	}

	effect := tsManifest(map[string]string{"effect": "4.2.1"}, map[string]string{"@effect/tsgo": "0.78.0", "@types/node": "26.6.12"})
	plainNode := tsManifest(nil, map[string]string{"@types/node": "26.6.12"})

	return map[string]map[string]string{
		"effect node service": project("typescript:\n  runtime: node\n  style: effect\n  role: service\n", effect, map[string]string{
			"src/add.ts": "import { Effect } from \"effect\";\n\n" +
				"export const add = (a: number, b: number): Effect.Effect<number> => Effect.succeed(a + b);\n",
			"src/add.test.ts": "import { Effect } from \"effect\";\nimport { expect, test } from \"vitest\";\n\nimport { add } from \"./add.ts\";\n\n" +
				"test(\"add sums\", async () => {\n  expect(await Effect.runPromise(add(1, 2))).toBe(3);\n});\n",
		}),
		"effect node cli": project("typescript:\n  runtime: node\n  style: effect\n  role: cli\n", effect, map[string]string{
			"src/greet.ts": "import { Effect } from \"effect\";\n\n" +
				"export const greet = (name: string): Effect.Effect<string> => Effect.succeed(`hello ${name}`);\n",
			"src/greet.test.ts": "import { Effect } from \"effect\";\nimport { expect, test } from \"vitest\";\n\nimport { greet } from \"./greet.ts\";\n\n" +
				"test(\"greet names\", async () => {\n  expect(await Effect.runPromise(greet(\"kit\"))).toBe(\"hello kit\");\n});\n",
		}),
		"plain node library": project("typescript:\n  runtime: node\n  style: plain\n  role: library\n", plainNode, map[string]string{
			"src/add.ts": "/** Adds two numbers. */\nexport function add(a: number, b: number): number {\n  return a + b;\n}\n",
			"src/add.test.ts": "import { expect, test } from \"vitest\";\n\nimport { add } from \"./add.ts\";\n\n" +
				"test(\"add sums\", () => {\n  expect(add(1, 2)).toBe(3);\n});\n",
		}),
		"plain workers service": project("typescript:\n  runtime: workers\n  style: plain\n  role: service\n",
			tsManifest(nil, map[string]string{"wrangler": "4.173.1"}), map[string]string{
				// wrangler types writes this file from the Worker's configuration.
				"worker-configuration.d.ts": "interface Env {}\ninterface ExportedHandler<E> { fetch(request: Request, env: E): Response }\n" +
					"declare class Request { readonly url: string; constructor(url: string) }\n" +
					"declare class Response { constructor(body: string); text(): Promise<string> }\n",
				"src/index.ts": "export default {\n  fetch: (request) => new Response(`saw ${request.url}`),\n} satisfies ExportedHandler<Env>;\n",
				"src/index.test.ts": "import { expect, test } from \"vitest\";\n\nimport worker from \"./index\";\n\n" +
					"test(\"fetch answers\", async () => {\n  const response = worker.fetch(new Request(\"https://example.com/\"));\n" +
					"  expect(await response.text()).toBe(\"saw https://example.com/\");\n});\n",
			}),
	}
}

// tsRepository is repository for a TypeScript project, with the tools the
// kit pins installed: CI installs them in kits/typescript/testdata/tools
// before the tests.
func tsRepository(t *testing.T, files map[string]string) string {
	t.Helper()

	modules, err := filepath.Abs(filepath.Join("..", "..", "typescript", "testdata", "tools", "node_modules"))
	if err == nil {
		_, err = os.Stat(modules)
	}

	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("the TypeScript tools are not installed: %v", err)
		}

		t.Skip("the TypeScript tools are not installed: run pnpm install --frozen-lockfile in kits/typescript/testdata/tools")
	}

	dir := repository(t, ".", files)
	if err = os.Symlink(modules, filepath.Join(dir, "node_modules")); err != nil {
		t.Fatalf("link the tools: %v", err)
	}

	return dir
}

// runTS runs the TypeScript steps over the project and returns what they
// printed and the steps that failed.
func runTS(t *testing.T, dir string) (string, []string) {
	t.Helper()

	c, err := newChecker(t.Context(), dir, false, false)
	if err != nil {
		t.Fatalf("read the repository: %v", err)
	}

	var out bytes.Buffer

	err = c.run(t.Context(), only(tsSteps()...), &out)
	if failed := failures(out.String()); (err != nil) != (len(failed) > 0) {
		t.Errorf("the run returned %v, and the steps that failed are %v", err, failed)
	}

	return out.String(), failures(out.String())
}

// TestTypeScriptCheckPasses runs the whole check over a project of each
// layer. Every TypeScript step must have had something to check.
func TestTypeScriptCheckPasses(t *testing.T) {
	t.Parallel()

	for name, files := range tsProjects() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dir := tsRepository(t, files)

			var out bytes.Buffer
			if err := run(t.Context(), []string{"check"}, dir, &out); err != nil {
				t.Fatalf("kit check: %v\n%s", err, out.String())
			}

			for _, stepName := range tsSteps() {
				if !strings.Contains(out.String(), "ok    "+stepName+"\n") {
					t.Errorf("%s did not pass:\n%s", stepName, out.String())
				}
			}
		})
	}
}

// TestTypeScriptCheckFindsEachDefect plants one defect at a time in the
// Effect service. The steps that own it must fail, and no other.
func TestTypeScriptCheckFindsEachDefect(t *testing.T) {
	t.Parallel()

	base := tsProjects()["effect node service"]
	manifest := base["package.json"]

	tests := []struct {
		name, file, content string
		steps               []string
	}{
		{"edited configuration", ".oxlintrc.json", ts.ConfigMarker + "\n{}\n", []string{"kit sync"}},
		{"refused tool file", ".prettierrc", "{}\n", []string{"typescript toolchain"}},
		{"refused package", "package.json", strings.Replace(manifest, "    \"oxfmt\"", "    \"eslint\": \"10.0.0\",\n    \"oxfmt\"", 1), []string{"typescript toolchain"}},
		{"refused scope", "package.json", strings.Replace(manifest, "    \"@effect/tsgo\"", "    \"@biomejs/biome\": \"3.0.0\",\n    \"@effect/tsgo\"", 1), []string{"typescript toolchain"}},
		{"refused by a pick", "package.json", strings.Replace(manifest, "  \"dependencies\": {\n", "  \"dependencies\": {\n    \"axios\": \"2.0.0\",\n", 1), []string{"typescript toolchain"}},
		{"range for a pin", "package.json", strings.Replace(manifest, "\"vitest\": \"5.1.2\"", "\"vitest\": \"^5.1.2\"", 1), []string{"typescript toolchain"}},
		{"another pnpm", "package.json", strings.Replace(manifest, "pnpm@12.29.0", "pnpm@11.0.0", 1), []string{"typescript toolchain"}},
		{"pnpm setting missing", "pnpm-workspace.yaml", strings.Replace(tsWorkspace, "trustPolicy: no-downgrade\n", "", 1), []string{"typescript toolchain"}},
		{"loosened compiler option", "tsconfig.json", "{\n  \"extends\": \"./tsconfig.kit.json\",\n  \"compilerOptions\": { \"noUncheckedIndexedAccess\": false },\n  \"include\": [\"src\"]\n}\n", []string{"typescript toolchain"}},
		// Without the kit's options, the relative imports of .ts files fail too.
		{"tsconfig of its own", "tsconfig.json", "{\n  // The project's own settings.\n  \"include\": [\"src\"]\n}\n", []string{"typescript toolchain", "type check"}},
		{"lint disable comment", "src/roll.ts", "// oxlint-disable-next-line no-restricted-properties\nexport const roll = (): number => Math.random();\n", []string{"typescript toolchain"}},
		{"unformatted code", "src/one.ts", "export const one=1\n", []string{"oxfmt"}},
		{"banned property", "src/roll.ts", "export const roll = (): number => Math.random();\n", []string{"oxlint"}},
		{"floating promise", "src/later.ts", "export function later(): void {\n  Promise.reject(new Error(\"lost\"));\n}\n", []string{"oxlint"}},
		{"files without the kit's types", "tsconfig.json", "{\n  \"extends\": \"./tsconfig.kit.json\",\n  \"files\": [\"src/add.ts\", \"src/add.test.ts\"]\n}\n", []string{"typescript toolchain"}},
		{"second way", "src/parse.ts", "export const parseV2 = (text: string): number => Number(text);\n", []string{"oxlint"}},
		{"date string with no offset", "src/start.ts", "export const start = new Date(\"2026-01-01T09:00\");\n", []string{"oxlint"}},
		{"deprecated tag", "src/old.ts", "/** @deprecated Use add. */\nexport const plus = (a: number, b: number): number => a + b;\n", []string{"oxlint"}},
		{"export named Old", "src/sum.ts", "export const sumOld = (a: number, b: number): number => a + b;\n", []string{"oxlint"}},
		{"assertion on a constant", "src/add.test.ts", strings.Replace(base["src/add.test.ts"], "  expect(await", "  expect(1).toBe(1);\n  expect(await", 1), []string{"oxlint"}},
		{"local time", "src/hour.ts", "export const hour = (at: Date): number => at.getHours();\n", []string{"oxlint"}},
		{"type error", "src/count.ts", "export const count: number = \"one\";\n", []string{"type check"}},
		{"floating Effect", "src/log.ts", "import { Effect } from \"effect\";\n\nexport const log = Effect.gen(function* () {\n  Effect.log(\"lost\");\n  yield* Effect.void;\n});\n", []string{"type check"}},
		{"skipped test", "src/add.test.ts", strings.Replace(base["src/add.test.ts"], "test(", "test.skip(", 1), []string{"oxlint", "vitest"}},
		{"skipped suite", "src/add.test.ts", strings.Replace(strings.Replace(base["src/add.test.ts"], "{ expect, test }", "{ describe, expect, test }", 1), "test(\"add sums\", async () => {\n  expect(await Effect.runPromise(add(1, 2))).toBe(3);\n});\n", "describe.skip(\"add\", () => {\n  test(\"sums\", async () => {\n    expect(await Effect.runPromise(add(1, 2))).toBe(3);\n  });\n});\n", 1), []string{"oxlint", "vitest"}},
		{"test file outside the run", "vitest.config.ts", "import { defineConfig } from \"vitest/config\";\n\nexport default defineConfig({ test: { include: [\"src/**/*.test.ts\"] } });\n", []string{"vitest"}},
		{"no tests", "src/add.test.ts", "", []string{"vitest"}},
	}

	// Files a defect adds beside its own.
	also := map[string]map[string]string{
		"test file outside the run": {"scripts/sum.test.ts": "import { expect, test } from \"vitest\";\n\ntest(\"sum\", () => {\n  expect([1, 2].length).toBe(2);\n});\n"},
	}

	// What a defect's step must say, where another failure could pass for it.
	said := map[string]string{
		"skipped suite":             "vitest skipped 1 tests",
		"test file outside the run": "vitest ran no test of these files",
		"no tests":                  "No test files found",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := tsRepository(t, base)

			if tt.content == "" {
				if err := os.Remove(filepath.Join(dir, tt.file)); err != nil {
					t.Fatalf("remove %s: %v", tt.file, err)
				}
			} else {
				write(t, dir, tt.file, tt.content)
			}

			for name, content := range also[tt.name] {
				write(t, dir, name, content)
			}

			git(t, dir, "add", "-A")

			out, got := runTS(t, dir)
			if !slices.Equal(got, tt.steps) {
				t.Errorf("failed steps: %v, want %v\n%s", got, tt.steps, out)
			}

			if !strings.Contains(out, said[tt.name]) {
				t.Errorf("the run does not say %q:\n%s", said[tt.name], out)
			}
		})
	}
}

// TestTypeScriptFix formats the code and fixes what oxlint can, after which
// the check passes.
func TestTypeScriptFix(t *testing.T) {
	t.Parallel()

	dir := tsRepository(t, tsProjects()["plain node library"])
	write(t, dir, "src/one.ts", "/** One. */\nexport const one=1\n")

	var out bytes.Buffer
	if err := run(t.Context(), []string{"fix"}, dir, &out); err != nil {
		t.Fatalf("kit fix: %v\n%s", err, out.String())
	}

	git(t, dir, "add", "-A")

	if printed, failed := runTS(t, dir); len(failed) > 0 {
		t.Errorf("the check fails after kit fix: %v\n%s", failed, printed)
	}
}

func TestWithoutComments(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"{\"a\": 1}":                                         "{\"a\": 1}",
		"{\n  // note\n  \"a\": [1, 2,],\n}":                 "{\n  \n  \"a\": [1, 2]\n}",
		"{\"url\": \"https://x/*y*/\", /* gone */ \"b\": 2}": "{\"url\": \"https://x/*y*/\",  \"b\": 2}",
		"{\"q\": \"say \\\"// not a comment\\\"\"}":          "{\"q\": \"say \\\"// not a comment\\\"\"}",
	}

	for in, want := range tests {
		if got := string(withoutComments([]byte(in))); got != want {
			t.Errorf("withoutComments(%q) = %q, want %q", in, got, want)
		}
	}
}
