import { execFileSync } from "node:child_process";
import { mkdtempSync, mkdirSync, readFileSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { afterAll, beforeAll, describe, expect, it } from "vitest";

import { checkEffectiveConfig } from "../src/oxlint/effective-config.ts";

const here = dirname(fileURLToPath(import.meta.url));
const pkgRoot = resolve(here, "..");
const binDir = join(pkgRoot, "node_modules", ".bin");

function runBin(
  bin: string,
  args: readonly string[],
  cwd: string,
): { readonly status: number; readonly output: string } {
  try {
    const stdout = execFileSync(join(binDir, bin), args, {
      cwd,
      encoding: "utf8",
      stdio: ["ignore", "pipe", "pipe"],
      env: {
        ...process.env,
        NODE_PATH: join(pkgRoot, "node_modules"),
      },
    });
    return { status: 0, output: stdout };
  } catch (err: unknown) {
    const e = err as { status?: number; stdout?: string; stderr?: string };
    return {
      status: e.status ?? 1,
      output: `${e.stdout ?? ""}\n${e.stderr ?? ""}`,
    };
  }
}

describe("end-to-end consumer monorepo proof", () => {
  let root = "";

  beforeAll(() => {
    root = mkdtempSync(join(tmpdir(), "coding-kit-consumer-e2e-"));

    // Pack with `npm pack` (matching the release workflow's exact packer) and extract into
    // consumer node_modules/coding-kit so tests exercise the exact published archive layout.
    const packDir = join(root, ".pack");
    mkdirSync(packDir, { recursive: true });
    const tgzName = execFileSync("npm", ["pack", "--silent", "--pack-destination", packDir], {
      cwd: pkgRoot,
      encoding: "utf8",
      env: {
        ...process.env,
        HOME: root,
        NPM_CONFIG_CACHE: join(root, ".npm-cache"),
        npm_config_userconfig: join(root, ".npmrc"),
      },
    })
      .trim()
      .split("\n")
      .pop();
    if (!tgzName) {
      throw new Error("npm pack did not output a tarball path");
    }
    const tgzPath = tgzName.startsWith("/") ? tgzName : join(packDir, tgzName);
    const installedKit = join(root, "node_modules", "coding-kit");
    mkdirSync(installedKit, { recursive: true });
    execFileSync("tar", ["-xzf", tgzPath, "--strip-components=1", "-C", installedKit]);
    rmSync(packDir, { recursive: true, force: true });

    writeFileSync(
      join(root, "package.json"),
      JSON.stringify({ name: "consumer-monorepo", private: true, type: "module" }, null, 2),
    );

    // 1. Workers + Effect + Service app
    const apiDir = join(root, "apps", "api", "src");
    mkdirSync(apiDir, { recursive: true });
    writeFileSync(
      join(root, "apps", "api", "oxlint.config.ts"),
      [
        'import { defineCodingKitConfig, override } from "coding-kit";',
        "export default defineCodingKitConfig({",
        '  layers: ["workers", "effect", "service"],',
        "  overrides: [",
        "    override({",
        '      files: ["src/config.ts"],',
        '      rules: { "coding-kit/env-only-in-config": "off" },',
        '      reason: "Dedicated config module reads environment variables once at startup.",',
        "    }),",
        "  ],",
        "});",
        "",
      ].join("\n"),
    );
    writeFileSync(
      join(apiDir, "config.ts"),
      [
        "declare const process: { readonly env: Readonly<Record<string, string | undefined>> };",
        "",
        "export function readApiBase(): string {",
        '  return process.env["API_BASE"] ?? "https://api.example.com";',
        "}",
        "",
      ].join("\n"),
    );
    writeFileSync(
      join(apiDir, "clean.ts"),
      [
        "export async function fetchStatus(url: string): Promise<number> {",
        '  const res = await fetch(url, { method: "HEAD", signal: AbortSignal.timeout(5000), redirect: "manual" });',
        "  return res.status;",
        "}",
        "",
        'export const RELEASE_AT = "2026-12-18T12:00:00Z";',
        "",
      ].join("\n"),
    );
    writeFileSync(
      join(apiDir, "flagged.ts"),
      [
        'export const BAD_DATE = new Date("2026-12-18T12:00");',
        "export async function badFetch(url: string): Promise<Response> {",
        "  return fetch(url);",
        "}",
        'export const badEnv = process.env["SECRET"];',
        "export function badDelete(db: { delete(t: unknown): unknown }, users: unknown): unknown {",
        "  return db.delete(users);",
        "}",
        "",
      ].join("\n"),
    );

    // 2. Web app (React + TanStack Start + Stylelint + html-validate + oxfmt)
    const webDir = join(root, "apps", "web", "src");
    mkdirSync(webDir, { recursive: true });
    writeFileSync(
      join(root, "apps", "web", "oxlint.config.ts"),
      [
        'import { defineCodingKitConfig } from "coding-kit";',
        "export default defineCodingKitConfig({",
        '  layers: ["browser", "react", "tanstackStart", "webApp"],',
        "});",
        "",
      ].join("\n"),
    );
    writeFileSync(
      join(webDir, "bad-viewport.tsx"),
      'export function Head(): unknown {\n  return <meta name="viewport" content="width=device-width, maximum-scale=1" />;\n}\n',
    );

    // 3. Library package extending coding-kit/tsconfig/*
    const libDir = join(root, "packages", "lib", "src");
    mkdirSync(libDir, { recursive: true });
    writeFileSync(
      join(root, "packages", "lib", "tsconfig.json"),
      JSON.stringify(
        {
          extends: [
            "../../node_modules/coding-kit/dist/tsconfig/base.json",
            "../../node_modules/coding-kit/dist/tsconfig/node.json",
            "../../node_modules/coding-kit/dist/tsconfig/library.json",
          ],
          compilerOptions: {
            rootDir: "src",
            outDir: "dist",
            types: [],
          },
          include: ["src/**/*.ts"],
        },
        null,
        2,
      ),
    );
    writeFileSync(
      join(libDir, "index.ts"),
      "export function add(a: number, b: number): number {\n  return a + b;\n}\n",
    );

    // 4. CLI app (Node + CLI) — proves console.log is permitted while interpolated logger calls still fail.
    const cliDir = join(root, "apps", "cli", "src");
    mkdirSync(cliDir, { recursive: true });
    writeFileSync(
      join(root, "apps", "cli", "oxlint.config.ts"),
      [
        'import { defineCodingKitConfig } from "coding-kit";',
        "export default defineCodingKitConfig({",
        '  layers: ["node", "cli"],',
        "});",
        "",
      ].join("\n"),
    );
    writeFileSync(
      join(cliDir, "main.ts"),
      ["export function runCli(name: string): void {", '  console.log("hello", name);', "}", ""].join("\n"),
    );

    // 5. Effect app extending coding-kit/tsconfig/effect.json — proves effect-tsgo tsrs catches floating Effects.
    symlinkSync(join(pkgRoot, "node_modules", "effect"), join(root, "node_modules", "effect"), "dir");
    const effectDir = join(root, "apps", "effect-app", "src");
    mkdirSync(effectDir, { recursive: true });
    writeFileSync(
      join(root, "apps", "effect-app", "tsconfig.json"),
      JSON.stringify(
        {
          extends: ["coding-kit/tsconfig/base.json", "coding-kit/tsconfig/effect.json"],
          include: ["src/**/*.ts"],
        },
        null,
        2,
      ),
    );
    writeFileSync(
      join(effectDir, "floating.ts"),
      [
        'import { Effect } from "effect";',
        "const save = (id: number) => Effect.succeed(id);",
        "export const program = Effect.gen(function* () {",
        "  save(1);",
        "  return yield* Effect.succeed(42);",
        "});",
        "",
      ].join("\n"),
    );
    writeFileSync(
      join(effectDir, "clean.ts"),
      [
        'import { Effect } from "effect";',
        "const save = (id: number) => Effect.succeed(id);",
        "export const program = Effect.gen(function* () {",
        "  yield* save(1);",
        "  return yield* Effect.succeed(42);",
        "});",
        "",
      ].join("\n"),
    );

    // 6. Synthetic Workers + tests app — verifies env-only-in-config lifts in tests, fires once per import in prod,
    //    and passes checkEffectiveConfig on oxlint --print-config.
    const workerSrc = join(root, "apps", "worker", "src");
    const workerTest = join(root, "apps", "worker", "test");
    mkdirSync(workerSrc, { recursive: true });
    mkdirSync(workerTest, { recursive: true });
    writeFileSync(
      join(root, "apps", "worker", "oxlint.config.ts"),
      [
        'import { defineCodingKitConfig } from "coding-kit";',
        "export default defineCodingKitConfig({",
        '  layers: ["workers", "service"],',
        '  paths: { config: ["src/config.ts"] },',
        "});",
        "",
      ].join("\n"),
    );
    writeFileSync(
      join(root, "apps", "worker", "tsconfig.json"),
      JSON.stringify(
        {
          extends: ["coding-kit/tsconfig/base.json", "coding-kit/tsconfig/workers.json"],
          include: ["src/**/*.ts", "test/**/*.ts", "worker-env.d.ts"],
        },
        null,
        2,
      ),
    );
    writeFileSync(
      join(root, "apps", "worker", "worker-env.d.ts"),
      'declare module "cloudflare:workers" {\n  export const env: { readonly DB: string; readonly CACHE: string };\n}\n',
    );
    writeFileSync(
      join(workerSrc, "config.ts"),
      'import { env } from "cloudflare:workers";\n\nexport const dbBinding: string = env.DB;\n',
    );
    writeFileSync(
      join(workerSrc, "handler.ts"),
      'import { env } from "cloudflare:workers";\n\nexport function readTwo(): readonly string[] {\n  return [env.DB, env.CACHE];\n}\n',
    );
    writeFileSync(
      join(workerTest, "worker.test.ts"),
      'import { env } from "cloudflare:workers";\n\nexport function seedTest(): readonly string[] {\n  return [env.DB, env.CACHE];\n}\n',
    );
  });

  afterAll(() => {
    if (root.length > 0) {
      rmSync(root, { recursive: true, force: true });
    }
  });

  it("passes clean API files and lifts env-only-in-config via override()", () => {
    const res = runBin(
      "oxlint",
      ["-c", "oxlint.config.ts", "src/config.ts", "src/clean.ts"],
      join(root, "apps", "api"),
    );
    expect(res.status, res.output).toBe(0);
  });

  it("catches all expected custom coding-kit/* violations in flagged API file", () => {
    const res = runBin("oxlint", ["-c", "oxlint.config.ts", "src/flagged.ts"], join(root, "apps", "api"));
    expect(res.status).not.toBe(0);
    expect(res.output).toContain("coding-kit(no-local-date-string)");
    expect(res.output).toContain("coding-kit(require-fetch-deadline)");
    expect(res.output).toContain("coding-kit(env-only-in-config)");
    expect(res.output).toContain("coding-kit(drizzle-write-needs-where)");
  });

  it("catches zoom lock violation in React web-app layer", () => {
    const res = runBin("oxlint", ["-c", "oxlint.config.ts", "src/bad-viewport.tsx"], join(root, "apps", "web"));
    expect(res.status).not.toBe(0);
    expect(res.output).toContain("coding-kit(no-zoom-lock)");
  });

  it("emits declarations for a library package extending coding-kit/tsconfig/{base,node,library}.json with tsrs (no TS5096)", () => {
    const res = runBin("tsrs", ["-p", "tsconfig.json"], join(root, "packages", "lib"));
    expect(res.status, res.output).toBe(0);
  });

  it("permits console.log in the CLI layer without contradicting coding-kit/structured-logs", () => {
    const res = runBin("oxlint", ["-c", "oxlint.config.ts", "src/main.ts"], join(root, "apps", "cli"));
    expect(res.status, res.output).toBe(0);
  });

  it("verifies effective oxlint --print-config output passes checkEffectiveConfig", () => {
    const res = runBin("oxlint", ["-c", "oxlint.config.ts", "--print-config"], join(root, "apps", "api"));
    expect(res.status, res.output).toBe(0);
    const printed = JSON.parse(res.output) as unknown;
    const checked = checkEffectiveConfig(printed);
    expect(checked.ok, checked.violations.join("\n")).toBe(true);
    expect(checked.exceptionCount).toBe(1);
  });

  it("catches a planted floating Effect via coding-kit/tsconfig/effect.json + effect-tsgo tsrs", () => {
    const appDir = join(root, "apps", "effect-app");
    const tsrsVer = runBin("tsrs", ["--version"], appDir);
    expect(tsrsVer.status, tsrsVer.output).toBe(0);
    expect(tsrsVer.output).toMatch(/\b7\./);

    const bad = runBin("effect-tsgo", ["tsrs", "--noEmit", "-p", "tsconfig.json"], appDir);
    expect(bad.status).not.toBe(0);
    expect(bad.output).toContain("floatingEffect");

    rmSync(join(appDir, "src", "floating.ts"));
    const good = runBin("effect-tsgo", ["tsrs", "--noEmit", "-p", "tsconfig.json"], appDir);
    expect(good.status, good.output).toBe(0);
  });

  it("allows cloudflare:workers env reads in Workers tests and paths.config while flagging prod imports once", () => {
    const workerDir = join(root, "apps", "worker");
    const clean = runBin("oxlint", ["-c", "oxlint.config.ts", "src/config.ts", "test/worker.test.ts"], workerDir);
    expect(clean.status, clean.output).toBe(0);

    const flagged = runBin("oxlint", ["-c", "oxlint.config.ts", "src/handler.ts", "--format=json"], workerDir);
    expect(flagged.status).not.toBe(0);
    const parsed = JSON.parse(flagged.output) as { diagnostics: { code: string }[] };
    const envHits = parsed.diagnostics.filter((d) => d.code === "coding-kit(env-only-in-config)");
    expect(envHits).toHaveLength(1);

    const printed = runBin("oxlint", ["-c", "oxlint.config.ts", "--print-config"], workerDir);
    expect(printed.status, printed.output).toBe(0);
    const checked = checkEffectiveConfig(JSON.parse(printed.output));
    expect(checked.ok, checked.violations.join("\n")).toBe(true);
  });

  it("preserves every scope and overlapping boundary restriction (domainPurity + coreOnlyImports + boundaries) in real oxlint", () => {
    const monoDir = join(root, "mono-overlap");
    mkdirSync(join(monoDir, "apps", "web", "src", "core"), { recursive: true });
    mkdirSync(join(monoDir, "apps", "server", "src", "domain"), { recursive: true });
    mkdirSync(join(monoDir, "apps", "server", "src", "features", "billing"), { recursive: true });

    writeFileSync(
      join(monoDir, "oxlint.config.ts"),
      [
        'import { boundaries, coreOnlyImports, defineCodingKitConfig, domainPurity } from "coding-kit";',
        "",
        "export default defineCodingKitConfig({",
        "  scopes: [",
        '    { files: ["apps/web/**"], layers: ["browser", "react", "webApp"] },',
        '    { files: ["apps/server/**"], layers: ["workers", "effect", "service"] },',
        "  ],",
        "  overrides: [",
        '    domainPurity({ files: ["apps/server/src/domain/**/*.ts"], extraBannedImports: ["^drizzle-orm"] }),',
        '    coreOnlyImports({ files: ["apps/*/src/**/*.{ts,tsx}"], excludeFiles: ["apps/*/src/core/**"] }),',
        "    ...boundaries([",
        "      {",
        '        files: ["apps/server/src/features/billing/**/*.ts"],',
        '        disallow: ["^\\\\.\\\\./auth/internal/"],',
        '        message: "Billing must not import auth internals directly.",',
        "      },",
        "    ]),",
        "  ],",
        "});",
        "",
      ].join("\n"),
    );

    // 1. Web non-core file: MUST keep web scope's `zod` -> `zod/mini` ban AND enforce coreOnlyImports (`pg`).
    writeFileSync(
      join(monoDir, "apps", "web", "src", "page.tsx"),
      ['import { z } from "zod";', 'import { Pool } from "pg";', "export const out = [z, Pool];", ""].join("\n"),
    );
    // 2. Web core file: exempt from coreOnlyImports (`pg`), STILL enforces web scope's `zod` ban.
    writeFileSync(join(monoDir, "apps", "web", "src", "core", "db.ts"), ['export { Pool } from "pg";', ""].join("\n"));
    // 3. Domain file: matches BOTH domainPurity (`drizzle-orm`, `node:fs`) AND coreOnlyImports (`pg`).
    writeFileSync(
      join(monoDir, "apps", "server", "src", "domain", "price.ts"),
      [
        'import { readFileSync } from "node:fs";',
        'import { eq } from "drizzle-orm";',
        'import { Pool } from "pg";',
        "export const out = [readFileSync, eq, Pool];",
        "",
      ].join("\n"),
    );
    // 4. Billing feature file: matches BOTH boundaries (`../auth/internal/x`) AND coreOnlyImports (`pg`).
    writeFileSync(
      join(monoDir, "apps", "server", "src", "features", "billing", "query.ts"),
      [
        'import { secret } from "../auth/internal/secret.ts";',
        'import { Pool } from "pg";',
        "export const out = [secret, Pool];",
        "",
      ].join("\n"),
    );

    const webRes = runBin("oxlint", ["-c", "oxlint.config.ts", "--format=json", "apps/web/src/page.tsx"], monoDir);
    expect(webRes.status).not.toBe(0);
    const webDiags = (JSON.parse(webRes.output) as { diagnostics: { code: string; message: string; help?: string }[] })
      .diagnostics;
    expect(
      webDiags.some(
        (d) =>
          d.code === "eslint(no-restricted-imports)" &&
          d.message.includes("'zod'") &&
          (d.message.includes("zod/mini") || (d.help ?? "").includes("zod/mini")),
      ),
      JSON.stringify(webDiags, null, 2),
    ).toBe(true);
    expect(webDiags.some((d) => d.code === "coding-kit(import-boundaries)" && d.message.includes("`pg`"))).toBe(true);

    const coreRes = runBin("oxlint", ["-c", "oxlint.config.ts", "--format=json", "apps/web/src/core/db.ts"], monoDir);
    expect(coreRes.status, coreRes.output).toBe(0);

    const domainRes = runBin(
      "oxlint",
      ["-c", "oxlint.config.ts", "--format=json", "apps/server/src/domain/price.ts"],
      monoDir,
    );
    expect(domainRes.status).not.toBe(0);
    const domainDiags = (JSON.parse(domainRes.output) as { diagnostics: { code: string; message: string }[] })
      .diagnostics;
    expect(domainDiags.some((d) => d.code === "coding-kit(import-boundaries)" && d.message.includes("`node:fs`"))).toBe(
      true,
    );
    expect(
      domainDiags.some((d) => d.code === "coding-kit(import-boundaries)" && d.message.includes("`drizzle-orm`")),
    ).toBe(true);
    expect(domainDiags.some((d) => d.code === "coding-kit(import-boundaries)" && d.message.includes("`pg`"))).toBe(
      true,
    );

    const billingRes = runBin(
      "oxlint",
      ["-c", "oxlint.config.ts", "--format=json", "apps/server/src/features/billing/query.ts"],
      monoDir,
    );
    expect(billingRes.status).not.toBe(0);
    const billingDiags = (JSON.parse(billingRes.output) as { diagnostics: { code: string; message: string }[] })
      .diagnostics;
    expect(
      billingDiags.some(
        (d) => d.code === "coding-kit(import-boundaries)" && d.message.includes("`../auth/internal/secret.ts`"),
      ),
    ).toBe(true);
    expect(billingDiags.some((d) => d.code === "coding-kit(import-boundaries)" && d.message.includes("`pg`"))).toBe(
      true,
    );

    const printed = runBin("oxlint", ["-c", "oxlint.config.ts", "--print-config"], monoDir);
    expect(printed.status, printed.output).toBe(0);
    const checked = checkEffectiveConfig(JSON.parse(printed.output));
    expect(checked.ok, checked.violations.join("\n")).toBe(true);
  });

  it("bundles adopt-coding-kit and kit-feedback skills in the packed tarball in sync with repo skills/", () => {
    const repoRoot = resolve(pkgRoot, "../..");
    const installedKit = join(root, "node_modules", "coding-kit");
    for (const skill of ["adopt-coding-kit", "kit-feedback"] as const) {
      const packagedSkill = readFileSync(join(installedKit, "skills", skill, "SKILL.md"), "utf8");
      const sourceSkill = readFileSync(join(repoRoot, "skills", skill, "SKILL.md"), "utf8");
      expect(packagedSkill).toBe(sourceSkill);
    }
  });
});
