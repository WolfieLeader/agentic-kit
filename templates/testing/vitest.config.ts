// Copy-and-adapt Vitest 5 configuration (Node 26 default).
//
// For Cloudflare Workers packages, use `@cloudflare/vitest-plugin`
// (replaces the deprecated `@cloudflare/vitest-pool-workers`):
//
//   import { cloudflareTest } from "@cloudflare/vitest-plugin";
//   export default defineConfig({
//     plugins: [cloudflareTest({ wrangler: { configPath: "./wrangler.jsonc" } })],
//   });

export const vitestConfig = {
  test: {
    environment: "node",
    include: ["src/**/*.{test,spec}.ts", "test/**/*.{test,spec}.ts"],
    exclude: ["**/node_modules/**", "**/dist/**", "e2e/**"],
    clearMocks: true,
    restoreMocks: true,
    unstubEnvs: true,
    unstubGlobals: true,
    passWithNoTests: false,
    testTimeout: 10_000,
    hookTimeout: 15_000,
    // Fail loudly on unhandled rejections and unawaited async assertions (Vitest 5 default).
    sequence: {
      shuffle: false,
    },
  },
} as const;

export default vitestConfig;
