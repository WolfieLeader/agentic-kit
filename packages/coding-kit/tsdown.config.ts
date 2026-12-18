import { defineConfig } from "tsdown";

export default defineConfig({
  entry: {
    index: "src/index.ts",
    "plugin/index": "src/plugin/index.ts",
  },
  format: ["esm"],
  dts: true,
  clean: true,
  fixedExtension: true,
  outDir: "dist",
  copy: [{ from: "src/tsconfig", to: "dist" }],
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
