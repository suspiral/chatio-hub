import path from "path"
import { defineConfig } from "vite"

export default defineConfig({
  publicDir: false,
  build: {
    lib: {
      entry: path.resolve(__dirname, "src/widget/index.js"),
      formats: ["iife"],
      name: "ChatioHubWidget",
      fileName: () => "widget.js",
    },
    outDir: path.resolve(__dirname, "public"),
    emptyOutDir: false,
    target: "es2018",
    minify: "esbuild",
    rollupOptions: {
      output: {
        inlineDynamicImports: true,
      },
    },
  },
})
