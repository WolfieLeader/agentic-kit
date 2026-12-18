#!/usr/bin/env node
// Standalone GitHub Actions pin-parity checker from the GitHub Actions kit.
//
// Copy into your repository (for example scripts/check-pin-parity.ts) and run
// with Node 26+ (no dependencies required):
//   node scripts/check-pin-parity.ts [.github]
//
// What it checks across .github/workflows/*.y*ml and .github/actions/**/action.y*ml:
//   1. Every remote `uses: owner/repo[/path]@<ref>` is pinned to a full commit SHA
//      and every reference to the same `owner/repo` uses the exact same SHA and
//      version comment across all workflows and composite actions.
//   2. Every literal toolchain version input in a step `with:` block (for example
//      `go-version`, `node-version`, `python-version`, or `version` on a setup
//      action) uses the exact same version for that action across all workflows.
//   3. Every literal container `image:` reference for the same image repository uses
//      the exact same tag/digest across all workflows.

import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { basename, join, relative } from "node:path";
import process from "node:process";

type Occurrence = {
  readonly file: string;
  readonly line: number;
  readonly value: string;
  readonly detail?: string;
};

const COMMIT_SHA_RE = /^[0-9a-f]{40}(?:[0-9a-f]{24})?$/i;
const USES_RE = /^(\s*)(?:-\s+)?uses:\s*["']?([^"'\s#]+)["']?(?:\s+#\s*(.+?))?\s*$/;
const IMAGE_RE = /^\s*(?:-\s+)?image:\s*["']?([^"'\s#]+)["']?\s*(?:#.*)?$/;
const KEY_VAL_RE = /^(\s*)([A-Za-z0-9_-]+):\s*(.*?)\s*$/;
const VERSION_INPUT_RE = /^(?:version|[a-z0-9]+[-_]version)$/;

function collectFiles(root: string): string[] {
  const results: string[] = [];
  const workflowsDir = join(root, "workflows");
  if (existsSync(workflowsDir) && statSync(workflowsDir).isDirectory()) {
    for (const entry of readdirSync(workflowsDir).sort()) {
      const full = join(workflowsDir, entry);
      if (statSync(full).isFile() && /\.(?:yml|yaml)$/.test(entry)) {
        results.push(full);
      }
    }
  }

  const actionsDir = join(root, "actions");
  if (existsSync(actionsDir) && statSync(actionsDir).isDirectory()) {
    const walk = (dir: string): void => {
      for (const entry of readdirSync(dir).sort()) {
        const full = join(dir, entry);
        const st = statSync(full);
        if (st.isDirectory()) {
          walk(full);
        } else if (st.isFile() && /^action\.(?:yml|yaml)$/.test(basename(full))) {
          results.push(full);
        }
      }
    };
    walk(actionsDir);
  }

  return results;
}

function unquote(raw: string): string {
  const trimmed = raw.replace(/\s+#.*$/, "").trim();
  if (
    (trimmed.startsWith('"') && trimmed.endsWith('"')) ||
    (trimmed.startsWith("'") && trimmed.endsWith("'"))
  ) {
    return trimmed.slice(1, -1).trim();
  }
  return trimmed;
}

function record(map: Map<string, Occurrence[]>, key: string, occ: Occurrence): void {
  const list = map.get(key);
  if (list) {
    list.push(occ);
  } else {
    map.set(key, [occ]);
  }
}

function imageRepo(ref: string): string {
  const withoutDigest = ref.split("@")[0] ?? ref;
  const lastSlash = withoutDigest.lastIndexOf("/");
  const lastColon = withoutDigest.lastIndexOf(":");
  if (lastColon > lastSlash) {
    return withoutDigest.slice(0, lastColon);
  }
  return withoutDigest;
}

function parseFile(
  filePath: string,
  displayPath: string,
  actionPins: Map<string, Occurrence[]>,
  commentPins: Map<string, Occurrence[]>,
  toolchainPins: Map<string, Occurrence[]>,
  imagePins: Map<string, Occurrence[]>,
  errors: string[],
): void {
  const lines = readFileSync(filePath, "utf8").split(/\r?\n/);

  let activeStepIndent = -1;
  let activeAction = "";
  let withIndent = -1;

  for (let i = 0; i < lines.length; i += 1) {
    const lineNo = i + 1;
    const raw = lines[i] ?? "";
    const trimmed = raw.trim();
    if (trimmed === "" || trimmed.startsWith("#")) {
      continue;
    }

    const indent = raw.length - raw.trimStart().length;

    // Reset step/with tracking once indentation leaves the current block.
    if (withIndent >= 0 && indent <= withIndent) {
      withIndent = -1;
    }
    if (activeStepIndent >= 0 && indent < activeStepIndent) {
      activeStepIndent = -1;
      activeAction = "";
    }
    if (activeStepIndent >= 0 && indent === activeStepIndent && trimmed.startsWith("- ")) {
      activeStepIndent = -1;
      activeAction = "";
      withIndent = -1;
    }

    const usesMatch = USES_RE.exec(raw);
    if (usesMatch) {
      const ref = usesMatch[2] ?? "";
      const comment = (usesMatch[3] ?? "").trim();

      if (ref.startsWith("./") || ref.startsWith("$/")) {
        activeAction = "";
        withIndent = -1;
        continue;
      }

      if (ref.startsWith("docker://")) {
        const img = ref.slice("docker://".length);
        if (!img.includes("${{")) {
          record(imagePins, imageRepo(img), { file: displayPath, line: lineNo, value: img });
        }
        activeAction = "";
        withIndent = -1;
        continue;
      }

      const at = ref.lastIndexOf("@");
      if (at < 0) {
        errors.push(`${displayPath}:${lineNo}: remote uses "${ref}" has no @<sha> pin`);
        activeAction = "";
        continue;
      }

      const target = ref.slice(0, at);
      const pin = ref.slice(at + 1);
      const parts = target.split("/");
      const repo = parts.length >= 2 ? `${parts[0]}/${parts[1]}` : target;

      if (!COMMIT_SHA_RE.test(pin)) {
        errors.push(
          `${displayPath}:${lineNo}: action "${target}" is pinned to "${pin}", not a full commit SHA`,
        );
      }

      record(actionPins, repo, {
        file: displayPath,
        line: lineNo,
        value: pin.toLowerCase(),
        detail: target,
      });

      if (comment.length > 0) {
        const versionTag = comment.split(/\s+/)[0] ?? "";
        if (versionTag.length > 0) {
          record(commentPins, repo, {
            file: displayPath,
            line: lineNo,
            value: versionTag,
            detail: target,
          });
        }
      }

      // Track the enclosing step indent so a following `with:` block binds to this action.
      activeStepIndent = raw.trimStart().startsWith("- ") ? indent : Math.max(0, indent - 2);
      activeAction = target;
      withIndent = -1;
      continue;
    }

    if (activeAction !== "") {
      const kv = KEY_VAL_RE.exec(raw);
      if (kv) {
        const keyIndent = (kv[1] ?? "").length;
        const key = kv[2] ?? "";
        const val = kv[3] ?? "";

        if (key === "with" && val === "") {
          withIndent = keyIndent;
          continue;
        }

        if (withIndent >= 0 && keyIndent > withIndent && VERSION_INPUT_RE.test(key)) {
          const cleanVal = unquote(val);
          if (cleanVal.length > 0 && !cleanVal.includes("${{")) {
            record(toolchainPins, `${activeAction} (${key})`, {
              file: displayPath,
              line: lineNo,
              value: cleanVal,
            });
          }
          continue;
        }
      }
    }

    const imageMatch = IMAGE_RE.exec(raw);
    if (imageMatch) {
      const img = imageMatch[1] ?? "";
      if (img.length > 0 && !img.includes("${{")) {
        record(imagePins, imageRepo(img), { file: displayPath, line: lineNo, value: img });
      }
    }
  }
}

function checkParity(label: string, map: Map<string, Occurrence[]>, errors: string[]): void {
  for (const [key, list] of [...map.entries()].sort(([a], [b]) => a.localeCompare(b))) {
    const distinct = [...new Set(list.map((o) => o.value))];
    if (distinct.length <= 1) {
      continue;
    }
    const details = list.map((o) => `  ${o.file}:${o.line} -> ${o.value}`).join("\n");
    errors.push(`${label} drift for "${key}" (${distinct.length} different pins):\n${details}`);
  }
}

function main(): void {
  const targetDir = process.argv[2] ?? ".github";
  if (!existsSync(targetDir)) {
    console.error(`error: directory not found: ${targetDir}`);
    process.exit(1);
  }

  const files = collectFiles(targetDir);
  if (files.length === 0) {
    console.log(`ok: no workflow or action files found under ${targetDir}`);
    return;
  }

  const actionPins = new Map<string, Occurrence[]>();
  const commentPins = new Map<string, Occurrence[]>();
  const toolchainPins = new Map<string, Occurrence[]>();
  const imagePins = new Map<string, Occurrence[]>();
  const errors: string[] = [];

  for (const file of files) {
    const display = relative(process.cwd(), file) || file;
    parseFile(file, display, actionPins, commentPins, toolchainPins, imagePins, errors);
  }

  checkParity("action SHA", actionPins, errors);
  checkParity("action version comment", commentPins, errors);
  checkParity("toolchain version", toolchainPins, errors);
  checkParity("container image", imagePins, errors);

  if (errors.length > 0) {
    for (const err of errors) {
      console.error(err);
    }
    process.exit(1);
  }

  console.log(
    `ok: ${files.length} workflow/action files checked (${actionPins.size} actions, ${toolchainPins.size} toolchain pins, ${imagePins.size} images in parity)`,
  );
}

main();
