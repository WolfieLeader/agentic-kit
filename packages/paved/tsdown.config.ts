import { defineConfig } from "tsdown";

export default defineConfig({
  entry: {
    index: "src/index.ts",
    "oxlint/index": "src/oxlint/index.ts",
    "plugin/index": "src/plugin/index.ts",
    "oxfmt/index": "src/oxfmt/index.ts",
    "stylelint/index": "src/stylelint/index.ts",
    "html-validate/index": "src/html-validate/index.ts",
    "knip/index": "src/knip/index.ts",
  },
  format: ["esm"],
  dts: true,
  clean: true,
  fixedExtension: true,
  outDir: "dist",
  copy: [{ from: "src/tsconfig", to: "dist/tsconfig" }],
  deps: {
    neverBundle: [
      "oxlint",
      "oxfmt",
      "stylelint",
      "stylelint-plugin-use-baseline",
      "html-validate",
      "eslint-plugin-regexp",
      "knip",
      "tsrs",
    ],
  },
});
