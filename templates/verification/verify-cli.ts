import { spawnSync } from "node:child_process";
import { mkdirSync, statSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";
import {
  FEATURE_MAP,
  selectFeatures,
  type BrowserProbe,
  type CliProbe,
  type FeatureProbe,
  type FeatureSpec,
  type HttpProbe,
} from "./feature-map.ts";

export type ProbeResult = {
  readonly featureId: string;
  readonly probeName: string;
  readonly kind: FeatureProbe["kind"];
  readonly ok: boolean;
  readonly durationMs: number;
  readonly detail: string;
  readonly artifactPath?: string;
};

export type VerificationSummary = {
  readonly generatedAt: string;
  readonly baseUrl: string;
  readonly dryRun: boolean;
  readonly total: number;
  readonly passed: number;
  readonly failed: number;
  readonly results: readonly ProbeResult[];
};

export type RunVerificationOptions = {
  readonly features?: readonly FeatureSpec[];
  readonly featureIds?: readonly string[];
  readonly baseUrl: string;
  readonly outDir: string;
  readonly dryRun?: boolean;
};

const DEFAULT_TIMEOUT_MS = 10_000;

async function runHttpProbe(
  featureId: string,
  probe: HttpProbe,
  baseUrl: string,
  outDir: string,
): Promise<ProbeResult> {
  const started = Date.now();
  const url = new URL(probe.path, baseUrl).toString();

  try {
    const response = await fetch(url, {
      method: probe.method,
      ...(probe.headers !== undefined ? { headers: probe.headers } : {}),
      ...(probe.body !== undefined ? { body: probe.body } : {}),
      signal: AbortSignal.timeout(probe.timeoutMs ?? DEFAULT_TIMEOUT_MS),
    });

    const bodyText = await response.text();
    const artifactPath = join(outDir, `${probe.name}.json`);
    writeFileSync(
      artifactPath,
      `${JSON.stringify({ url, status: response.status, body: bodyText }, null, 2)}\n`,
      "utf8",
    );

    const statusOk = response.status === probe.expectStatus;
    const bodyOk =
      probe.expectBodyIncludes === undefined || bodyText.includes(probe.expectBodyIncludes);
    const ok = statusOk && bodyOk;
    const detail = ok
      ? `HTTP ${String(response.status)}`
      : `expected status ${String(probe.expectStatus)} (got ${String(response.status)})${
          bodyOk ? "" : ` and body including ${JSON.stringify(probe.expectBodyIncludes)}`
        }`;

    return {
      featureId,
      probeName: probe.name,
      kind: probe.kind,
      ok,
      durationMs: Date.now() - started,
      detail,
      artifactPath,
    };
  } catch (error) {
    return {
      featureId,
      probeName: probe.name,
      kind: probe.kind,
      ok: false,
      durationMs: Date.now() - started,
      detail: error instanceof Error ? error.message : String(error),
    };
  }
}

function runCliProbe(featureId: string, probe: CliProbe, outDir: string): ProbeResult {
  const started = Date.now();
  const res = spawnSync(probe.command, probe.args, {
    encoding: "utf8",
    timeout: probe.timeoutMs ?? DEFAULT_TIMEOUT_MS,
  });

  const artifactPath = join(outDir, `${probe.name}.txt`);
  writeFileSync(artifactPath, `${res.stdout}${res.stderr}`, "utf8");

  const exitOk = res.status === probe.expectExitCode;
  const stdoutOk =
    probe.expectStdoutIncludes === undefined || res.stdout.includes(probe.expectStdoutIncludes);
  const ok = res.error === undefined && exitOk && stdoutOk;
  const detail = ok
    ? `exit ${String(res.status)}`
    : res.error !== undefined
      ? res.error.message
      : `expected exit ${String(probe.expectExitCode)} (got ${String(res.status)})`;

  return {
    featureId,
    probeName: probe.name,
    kind: probe.kind,
    ok,
    durationMs: Date.now() - started,
    detail,
    artifactPath,
  };
}

function runBrowserProbe(
  featureId: string,
  probe: BrowserProbe,
  baseUrl: string,
  outDir: string,
): ProbeResult {
  const started = Date.now();
  const screenshotPath = join(outDir, probe.screenshotFile);
  const targetUrl = new URL(probe.path, baseUrl).toString();

  const res = spawnSync(probe.command, probe.args, {
    encoding: "utf8",
    timeout: probe.timeoutMs ?? 30_000,
    env: {
      ...process.env,
      HEADLESS: "1",
      VERIFY_TARGET_URL: targetUrl,
      VERIFY_SCREENSHOT_PATH: screenshotPath,
    },
  });

  let screenshotSize = 0;
  try {
    screenshotSize = statSync(screenshotPath).size;
  } catch {
    screenshotSize = 0;
  }

  const ok = res.error === undefined && res.status === 0 && screenshotSize > 0;
  const detail = ok
    ? `screenshot ${String(screenshotSize)} bytes`
    : res.error !== undefined
      ? res.error.message
      : res.status !== 0
        ? `browser command exited ${String(res.status)}`
        : `missing or empty screenshot at ${screenshotPath}`;

  return {
    featureId,
    probeName: probe.name,
    kind: probe.kind,
    ok,
    durationMs: Date.now() - started,
    detail,
    artifactPath: screenshotPath,
  };
}

export async function runVerification(
  options: RunVerificationOptions,
): Promise<VerificationSummary> {
  const catalog = options.features ?? FEATURE_MAP;
  const selected = selectFeatures(catalog, options.featureIds ?? []);
  const dryRun = options.dryRun === true;
  const outDir = resolve(options.outDir);
  mkdirSync(outDir, { recursive: true });

  const results: ProbeResult[] = [];

  for (const feature of selected) {
    const featureDir = join(outDir, feature.id);
    mkdirSync(featureDir, { recursive: true });

    for (const probe of feature.probes) {
      if (dryRun) {
        results.push({
          featureId: feature.id,
          probeName: probe.name,
          kind: probe.kind,
          ok: true,
          durationMs: 0,
          detail: "dry-run (skipped execution)",
        });
        continue;
      }

      if (probe.kind === "http") {
        results.push(await runHttpProbe(feature.id, probe, options.baseUrl, featureDir));
      } else if (probe.kind === "cli") {
        results.push(runCliProbe(feature.id, probe, featureDir));
      } else {
        results.push(runBrowserProbe(feature.id, probe, options.baseUrl, featureDir));
      }
    }
  }

  const passed = results.filter((r) => r.ok).length;
  const summary: VerificationSummary = {
    generatedAt: new Date().toISOString(),
    baseUrl: options.baseUrl,
    dryRun,
    total: results.length,
    passed,
    failed: results.length - passed,
    results,
  };

  writeFileSync(join(outDir, "summary.json"), `${JSON.stringify(summary, null, 2)}\n`, "utf8");
  return summary;
}

async function main(): Promise<void> {
  const args = process.argv.slice(2);
  if (args.includes("--list")) {
    for (const feature of FEATURE_MAP) {
      console.log(`${feature.id}\t${feature.title}\t(${String(feature.probes.length)} probes)`);
    }
    return;
  }

  const featureIds: string[] = [];
  let baseUrl = process.env["VERIFY_BASE_URL"] ?? "http://127.0.0.1:3000";
  let outDir = ".verify-artifacts";
  let dryRun = false;

  for (const arg of args) {
    if (arg.startsWith("--feature=")) {
      featureIds.push(arg.slice("--feature=".length));
    } else if (arg.startsWith("--base-url=")) {
      baseUrl = arg.slice("--base-url=".length);
    } else if (arg.startsWith("--out=")) {
      outDir = arg.slice("--out=".length);
    } else if (arg === "--dry-run") {
      dryRun = true;
    }
  }

  const summary = await runVerification({ featureIds, baseUrl, outDir, dryRun });
  for (const result of summary.results) {
    const tag = result.ok ? "ok  " : "FAIL";
    console.log(
      `${tag}  ${result.featureId}/${result.probeName} (${result.kind}) — ${result.detail}`,
    );
  }

  if (summary.failed > 0) {
    process.exit(1);
  }
}

if (process.argv[1] !== undefined && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  await main();
}
