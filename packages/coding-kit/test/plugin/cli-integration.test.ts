import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { afterAll, beforeAll, describe, expect, it } from "vitest";

import { codingKitRules } from "../../src/plugin/index.ts";

interface OxlintDiagnostic {
  readonly code: string;
  readonly message: string;
  readonly severity: string;
  readonly filename: string;
}

interface OxlintJsonOutput {
  readonly diagnostics: readonly OxlintDiagnostic[];
}

const packageRoot = resolve(fileURLToPath(new URL("../..", import.meta.url)));
const oxlintBin = join(packageRoot, "node_modules", ".bin", "oxlint");
const pluginEntry = join(packageRoot, "src", "plugin", "index.ts");

function runOxlint(configPath: string, targetFile: string): OxlintJsonOutput {
  try {
    const stdout = execFileSync(oxlintBin, ["--config", configPath, "--format", "json", targetFile], {
      encoding: "utf8",
      cwd: packageRoot,
    });
    return JSON.parse(stdout) as OxlintJsonOutput;
  } catch (err: unknown) {
    if (
      typeof err === "object" &&
      err !== null &&
      "stdout" in err &&
      typeof (err as { stdout: unknown }).stdout === "string"
    ) {
      return JSON.parse((err as { stdout: string }).stdout) as OxlintJsonOutput;
    }
    throw err;
  }
}

describe("oxlint CLI integration with coding-kit JS plugin", () => {
  let tempDir: string;
  let configPath: string;

  beforeAll(() => {
    tempDir = mkdtempSync(join(tmpdir(), "coding-kit-plugin-e2e-"));
    configPath = join(tempDir, ".oxlintrc.json");

    const rules: Record<string, "error"> = {};
    for (const ruleName of Object.keys(codingKitRules)) {
      rules[`coding-kit/${ruleName}`] = "error";
    }

    writeFileSync(
      configPath,
      JSON.stringify(
        {
          plugins: [],
          jsPlugins: [pluginEntry],
          rules,
        },
        null,
        2,
      ),
      "utf8",
    );
  });

  afterAll(() => {
    if (tempDir !== undefined) {
      rmSync(tempDir, { recursive: true, force: true });
    }
  });

  it("loads coding-kit plugin in real oxlint and flags all 20 rules with exact IDs", () => {
    const badFile = join(tempDir, "violations.tsx");
    writeFileSync(
      badFile,
      [
        'import { config } from "./config.ts";',
        'import { helper } from "./utils/format.ts";',
        "",
        'export const badDate = "2026-01-01T10:00";',
        "export let leakedCounter = 0;",
        "export const envVal = process.env.SECRET_KEY;",
        "export const badRe = new RegExp(envVal);",
        'export const badJson = JSON.parse("{}") as { ok: boolean };',
        "",
        "export async function runBad(db: any, users: any, c: any, sql: any, Effect: any, logger: any, expect: any, useEffect: any, setFullName: any, secret: string, expected: string, url: string) {",
        "  expect(config.port).toBe(8080);",
        "  await fetch(url);",
        "  if (secret === expected) { c.redirect(url); }",
        "  setTimeout(() => {}, 50);",
        "  await db.update(users).set({ active: false });",
        "  await db.transaction(async (tx: any) => { await db.insert(users).values({ id: 1 }); return tx; });",
        "  sql.raw(url);",
        "  Effect.map(Effect.flatMap(url, helper), helper);",
        "  Effect.try(() => JSON.parse(url));",
        '  console.log("debug");',
        "  logger.info(`user ${url}`);",
        "  try { helper(); } catch {}",
        "  useEffect(() => { setFullName(url); }, [url]);",
        '  return <meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1" />;',
        "}",
        "",
      ].join("\n"),
      "utf8",
    );

    const result = runOxlint(configPath, badFile);
    const reportedCodes = new Set(result.diagnostics.map((d) => d.code));

    for (const ruleName of Object.keys(codingKitRules)) {
      expect(
        reportedCodes.has(`coding-kit(${ruleName})`) || reportedCodes.has(`coding-kit/${ruleName}`),
        `Expected rule ${ruleName} in ${[...reportedCodes].join(", ")}`,
      ).toBe(true);
    }

    expect(result.diagnostics.length).toBeGreaterThanOrEqual(20);
  });

  it("reports zero false positives on clean code using safe patterns for all 20 rules", () => {
    const cleanFile = join(tempDir, "clean.tsx");
    writeFileSync(
      cleanFile,
      [
        'import { formatInvoice } from "./billing/invoice.ts";',
        "",
        'export const ISO_DATE = "2026-01-01T10:00:00Z";',
        "export const DEFAULT_CONFIG = { retries: 3, timeoutMs: 5000 };",
        "export const EMPTY_TAGS = [] as const;",
        'export const SAFE_RE = new RegExp("^[a-z]+$", "i");',
        "",
        "export async function runClean(db: any, users: any, eq: any, c: any, sql: any, Effect: any, logger: any, expect: any, useEffect: any, safeRedirectUrl: any, nextUrl: string, id: string) {",
        "  expect(formatInvoice(100)).toBe('$1.00');",
        "  await fetch('/api/health', { signal: AbortSignal.timeout(5000) });",
        "  const maxTokens = 4096;",
        "  if (maxTokens === 4096) { c.redirect(safeRedirectUrl(nextUrl)); }",
        "  await db.update(users).set({ active: true }).where(eq(users.id, id));",
        "  await db.delete(users).where(eq(users.id, id));",
        "  await db.transaction(async (tx: any) => { await tx.insert(users).values({ id }); });",
        '  const safeJson: unknown = JSON.parse("{}");',
        "  const q = sql`SELECT * FROM users WHERE id = ${id}`;",
        "  const prog = Effect.succeed(q).pipe(Effect.map(formatInvoice));",
        "  const parsed = Effect.try({ try: () => JSON.parse('{}'), catch: (cause) => new Error('parse', { cause }) });",
        '  logger.info({ id, prog, parsed, safeJson }, "request completed");',
        "  try { formatInvoice(1); } catch (err) { throw new Error('failed', { cause: err }); }",
        "  useEffect(() => { const onResize = () => logger.info('resized'); window.addEventListener('resize', onResize); return () => window.removeEventListener('resize', onResize); }, []);",
        '  return <meta name="viewport" content="width=device-width, initial-scale=1" />;',
        "}",
        "",
      ].join("\n"),
      "utf8",
    );

    const result = runOxlint(configPath, cleanFile);
    expect(result.diagnostics).toEqual([]);
  });
});
