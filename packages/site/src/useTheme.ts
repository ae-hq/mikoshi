import { useSyncExternalStore } from "react";

import { THEME_KEY } from "./themeKey";

const page = () => document.documentElement;

function subscribe(onChange: () => void) {
  const observer = new MutationObserver(onChange);
  observer.observe(page(), { attributeFilter: ["data-theme"] });
  return () => {
    observer.disconnect();
  };
}

const readTheme = () => (page().dataset.theme === "dark" ? "dark" : "light");

/**
 * The mode of the page: light, unless the visitor chose the dark one. The page itself
 * holds it, because themePlugin.ts applies the saved one before React starts.
 */
export function useTheme() {
  const theme = useSyncExternalStore(subscribe, readTheme, () => "light" as const);

  const toggle = () => {
    const next = theme === "light" ? "dark" : "light";
    page().dataset.theme = next;
    try {
      localStorage.setItem(THEME_KEY, next);
    } catch {
      // Browsers can refuse the storage. The choice then lasts until the page closes.
    }
  };

  return { theme, toggle };
}
