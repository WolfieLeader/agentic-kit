import { spawnSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import process from "node:process";
import { withSuiteLock } from "./suite-lock.ts";

type Step = {
  readonly name: string;
  readonly program: string;
  readonly args: readonly string[];
  readonly cwd?: string;
  readonly heavy?: boolean;
};

type VerifyOptions = {
  readonly full: boolean;
  readonly quiet: boolean;
  readonly baseRef: string;
};

function parseArgs(argv: readonly string[]): VerifyOptions {
  let full = false;
  let quiet = false;
  let baseRef = process.env["VERIFY_BASE"] ?? "origin/main";

  for (const arg of argv) {
    if (arg === "--full") {
      full = true;
    } else if (arg === "--quiet") {
      quiet = true;
    } else if (arg.startsWith("--base=")) {
      baseRef = arg.slice("--base=".length);
    }
  }

  return { full, quiet, baseRef };
}

function gitLines(gitArgs: readonly string[]): string[] {
  const res = spawnSync("git", gitArgs, { encoding: "utf8" });
  if (res.status !== 0) {
    return [];
  }
  return res.stdout
    .split("\n")
    .map((line) => line.trim())
    .filter((line) => line.length > 0);
}

function changedFiles(baseRef: string): string[] {
  const mergeBase = gitLines(["merge-base", baseRef, "HEAD"])[0];
  const tracked =
    mergeBase !== undefined
      ? gitLines(["diff", "--name-only", "--diff-filter=ACMR", mergeBase])
      : gitLines(["diff", "--name-only", "--diff-filter=ACMR", "HEAD"]);
  const untracked = gitLines(["ls-files", "--others", "--exclude-standard"]);
  return [...new Set([...tracked, ...untracked])];
}

function commandExists(name: string): boolean {
  const res = spawnSync("sh", ["-c", `command -v "$1" >/dev/null 2>&1`, "_", name]);
  return res.status === 0;
}

function hasPackageScript(scriptName: string): boolean {
  if (!existsSync("package.json")) {
    return false;
  }
  try {
    const pkg = JSON.parse(readFileSync("package.json", "utf8")) as {
      readonly scripts?: Readonly<Record<string, string>>;
    };
    return typeof pkg.scripts?.[scriptName] === "string";
  } catch {
    return false;
  }
}

function runStep(step: Step, quiet: boolean): boolean {
  if (!commandExists(step.program)) {
    console.error(`FAIL  ${step.name}\n  missing required tool: ${step.program}`);
    return false;
  }

  const res = spawnSync(step.program, step.args, {
    cwd: step.cwd ?? process.cwd(),
    encoding: "utf8",
    stdio: "pipe",
  });

  if (res.status !== 0) {
    console.error(`FAIL  ${step.name}`);
    const out = [res.stdout, res.stderr]
      .filter((chunk) => chunk.trim().length > 0)
      .join("\n");
    if (out.length > 0) {
      for (const line of out.trimEnd().split("\n")) {
        console.error(`  ${line}`);
      }
    }
    return false;
  }

  if (!quiet) {
    console.log(`ok    ${step.name}`);
  }
  return true;
}

function buildSteps(options: VerifyOptions): readonly Step[] {
  const files = options.full ? [] : changedFiles(options.baseRef);
  const matches = (re: RegExp): boolean => options.full || files.some((file) => re.test(file));
  const matchingFiles = (re: RegExp): string[] =>
    files.filter((file) => re.test(file) && existsSync(file));

  const steps: Step[] = [];

  if (commandExists("gitleaks")) {
    steps.push(
      options.full
        ? {
            name: "gitleaks",
            program: "gitleaks",
            args: ["git", "--no-banner", "--no-color", "--redact", "--ignore-gitleaks-allow"],
          }
        : {
            name: "gitleaks",
            program: "gitleaks",
            args: [
              "git",
              "--no-banner",
              "--no-color",
              "--redact",
              "--ignore-gitleaks-allow",
              `--log-opts=${options.baseRef}..HEAD`,
            ],
          },
    );
  }

  if (matches(/\.(?:md|mdx|txt)$/)) {
    const mdFiles = options.full ? gitLines(["ls-files", "*.md"]) : matchingFiles(/\.md$/);
    if (mdFiles.length > 0 && commandExists("lychee")) {
      steps.push({
        name: "lychee",
        program: "lychee",
        args: ["--offline", "--no-progress", "--include-fragments", ...mdFiles],
      });
    }

    const proseFiles = options.full
      ? gitLines(["ls-files", "*.md", "*.txt"])
      : matchingFiles(/\.(?:md|mdx|txt)$/);
    if (proseFiles.length > 0 && commandExists("typos")) {
      steps.push({
        name: "typos",
        program: "typos",
        args: ["--format", "brief", "--force-exclude", ...proseFiles],
      });
    }
  }

  if (matches(/(?:^\.githooks\/|\.(?:sh|bash)$)/)) {
    const shFiles = options.full
      ? [...gitLines(["ls-files", "*.sh"]), ...gitLines(["ls-files", ".githooks/*"])].filter((f) =>
          existsSync(f),
        )
      : matchingFiles(/(?:^\.githooks\/|\.(?:sh|bash)$)/);

    if (shFiles.length > 0) {
      steps.push(
        {
          name: "shellcheck",
          program: "shellcheck",
          args: ["--norc", "--color=never", ...shFiles],
        },
        {
          name: "shfmt",
          program: "shfmt",
          args: ["-d", ...shFiles],
        },
      );
    }
  }

  if (matches(/^\.github\/workflows\//)) {
    steps.push(
      {
        name: "actionlint",
        program: "actionlint",
        args: [],
      },
      {
        name: "zizmor",
        program: "zizmor",
        args: ["--offline", "--persona=auditor", "--no-ignores", "--strict-collection", ".github"],
      },
    );
  }

  if (existsSync("turbo.json") && matches(/(?:\.(?:ts|tsx|js|jsx|mjs|cjs|json)$|^pnpm-lock\.yaml$)/)) {
    const turboArgs = options.full
      ? ["exec", "turbo", "run", "typecheck", "lint", "test"]
      : ["exec", "turbo", "run", "typecheck", "lint", "test", "--affected"];
    steps.push({
      name: options.full ? "turbo (full)" : "turbo (affected)",
      program: "pnpm",
      args: turboArgs,
      heavy: options.full,
    });
  } else if (existsSync("package.json") && matches(/\.(?:ts|tsx|js|jsx|mjs|cjs|json)$/)) {
    for (const script of ["typecheck", "lint", "test"] as const) {
      if (hasPackageScript(script)) {
        steps.push({
          name: `pnpm ${script}`,
          program: "pnpm",
          args: ["run", script],
          heavy: script === "test" && options.full,
        });
      }
    }
  }

  return steps;
}

async function main(): Promise<void> {
  const options = parseArgs(process.argv.slice(2));
  const steps = buildSteps(options);
  const lightSteps = steps.filter((step) => step.heavy !== true);
  const heavySteps = steps.filter((step) => step.heavy === true);

  let failed = 0;

  for (const step of lightSteps) {
    if (!runStep(step, options.quiet)) {
      failed += 1;
    }
  }

  if (heavySteps.length > 0) {
    await withSuiteLock({ name: "verify-full" }, () => {
      for (const step of heavySteps) {
        if (!runStep(step, options.quiet)) {
          failed += 1;
        }
      }
    });
  }

  if (failed > 0) {
    console.error(`\nverify: ${String(failed)} of ${String(steps.length)} checks failed`);
    process.exit(1);
  }
}

await main();
