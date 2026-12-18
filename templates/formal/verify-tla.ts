import { spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, readdirSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { basename, dirname, join, resolve } from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

export type TlcCommand = {
  readonly program: string;
  readonly baseArgs: readonly string[];
};

const DEFAULT_JAR_LOCATIONS: readonly string[] = [
  "/usr/local/lib/tla2tools.jar",
  "/opt/homebrew/share/tla2tools.jar",
  "/usr/share/java/tla2tools.jar",
];

function commandExists(name: string): boolean {
  const res = spawnSync("sh", ["-c", `command -v "$1" >/dev/null 2>&1`, "_", name]);
  return res.status === 0;
}

export function resolveTlcCommand(env: Readonly<Record<string, string | undefined>> = process.env): TlcCommand | null {
  if (commandExists("tlc")) {
    return { program: "tlc", baseArgs: [] };
  }

  const jarCandidates = [
    ...(env["TLA2TOOLS_JAR"] !== undefined ? [env["TLA2TOOLS_JAR"]] : []),
    ...DEFAULT_JAR_LOCATIONS,
  ];
  const jarPath = jarCandidates.find((candidate) => candidate.length > 0 && existsSync(candidate));
  if (jarPath !== undefined && commandExists("java")) {
    return {
      program: "java",
      baseArgs: ["-XX:+UseParallelGC", "-cp", jarPath, "tlc2.TLC"],
    };
  }

  return null;
}

export function findTlaSpecs(dir: string): readonly string[] {
  return readdirSync(dir)
    .filter((entry) => entry.endsWith(".tla"))
    .sort()
    .map((entry) => join(dir, entry));
}

export function runTlcSpec(tlc: TlcCommand, specPath: string): { readonly ok: boolean; readonly output: string } {
  const cfgPath = specPath.replace(/\.tla$/, ".cfg");
  if (!existsSync(cfgPath)) {
    return { ok: false, output: `missing matching config file: ${cfgPath}` };
  }

  const metaDir = mkdtempSync(join(tmpdir(), "tlc-meta-"));
  try {
    const args = [
      ...tlc.baseArgs,
      "-workers",
      "auto",
      "-cleanup",
      "-metadir",
      metaDir,
      "-config",
      cfgPath,
      specPath,
    ];
    const res = spawnSync(tlc.program, args, {
      cwd: dirname(specPath),
      encoding: "utf8",
      stdio: "pipe",
    });
    const output = [res.stdout, res.stderr]
      .filter((chunk) => chunk.trim().length > 0)
      .join("\n");
    return { ok: res.status === 0, output };
  } finally {
    rmSync(metaDir, { recursive: true, force: true });
  }
}

function main(): void {
  const dirArg = process.argv.slice(2).find((arg) => arg.startsWith("--dir="));
  const targetDir = resolve(
    dirArg !== undefined ? dirArg.slice("--dir=".length) : dirname(fileURLToPath(import.meta.url)),
  );

  const specs = findTlaSpecs(targetDir);
  if (specs.length === 0) {
    console.error(`verify-tla: no *.tla specs found in ${targetDir}`);
    process.exit(1);
  }

  const tlc = resolveTlcCommand();
  if (tlc === null) {
    console.error(
      "verify-tla: TLC not found. Install `tlc` on PATH or set TLA2TOOLS_JAR=/path/to/tla2tools.jar with Java installed.",
    );
    process.exit(1);
  }

  let failed = 0;
  for (const spec of specs) {
    const result = runTlcSpec(tlc, spec);
    const label = basename(spec);
    if (result.ok) {
      console.log(`ok    tlc ${label}`);
    } else {
      failed += 1;
      console.error(`FAIL  tlc ${label}`);
      for (const line of result.output.trimEnd().split("\n")) {
        console.error(`  ${line}`);
      }
    }
  }

  if (failed > 0) {
    process.exit(1);
  }
}

if (process.argv[1] !== undefined && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  main();
}
