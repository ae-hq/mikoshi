import type { Plugin } from "vite";

import { THEME_KEY } from "./themeKey.ts";

/**
 * Applies the saved mode before the first paint, or a dark page would flash white.
 * Again when another tab changes it, and when the back button brings back an old page.
 */
const script = `
const applyTheme = () => {
  try {
    const isDark = localStorage.getItem("${THEME_KEY}") === "dark";
    document.documentElement.dataset.theme = isDark ? "dark" : "light";
  } catch {}
};
applyTheme();
addEventListener("storage", applyTheme);
addEventListener("pageshow", ({ persisted }) => persisted && applyTheme());
`;

export const themePlugin: Plugin = {
  name: "mikoshi-theme",
  transformIndexHtml: () => [{ tag: "script", children: script, injectTo: "head-prepend" }],
};
