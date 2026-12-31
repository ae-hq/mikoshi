import { themePlugin } from "@mikoshi/site/vite";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import type { Plugin } from "vite";
import { defineConfig } from "vitest/config";

/** The Go server serves /docs in production. Here, "make docs" does. */
const docsRedirect: Plugin = {
  name: "docs-redirect",
  configureServer: ({ middlewares }) => {
    middlewares.use("/docs", (request, response) => {
      response
        .writeHead(302, { Location: `http://localhost:4321/docs${request.url ?? "/"}` })
        .end();
    });
  },
};

export default defineConfig({
  plugins: [react(), tailwindcss(), themePlugin, docsRedirect],
  // The first versions with light-dark(). Without it, data-theme only works on <html>.
  build: { cssTarget: ["chrome123", "firefox120", "safari17.5"] },
  test: { environment: "jsdom" },
});
