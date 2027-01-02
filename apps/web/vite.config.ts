import { themePlugin } from "@mikoshi/site/vite";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { loadEnv, type Plugin } from "vite";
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

// "make dev" gives the same variables to the server.
const { PORT } = loadEnv("development", false, "PORT");
const server = `http://127.0.0.1:${PORT === undefined || PORT === "" ? "8080" : PORT}`;

export default defineConfig({
  plugins: [react(), tailwindcss(), themePlugin, docsRedirect],
  // The server compares the address of the page with the one of the request.
  server: { proxy: { "/api": { target: server, changeOrigin: false } } },
  // The first versions with light-dark(). Without it, data-theme only works on <html>.
  build: { cssTarget: ["chrome123", "firefox120", "safari17.5"] },
  test: { environment: "jsdom" },
});
