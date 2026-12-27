import { describe, expect, test } from "vitest";

import css from "./tokens.css?raw";

type Color = { l: number; c: number; h: number; alpha: number };
type Theme = "light" | "dark";

const AA_TEXT = 4.5;

function token(name: string, theme: Theme): Color {
  const value = new RegExp(`--color-${name}:([^;]+);`).exec(css)?.[1] ?? "";
  const colors = [...value.matchAll(/oklch\(([\d.]+) ([\d.]+) ([\d.]+)(?: \/ ([\d.]+))?\)/g)];
  const match = theme === "dark" ? colors.at(-1) : colors.at(0);
  if (match === undefined) throw new Error(`No color token named ${name}`);
  const [l = 0, c = 0, h = 0, alpha = 1] = match
    .slice(1)
    .map((part: string | undefined) => (part === undefined ? undefined : Number(part)));
  return { l, c, h, alpha };
}

/** Converts OKLCH to linear sRGB, as defined by CSS Color 4. */
function toLinearRgb({ l, c, h }: Color): number[] {
  const a = c * Math.cos((h * Math.PI) / 180);
  const b = c * Math.sin((h * Math.PI) / 180);
  const long = (l + 0.3963377774 * a + 0.2158037573 * b) ** 3;
  const medium = (l - 0.1055613458 * a - 0.0638541728 * b) ** 3;
  const short = (l - 0.0894841775 * a - 1.291485548 * b) ** 3;
  return [
    4.0767416621 * long - 3.3077115913 * medium + 0.2309699292 * short,
    -1.2684380046 * long + 2.6097574011 * medium - 0.3413193965 * short,
    -0.0041960863 * long - 0.7034186147 * medium + 1.707614701 * short,
  ].map((channel) => Math.min(1, Math.max(0, channel)));
}

const encode = (value: number) =>
  value <= 0.0031308 ? value * 12.92 : 1.055 * value ** (1 / 2.4) - 0.055;
const decode = (value: number) =>
  value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;

function layer(top: Color, alpha: number, bottom: number[]): number[] {
  return toLinearRgb(top).map((channel, index) =>
    decode(encode(channel) * alpha + encode(bottom[index] ?? 0) * (1 - alpha)),
  );
}

function luminance([red = 0, green = 0, blue = 0]: number[]): number {
  return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
}

function contrast(one: number[], other: number[]): number {
  const [dark = 0, light = 0] = [luminance(one), luminance(other)].sort((a, b) => a - b);
  return (light + 0.05) / (dark + 0.05);
}

describe.each<Theme>(["light", "dark"])("in %s mode", (theme) => {
  const rgb = (name: string) => toLinearRgb(token(name, theme));

  test.each([
    ["foreground", "canvas"],
    ["foreground", "surface"],
    ["muted-foreground", "canvas"],
    ["muted-foreground", "surface"],
    ["muted-foreground", "raised"],
    ["primary-foreground", "primary"],
    ["danger-foreground", "danger"],
  ])("%s is readable on %s", (text, background) => {
    expect(contrast(rgb(text), rgb(background))).toBeGreaterThanOrEqual(AA_TEXT);
  });

  // The tints match the variants of Badge.
  test.each([
    ["brand-text", "brand", 0.14],
    ["brand-alt-text", "brand-alt", 0.16],
    ["success-text", "success", 0.16],
    ["danger-text", "danger", 0.12],
  ])("%s is readable on its tint", (text, tint, alpha) => {
    const background = layer(token(tint, theme), alpha, rgb("surface"));
    expect(contrast(rgb(text), background)).toBeGreaterThanOrEqual(AA_TEXT);
  });

  test("the muted text of an input is readable on its tint", () => {
    const tint = token("tint", theme);
    const background = layer(tint, tint.alpha, rgb("surface"));
    expect(contrast(rgb("muted-foreground"), background)).toBeGreaterThanOrEqual(AA_TEXT);
  });
});
