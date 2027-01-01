import { type ClassValue, clsx } from "clsx";
import { extendTailwindMerge } from "tailwind-merge";

// Without this, border-line would count as a color and drop border-foreground.
const widths = ["line", "mark"];
const lines = Object.fromEntries(
  ["x", "y", "t", "r", "b", "l", "s", "e", "bs", "be"].map((side) => [
    `border-w-${side}`,
    [{ [`border-${side}`]: widths }],
  ]),
);
const merge = extendTailwindMerge({
  extend: {
    theme: { spacing: ["line", "step"] },
    classGroups: {
      ...lines,
      "border-w": [{ border: widths }],
      "divide-x": [{ "divide-x": widths }],
      "divide-y": [{ "divide-y": widths }],
      "font-size": [{ text: ["title", "display"] }],
      z: [{ z: ["raised", "decoration", "dialog", "menu"] }],
    },
  },
});

/** Joins class names. When two of them conflict, the last one wins. */
export function cn(...inputs: ClassValue[]): string {
  return merge(clsx(inputs));
}
