// Builds frontend/src for the headless gallery with backend.ts replaced by
// mock-backend.ts. Run from frontend/:  bunx vite build --config ../docs/ui-review/m8/harness/vite.gallery.mjs
// Output goes to the folder in GALLERY_OUT (a temporary folder, never committed).
import { createRequire } from "node:module";
import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const harness = dirname(fileURLToPath(import.meta.url));
const frontend = resolve(harness, "../../../../frontend");
const require = createRequire(resolve(frontend, "package.json"));
const vue = (await import(pathToFileURL(require.resolve("@vitejs/plugin-vue")).href)).default;
const mock = resolve(harness, "mock-backend.ts");
const { version } = JSON.parse(readFileSync(resolve(frontend, "package.json"), "utf8"));
const out = process.env.GALLERY_OUT;
if (!out) throw new Error("Set GALLERY_OUT to a temporary folder");

export default {
  root: frontend,
  base: "./",
  logLevel: "warn",
  define: { __APP_VERSION__: JSON.stringify(version) },
  plugins: [
    vue(),
    {
      name: "gallery-mock-backend",
      enforce: "pre",
      resolveId(source, importer) {
        if (importer && importer.replace(/\\/g, "/").includes("/frontend/src/") && /(^|\/)backend$/.test(source)) return mock;
        return null;
      },
    },
  ],
  build: { outDir: out, emptyOutDir: true },
};
