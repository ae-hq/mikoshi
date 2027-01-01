import { describe, expect, test } from "vitest";

import css from "./tokens.css?raw";

type Color = { l: number; c: number; h: number; alpha: number };
type Theme = "light" | "dark";

const AA_TEXT = 4.5;
const AA_LINE = 3;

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

function percentage(name: string): number {
  const value = new RegExp(`--${name}: ([\\d.]+)%;`).exec(css)?.[1];
  if (value === undefined) throw new Error(`No percentage token named ${name}`);
  return Number(value) / 100;
}

/** How much of a color is in its soft version. */
function tintOf(name: string): number {
  const mix = `--color-${name}-soft: color-mix\\(in oklab, var\\(--color-${name}\\) ([\\d.]+)%`;
  const value = new RegExp(mix).exec(css)?.[1];
  if (value === undefined) throw new Error(`No soft color token named ${name}`);
  return Number(value) / 100;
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
    ["inverse", "foreground"],
    ["brand-text", "canvas"],
    ["brand-text", "surface"],
    ["brand-text", "brand-soft"],
    ["brand-foreground", "brand"],
    ["danger-foreground", "danger"],
  ])("%s is readable on %s", (text, background) => {
    expect(contrast(rgb(text), rgb(background))).toBeGreaterThanOrEqual(AA_TEXT);
  });

  test.each([
    ["success-text", "success"],
    ["pending-text", "pending"],
    ["danger-text", "danger"],
  ])("%s is readable on its tint", (text, tint) => {
    const background = layer(token(tint, theme), tintOf(tint), rgb("surface"));
    expect(contrast(rgb(text), background)).toBeGreaterThanOrEqual(AA_TEXT);
    expect(contrast(rgb("foreground"), background)).toBeGreaterThanOrEqual(AA_TEXT);
  });

  // The wash takes the color of the text of the control. These are the variants of
  // Button.
  test.each([
    ["inverse", "foreground"],
    ["brand-foreground", "brand"],
    ["foreground", "canvas"],
    ["danger-foreground", "danger"],
    ["foreground", "surface"],
  ])("%s is readable on %s under the pointer", (text, fill) => {
    const background = layer(token(text, theme), percentage("state-hover"), rgb(fill));
    expect(contrast(rgb(text), background)).toBeGreaterThanOrEqual(AA_TEXT);
  });

  test.each(["canvas", "surface"])("a disabled control is readable on %s", (background) => {
    const [tint, ink] = [token("tint", theme), token("disabled", theme)];
    const fill = layer(tint, tint.alpha, rgb(background));
    expect(contrast(layer(ink, ink.alpha, fill), fill)).toBeGreaterThanOrEqual(AA_TEXT);
  });

  test("text is readable on a soft button under the pointer", () => {
    const tint = token("tint", theme);
    const fill = layer(tint, tint.alpha, rgb("canvas"));
    const background = layer(token("foreground", theme), percentage("state-hover"), fill);
    expect(contrast(rgb("foreground"), background)).toBeGreaterThanOrEqual(AA_TEXT);
  });

  test.each([
    ["foreground", "canvas"],
    ["foreground", "surface"],
    ["danger", "canvas"],
    ["danger", "surface"],
  ])("a line of %s stands out on %s", (line, background) => {
    expect(contrast(rgb(line), rgb(background))).toBeGreaterThanOrEqual(AA_LINE);
  });

  test.each(["canvas", "surface"])("the focus ring stands out on %s", (background) => {
    const ring = token("ring", theme);
    const line = layer(ring, ring.alpha, rgb(background));
    expect(contrast(line, rgb(background))).toBeGreaterThanOrEqual(AA_LINE);
  });

  test("text is readable on a flat card", () => {
    const tint = token("tint", theme);
    const background = layer(tint, tint.alpha, rgb("canvas"));
    expect(contrast(rgb("foreground"), background)).toBeGreaterThanOrEqual(AA_TEXT);
  });
});
