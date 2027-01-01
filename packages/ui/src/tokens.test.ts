import { describe, expect, test } from "vitest";

import css from "./tokens.css?raw";

// In OKLCH: the lightness, the chroma and the hue.
const BLACK = "0 0 0";
const WHITE = "1 0 0";

function token(name: string): string {
  const value = new RegExp(`--color-${name}:([^;]+);`).exec(css)?.[1]?.trim();
  if (value === undefined) throw new Error(`No color token named ${name}`);
  return value;
}

/** The raw color of a token, through the other tokens that it uses. */
function colorOf(name: string, theme: "light" | "dark"): string {
  const value = token(name);
  const [, light = "", dark = ""] = /^light-dark\((.+), (.+)\)$/.exec(value) ?? [];
  const chosen = light === "" ? value : theme === "light" ? light : dark;
  const [, other] = /^var\(--color-([\w-]+)\)$/.exec(chosen) ?? [];
  return other === undefined ? (/[(](.+)[)]/.exec(chosen)?.[1] ?? "") : colorOf(other, theme);
}

test("there is no gray and no color", () => {
  const raw = Array.from(css.matchAll(/oklch[(]([^)]*)[)]/g), ([, value]) => value);
  expect(new Set(raw)).toEqual(new Set([BLACK, WHITE]));
  expect(css).not.toMatch(/#[\da-f]{3,8}\b|\b(?:rgba?|hsla?|hwb|lab|lch|oklab|color-mix)\b/i);
});

describe.each([
  ["light", BLACK, WHITE],
  ["dark", WHITE, BLACK],
] as const)("in %s mode", (theme, ink, paper) => {
  test("the text has the strongest contrast there is", () => {
    expect(colorOf("foreground", theme)).toBe(ink);
    expect(colorOf("canvas", theme)).toBe(paper);
  });

  test("a solid block uses the reverse", () => {
    expect([colorOf("ink", theme), colorOf("paper", theme)]).toEqual([ink, paper]);
  });
});
