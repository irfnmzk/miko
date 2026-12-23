import tailwindcss from "@tailwindcss/vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";
import react from "@vitejs/plugin-react";
import { defineConfig, type Plugin } from "vite-plus";

const workspaceAddress = process.env.MIKO_ADDRESS ?? "127.0.0.1:7420";
const allowedHosts = (process.env.MIKO_ALLOW_HOST ?? "")
  .split(",")
  .map((host) => host.trim())
  .filter((host) => host !== "");

function serviceWorkerStandsAlone(): Plugin {
  return {
    name: "miko-service-worker-stands-alone",
    generateBundle(_options, bundle) {
      const worker = bundle["sw.js"];
      if (worker?.type !== "chunk") return;
      const shared = [...worker.imports, ...worker.dynamicImports];
      if (shared.length > 0) {
        this.error(
          `sw.js imports ${shared.join(", ")}; the service worker must not share code with the app`,
        );
      }
    },
  };
}

export default defineConfig({
  assetsInclude: ["**/*.wasm"],
  plugins: [
    tanstackRouter({ target: "react", autoCodeSplitting: true }),
    react(),
    tailwindcss(),
    serviceWorkerStandsAlone(),
  ],
  resolve: {
    tsconfigPaths: true,
  },
  server: {
    host: "127.0.0.1",
    port: 5173,
    allowedHosts,
    proxy: {
      "/api": { target: `http://${workspaceAddress}`, ws: true },
      "/ws": { target: `ws://${workspaceAddress}`, ws: true },
    },
  },
  build: {
    outDir: "dist",
    emptyOutDir: false,
    rollupOptions: {
      input: {
        main: "index.html",
        screen: "screen.html",
        sw: "src/service-worker/sw.ts",
      },
      output: {
        entryFileNames: (chunk) => (chunk.name === "sw" ? "sw.js" : "assets/[name]-[hash].js"),
      },
    },
  },
  fmt: {
    ignorePatterns: ["dist", "node_modules", "src/routeTree.gen.ts", "src/api/types.ts"],
  },
  lint: {
    ignorePatterns: ["dist", "node_modules", "src/routeTree.gen.ts", "src/api/types.ts"],
    plugins: ["eslint", "oxc", "react", "unicorn", "typescript"],
    jsPlugins: ["./lint/miko-rules.ts"],
    categories: {
      correctness: "error",
      suspicious: "error",
      perf: "error",
    },
    rules: {
      "miko/no-comments": "error",
      "typescript/no-explicit-any": "error",
      "react/react-in-jsx-scope": "off",
    },
    options: {
      reportUnusedDisableDirectives: "error",
      typeAware: true,
      typeCheck: true,
    },
  },
});
