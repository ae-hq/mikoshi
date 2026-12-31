import { describe, expect, test } from "vitest";

import { relayAt, type RelayMode } from "./relay";

/** Every frame of thirty seconds. */
const frames = (mode: RelayMode, size: { width: number; height: number }) =>
  Array.from({ length: 1800 }, (_, frame) => relayAt(frame / 60, mode, size));

const sizes = [
  { width: 640, height: 176 },
  { width: 300, height: 176 },
];

describe.each<RelayMode>(["carried", "direct"])("%s", (mode) => {
  test.each(sizes)("nobody leaves a scene of $width pixels, or jumps", (size) => {
    let last = relayAt(0, mode, size);
    for (const relay of frames(mode, size)) {
      for (const x of [relay.person.x, relay.sheet.x]) {
        expect(x).toBeGreaterThanOrEqual(0);
        expect(x).toBeLessThanOrEqual(size.width);
      }
      expect(relay.sheet.y).toBeGreaterThan(0);
      expect(Math.abs(relay.person.x - last.person.x)).toBeLessThan(size.width / 20);
      last = relay;
    }
  });

  test("brings both questions and answers", () => {
    const kinds = new Set(frames(mode, { width: 640, height: 176 }).map(({ sheet }) => sheet.kind));
    expect([...kinds].sort()).toEqual(["answer", "question"]);
  });
});

test("the person only runs when the sheets are carried", () => {
  const size = { width: 640, height: 176 };
  const runs = (mode: RelayMode) => frames(mode, size).some(({ person }) => person.stride > 0.9);
  expect(runs("carried")).toBe(true);
  expect(runs("direct")).toBe(false);
});
