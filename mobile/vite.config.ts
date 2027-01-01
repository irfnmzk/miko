import { defineConfig } from "vite-plus";

const generated = ["node_modules", "android", "ios", ".expo", "dist", "uniwind-types.d.ts"];

export default defineConfig({
  resolve: {
    tsconfigPaths: true,
  },
  test: {
    include: ["src/**/*.test.{ts,tsx}"],
  },
  fmt: {
    ignorePatterns: generated,
  },
  lint: {
    ignorePatterns: [...generated, "plugins", "*.config.js", "uniwind-types.d.ts"],
    plugins: ["eslint", "oxc", "react", "unicorn", "typescript"],
    jsPlugins: ["../web/lint/miko-rules.ts"],
    categories: {
      correctness: "error",
      suspicious: "error",
      perf: "error",
    },
    rules: {
      "miko/no-comments": "error",
      "typescript/no-explicit-any": "error",
      "react/react-in-jsx-scope": "off",
      "react/style-prop-object": ["error", { allow: ["StatusBar"] }],
    },
    overrides: [
      {
        files: ["src/array-by-copy.ts"],
        rules: { "eslint/no-extend-native": "off" },
      },
    ],
    options: {
      reportUnusedDisableDirectives: "error",
      typeAware: true,
      typeCheck: true,
    },
  },
});
