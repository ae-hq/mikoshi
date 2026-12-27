import { defineConfig } from "vitest/config";

// css: the contrast test reads the tokens. Vitest empties CSS files by default.
export default defineConfig({ test: { environment: "jsdom", css: true } });
