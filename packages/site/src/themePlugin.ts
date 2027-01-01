import { readFileSync } from "node:fs";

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

/** Inside the page, so that the web app and the docs need no copy of it. */
const favicon = readFileSync(new URL("./favicon.svg", import.meta.url), "utf8");

export const themePlugin: Plugin = {
  name: "mikoshi-theme",
  transformIndexHtml: () => [
    { tag: "script", children: script, injectTo: "head-prepend" },
    {
      tag: "link",
      attrs: { rel: "icon", href: `data:image/svg+xml,${encodeURIComponent(favicon)}` },
      injectTo: "head",
    },
  ],
};
