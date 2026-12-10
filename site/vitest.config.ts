import { defineConfig } from "vitest/config";

export default defineConfig({
  test: {
    coverage: {
      include: ["src/**/*.ts"],
      // List every file, as Go's coverage does, even when fully covered.
      reporter: [["text", { skipFull: false }]],
    },
  },
});
