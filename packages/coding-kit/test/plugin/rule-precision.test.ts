import { execFileSync } from "node:child_process";
import { mkdirSync, mkdtempSync, realpathSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { RuleTester } from "oxlint/plugins-dev";
import { afterAll, beforeAll, describe, expect, it } from "vitest";

import { checkEffectiveConfig } from "../../src/oxlint/effective-config.ts";
import { defineCodingKitConfig } from "../../src/oxlint/index.ts";
import { isAllowedRelativePath, type RuleContext } from "../../src/plugin/ast.ts";
import plugin from "../../src/plugin/index.ts";

RuleTester.describe = describe;
RuleTester.it = it;

const tsTester = new RuleTester({
  languageOptions: {
    parserOptions: {
      lang: "ts",
    },
  },
});

function getRule(name: string) {
  const rule = plugin.rules[name];
  if (rule === undefined) throw new Error(`missing rule: ${name}`);
  return rule as unknown as Parameters<RuleTester["run"]>[1];
}

// #132: no-real-time-wait-in-tests flags Cloudflare Workers scheduler.wait() even with fake timers or aliases
tsTester.run("no-real-time-wait-in-tests (scheduler.wait #132)", getRule("no-real-time-wait-in-tests"), {
  valid: [
    "function t(scheduler: { wait: (ms: number) => Promise<void> }) { return scheduler.wait(1000); }",
    "const scheduler = { wait: () => Promise.resolve() }; scheduler.wait(100);",
  ],
  invalid: [
    {
      code: "async function t() { await scheduler.wait(1000); }",
      errors: [{ messageId: "realTimeWait", data: { name: "scheduler.wait" } }],
    },
    {
      code: "vi.useFakeTimers(); async function t() { await scheduler.wait(1000); }",
      errors: [{ messageId: "realTimeWait", data: { name: "scheduler.wait" } }],
    },
    {
      code: "async function t() { await globalThis.scheduler.wait(500); }",
      errors: [{ messageId: "realTimeWait", data: { name: "scheduler.wait" } }],
    },
    {
      code: "async function t() { await self.scheduler.wait(250); }",
      errors: [{ messageId: "realTimeWait", data: { name: "scheduler.wait" } }],
    },
    {
      code: "async function t() { const s = scheduler; await s.wait(250); }",
      errors: [{ messageId: "realTimeWait", data: { name: "scheduler.wait" } }],
    },
    {
      code: "async function t() { const { wait } = scheduler; await wait(250); }",
      errors: [{ messageId: "realTimeWait", data: { name: "scheduler.wait" } }],
    },
  ],
});

// #133: no-raw-sql-sinks ignores plain English error/assertion strings while blocking all SQLi sinks & builders
tsTester.run("no-raw-sql-sinks (English prose & assertions #133)", getRule("no-raw-sql-sinks"), {
  valid: [
    "const msg = `${name} failed: a failed CREATE INDEX CONCURRENTLY leaves an INVALID index`;",
    "const label = `app_role may delete from schema.${table}`;",
    "const err = new Error(`CREATE INDEX ${idx} failed during migration`);",
    "test(`DELETE FROM ${table} is denied for readonly role`, () => {});",
    "test.skip(`DELETE FROM ${table} is denied for readonly role`, () => {});",
    "it(`DROP TABLE ${table} requires owner role`, () => {});",
    "expect(res, `expected UPDATE ${table} SET status to reject`).toBe(false);",
    "expect.soft(res, `DELETE FROM ${table} should fail`).toBe(false);",
  ],
  invalid: [
    {
      code: "const q = `SELECT * FROM users WHERE id = ${userId}`;",
      errors: [{ messageId: "interpolatedSql" }],
    },
    {
      code: "const q = `\n  DELETE FROM sessions WHERE user_id = ${uid}\n`;",
      errors: [{ messageId: "interpolatedSql" }],
    },
    {
      code: "const q = `CREATE INDEX ${idxName} ON users (email)`;",
      errors: [{ messageId: "interpolatedSql" }],
    },
    {
      code: "const q = `WITH active AS (SELECT id FROM users) DELETE FROM sessions WHERE id = ${id}`;",
      errors: [{ messageId: "interpolatedSql" }],
    },
    {
      code: "const q = `BEGIN; DELETE FROM users WHERE id = ${id}`; db.query(q);",
      errors: [{ messageId: "interpolatedSql" }, { messageId: "interpolatedSql" }],
    },
    {
      code: "db.query(`(SELECT * FROM users WHERE id = ${id})` as string);",
      errors: [{ messageId: "interpolatedSql" }, { messageId: "interpolatedSql" }],
    },
    {
      code: "const q = `EXPLAIN ANALYZE SELECT * FROM users WHERE id = ${id}`;",
      errors: [{ messageId: "interpolatedSql" }],
    },
    {
      code: "test.run(`DELETE FROM users WHERE id = ${id}`);",
      errors: [{ messageId: "interpolatedSql" }],
    },
    {
      code: "db.expect(tx, `DELETE FROM users WHERE id = ${id}`);",
      errors: [{ messageId: "interpolatedSql" }],
    },
    {
      code: "await db.query(`SELECT ${col} FROM users`);",
      errors: [{ messageId: "interpolatedSql" }],
    },
    {
      code: "await db.execute(`-- comment\nUPDATE users SET name = ${name}`);",
      errors: [{ messageId: "interpolatedSql" }],
    },
  ],
});

// #134: no-sensitive-output exempts ONLY inline Cache API cache.put(key, new Response(token, ...)) while keeping env/req/error & non-cache .put checks strict
tsTester.run("no-sensitive-output (Cache API put #134)", getRule("no-sensitive-output"), {
  valid: [
    'await cache.put(cacheKey, new Response(providerJwt, { headers: { "cache-control": "max-age=3000" } }));',
    'await caches.default.put(cacheKey, new Response(accessToken, { headers: { "cache-control": "max-age=60" } }));',
    'await tokenCache.put(cacheKey, new Response(bearerToken, { headers: { "cache-control": "max-age=60" } }));',
    'await (await caches.open("auth")).put(cacheKey, new Response(providerJwt));',
  ],
  invalid: [
    {
      code: "function f() { return new Response(providerJwt); }",
      errors: [{ messageId: "sensitiveValue" }],
    },
    {
      code: "async function f() { const res = new Response(providerJwt); await cache.put(cacheKey, res); return res; }",
      errors: [{ messageId: "sensitiveValue" }],
    },
    {
      code: "async function f() { await cache.put(new Response(providerJwt), other); }",
      errors: [{ messageId: "sensitiveValue" }],
    },
    {
      code: "async function f() { await env.R2.put(cacheKey, new Response(providerJwt)); }",
      errors: [{ messageId: "sensitiveValue" }],
    },
    {
      code: "async function f() { await kv.put(cacheKey, new Response(providerJwt)); }",
      errors: [{ messageId: "sensitiveValue" }],
    },
    {
      code: "async function f() { await cache.put(cacheKey, new Response(env.API_SECRET)); }",
      errors: [{ messageId: "envSecret" }],
    },
    {
      code: "async function f() { await cache.put(cacheKey, new Response(err.message)); }",
      errors: [{ messageId: "errorResponse" }],
    },
    {
      code: "async function f() { await cache.put(cacheKey, Response.json({ env })); }",
      errors: [{ messageId: "wholeEnv" }],
    },
  ],
});

// #135: no-plain-secret-compare ignores non-secret status/outcome literals while flagging hardcoded/default credentials
tsTester.run("no-plain-secret-compare (status literals #135)", getRule("no-plain-secret-compare"), {
  valid: [
    'type TokenOutcome = "matched" | "expired" | "missing"; function isAccepted(token: TokenOutcome) { return token === "matched"; }',
    'if (token === "expired" || token === "missing") {}',
    'if (signature !== "valid") {}',
    'if (token === "revoked") {}',
    'if (secret === "not_found") {}',
    {
      code: 'if (token === "custom_state") {}',
      options: [{ allowLiterals: ["custom_state"] }],
    },
  ],
  invalid: [
    {
      code: 'if (user.password === "hunter2") {}',
      errors: [{ messageId: "plainCompare", data: { name: "password", operator: "===" } }],
    },
    {
      code: 'if (user.password === "admin") {}',
      errors: [{ messageId: "plainCompare", data: { name: "password", operator: "===" } }],
    },
    {
      code: 'if (user.password === "default") {}',
      errors: [{ messageId: "plainCompare", data: { name: "password", operator: "===" } }],
    },
    {
      code: 'if (user.password === "guest") {}',
      errors: [{ messageId: "plainCompare", data: { name: "password", operator: "===" } }],
    },
    {
      code: 'if (apiKey === "none") {}',
      errors: [{ messageId: "plainCompare", data: { name: "apiKey", operator: "===" } }],
    },
    {
      code: 'if (apiKey === "example-key") {}',
      errors: [{ messageId: "plainCompare", data: { name: "apiKey", operator: "===" } }],
    },
    {
      code: "if (token === expectedToken) {}",
      errors: [{ messageId: "plainCompare", data: { name: "token", operator: "===" } }],
    },
  ],
});

// #136: effect-error-channel allows intentional Effect.catchTag / catchTags fallback to Effect.succeed(undefined)
tsTester.run("effect-error-channel (catchTag undefined fallback #136)", getRule("effect-error-channel"), {
  valid: [
    'import { Effect } from "effect"; const cached = readEdgeCache(key).pipe(Effect.catchTag("CacheUnavailable", () => Effect.succeed(undefined)));',
    'import { Effect } from "effect"; const cached = Effect.catchTag(readEdgeCache(key), "CacheUnavailable", () => { return Effect.succeed(undefined); });',
    'import { Effect } from "effect"; const cached = readEdgeCache(key).pipe(Effect.catchTag("CacheUnavailable", () => Effect.succeed(null)));',
    'import { Effect } from "effect"; const cached = readEdgeCache(key).pipe(Effect.catchTags({ CacheUnavailable: () => Effect.succeed(undefined) }));',
  ],
  invalid: [
    {
      code: 'import { Effect } from "effect"; const silent = readEdgeCache(key).pipe(Effect.catchTag("CacheUnavailable", () => Effect.void));',
      errors: [{ messageId: "swallowedError", data: { method: "catchTag" } }],
    },
    {
      code: 'import { Effect } from "effect"; const silent = readEdgeCache(key).pipe(Effect.catchTag("CacheUnavailable", () => Effect.succeed(void 0)));',
      errors: [{ messageId: "swallowedError", data: { method: "catchTag" } }],
    },
    {
      code: 'import { Effect } from "effect"; const silent = readEdgeCache(key).pipe(Effect.catchTags({ DbError: () => Effect.void }));',
      errors: [{ messageId: "swallowedError", data: { method: "catchTags" } }],
    },
    {
      code: 'import { Effect } from "effect"; const silent = readEdgeCache(key).pipe(Effect.catchAll(() => Effect.succeed(undefined)));',
      errors: [{ messageId: "swallowedError", data: { method: "catchAll" } }],
    },
    {
      code: 'import { Effect } from "effect"; const silent = readEdgeCache(key).pipe(Effect.catch(() => Effect.succeed(undefined)));',
      errors: [{ messageId: "swallowedError", data: { method: "catch" } }],
    },
    {
      code: 'import { Effect } from "effect"; const silent = readEdgeCache(key).pipe(Effect.catchTag("CacheUnavailable", () => Effect.succeed()));',
      errors: [{ messageId: "swallowedError", data: { method: "catchTag" } }],
    },
  ],
});

// #137 + security audit: isAllowedRelativePath & checkEffectiveConfig guards
const packageRoot = resolve(fileURLToPath(new URL("../..", import.meta.url)));
const oxlintBin = join(packageRoot, "node_modules", ".bin", "oxlint");
const pluginEntry = join(packageRoot, "src", "plugin", "index.ts");

interface OxlintDiag {
  readonly code: string;
  readonly filename: string;
}

function runOxlintJson(configPath: string, files: readonly string[], cwd: string): readonly OxlintDiag[] {
  const args = ["--config", configPath, "--format", "json", ...files];
  try {
    const out = execFileSync(oxlintBin, args, { cwd, encoding: "utf8" });
    return (JSON.parse(out) as { readonly diagnostics: readonly OxlintDiag[] }).diagnostics;
  } catch (err: unknown) {
    if (typeof err === "object" && err !== null && "stdout" in err && typeof err.stdout === "string") {
      return (JSON.parse(err.stdout) as { readonly diagnostics: readonly OxlintDiag[] }).diagnostics;
    }
    throw err;
  }
}

describe("no-dynamic-member-write workspace-root allowPaths (#137)", () => {
  let rootDir = "";
  let pkgDir = "";
  let allowedFile = "";
  let deniedFile = "";

  beforeAll(() => {
    rootDir = realpathSync(mkdtempSync(join(tmpdir(), "ck-allow-paths-")));
    writeFileSync(join(rootDir, "pnpm-workspace.yaml"), "packages:\n  - apps/*\n", "utf8");
    pkgDir = join(rootDir, "apps", "web");
    mkdirSync(join(pkgDir, "src", "core", "dom"), { recursive: true });
    mkdirSync(join(pkgDir, "src", "features"), { recursive: true });
    allowedFile = join(pkgDir, "src", "core", "dom", "image.ts");
    deniedFile = join(pkgDir, "src", "features", "page.ts");
    writeFileSync(
      allowedFile,
      "export function apply(el: Record<string, unknown>, prop: string, val: unknown) { el[prop] = val; }\n",
      "utf8",
    );
    writeFileSync(
      deniedFile,
      "export function apply(el: Record<string, unknown>, prop: string, val: unknown) { el[prop] = val; }\n",
      "utf8",
    );
  });

  afterAll(() => {
    if (rootDir.length > 0) {
      rmSync(rootDir, { recursive: true, force: true });
    }
  });

  it("matches root-relative allowPaths when oxlint runs with cwd inside a workspace package", () => {
    const cfg = join(rootDir, "root-allow.oxlintrc.json");
    writeFileSync(
      cfg,
      JSON.stringify({
        plugins: [],
        jsPlugins: [pluginEntry],
        rules: {
          "coding-kit/no-dynamic-member-write": ["error", { allowPaths: ["apps/web/src/core/dom/"] }],
        },
      }),
      "utf8",
    );

    expect(runOxlintJson(cfg, ["src/core/dom/image.ts"], pkgDir)).toEqual([]);
    const denied = runOxlintJson(cfg, ["src/features/page.ts"], pkgDir);
    expect(denied).toHaveLength(1);
    expect(denied[0]?.code).toBe("coding-kit(no-dynamic-member-write)");
  });

  it("still matches cwd-relative allowPaths when oxlint runs from the package directory", () => {
    const cfg = join(rootDir, "cwd-allow.oxlintrc.json");
    writeFileSync(
      cfg,
      JSON.stringify({
        plugins: [],
        jsPlugins: [pluginEntry],
        rules: {
          "coding-kit/no-dynamic-member-write": ["error", { allowPaths: ["src/core/dom/"] }],
        },
      }),
      "utf8",
    );

    expect(runOxlintJson(cfg, ["src/core/dom/image.ts"], pkgDir)).toEqual([]);
  });

  it("rejects .. traversal and paths outside workspace root", () => {
    const makeCtx = (filename: string, cwd?: string): RuleContext => ({
      filename,
      ...(cwd !== undefined ? { cwd } : {}),
      sourceCode: { getText: () => "" },
      report: () => {},
    });

    expect(
      isAllowedRelativePath(makeCtx(join(pkgDir, "src/core/dom/../../features/page.ts"), pkgDir), ["src/core/dom"]),
    ).toBe(false);
    expect(isAllowedRelativePath(makeCtx("src/core/dom/../../features/page.ts"), ["src/core/dom"])).toBe(false);
    expect(isAllowedRelativePath(makeCtx("/tmp/evil.ts", pkgDir), ["tmp"])).toBe(false);
    expect(isAllowedRelativePath(makeCtx("/src/core/dom/evil.ts", pkgDir), ["src/core/dom"])).toBe(false);
  });

  it("rejects global allowLiterals on no-plain-secret-compare and catch-all allowPaths on no-dynamic-member-write in checkEffectiveConfig", () => {
    const cfg = defineCodingKitConfig({ layers: ["node", "service"] });
    const weakened = structuredClone(cfg) as unknown as Record<string, unknown>;
    (weakened["rules"] as Record<string, unknown>)["coding-kit/no-plain-secret-compare"] = [
      "error",
      { allowLiterals: ["prod-admin-key"] },
    ];
    const res1 = checkEffectiveConfig(weakened);
    expect(res1.ok).toBe(false);
    expect(res1.violations.some((v) => v.includes("allowLiterals"))).toBe(true);

    const weakened2 = structuredClone(cfg) as unknown as Record<string, unknown>;
    (weakened2["rules"] as Record<string, unknown>)["coding-kit/no-dynamic-member-write"] = [
      "error",
      { allowPaths: ["src/**"] },
    ];
    const res2 = checkEffectiveConfig(weakened2);
    expect(res2.ok).toBe(false);
    expect(res2.violations.some((v) => v.includes("coding-kit/no-dynamic-member-write"))).toBe(true);
  });
});
