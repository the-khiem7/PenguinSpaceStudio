/// <reference types="vite/client" />

declare module "*.vue" {
  import type { DefineComponent } from "vue";
  const component: DefineComponent<Record<string, never>, Record<string, never>, unknown>;
  export default component;
}

// Replaced at build time with the version in package.json (see vite.config.ts).
declare const __APP_VERSION__: string;
