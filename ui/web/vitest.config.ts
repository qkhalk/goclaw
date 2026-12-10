import { defineConfig } from "vitest/config";
import path from "path";

export default defineConfig({
  test: {
    // jsdom provides browser globals: crypto.subtle, Blob, File, TextEncoder
    environment: "jsdom",
    globals: false,
    // Playwright specs under e2e/ share the *.spec.ts suffix but run in a real
    // browser via `pnpm test:e2e`; vitest must not collect them.
    include: ["src/**/*.{test,spec}.{ts,tsx}"],
    exclude: ["node_modules/**", "dist/**", "e2e/**"],
  },
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "./src"),
    },
  },
});
