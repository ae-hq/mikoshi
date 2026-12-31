import { expect, test } from "vitest";

import { cn } from "./cn";

test.each([
  ["border-line", "border-foreground"],
  ["text-display", "text-foreground"],
  ["border-x-line", "border-x-foreground"],
  ["border-s-line", "border-s-foreground"],
  ["divide-y-line", "divide-border"],
  ["sm:divide-y-line", "sm:divide-border"],
])("keeps the size %s next to the color %s, in both orders", (width, color) => {
  expect(cn(width, color)).toBe(`${width} ${color}`);
  expect(cn(color, width)).toBe(`${color} ${width}`);
});

test.each([
  ["border-line", "border-0"],
  ["border-e-line", "border-e-0"],
  ["divide-y-line", "divide-y-0"],
  ["z-dialog", "z-decoration"],
])("replaces %s with %s", (first, last) => {
  expect(cn(first, last)).toBe(last);
});
