import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";

const root = fileURLToPath(new URL(".", import.meta.url));
const generatedAssets = fileURLToPath(new URL("../android/app/build/generated/webAssets", import.meta.url));

export default defineConfig({
  root,
  base: "./",
  publicDir: fileURLToPath(new URL("../../frontend/public", import.meta.url)),
  build: {
    outDir: generatedAssets,
    emptyOutDir: true,
    sourcemap: false,
  },
  server: {
    fs: { allow: [fileURLToPath(new URL("../..", import.meta.url))] },
  },
});
