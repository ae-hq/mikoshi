import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  // The server answers on /docs in production.
  server: { proxy: { "/docs": "http://localhost:4321" } },
  test: { environment: "jsdom" },
});
