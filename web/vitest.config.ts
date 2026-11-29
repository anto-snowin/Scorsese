import { defineConfig } from "vitest/config";

// Unit tests only. Playwright e2e specs live in ./e2e and are excluded here.
export default defineConfig({
  test: {
    include: ["lib/**/*.test.ts", "components/**/*.test.ts"],
    exclude: ["e2e/**", "node_modules/**", ".next/**"],
  },
});
