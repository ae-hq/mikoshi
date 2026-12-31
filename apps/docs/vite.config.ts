import { themePlugin } from "@mikoshi/site/vite";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

import { commit, version } from "./build.ts";
import { markdown } from "./markdown.ts";

export default defineConfig({
  // The path internal/docs serves the site under.
  base: "/docs/",
  plugins: [markdown, react(), tailwindcss(), themePlugin],
  // docs/content is outside of this package, and its pages use React too.
  resolve: { dedupe: ["react", "react-dom"] },
  define: { __VERSION__: JSON.stringify(version), __COMMIT__: JSON.stringify(commit) },
  server: { port: 4321, strictPort: true },
  // The first versions with light-dark(). Without it, data-theme only works on <html>.
  build: { cssTarget: ["chrome123", "firefox120", "safari17.5"] },
  test: { environment: "jsdom" },
});
