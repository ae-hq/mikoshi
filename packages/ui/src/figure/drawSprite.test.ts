import { expect, test } from "vitest";

import { wholePixels } from "./drawSprite";

// A larger cell would push the ears over the text above the crowd.
test.each([0.5, 0.9, 1, 1.25, 1.5, 1.75, 2, 3])(
  "a cell covers whole pixels and never outgrows its room at a ratio of %s",
  (ratio) => {
    const ctx = { getTransform: () => ({ a: ratio }) } as unknown as CanvasRenderingContext2D;
    const cell = wholePixels(ctx, 3.125);
    expect(cell).toBeLessThanOrEqual(3.125);
    expect(cell * ratio).toBeCloseTo(Math.round(cell * ratio));
  },
);
