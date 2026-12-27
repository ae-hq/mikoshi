import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  // The first versions with light-dark(). Without it, data-theme only works on <html>.
  build: { cssTarget: ["chrome123", "firefox120", "safari17.5"] },
  test: { environment: "jsdom" },
});
