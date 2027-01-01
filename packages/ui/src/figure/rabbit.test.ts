import { describe, expect, test } from "vitest";

import { type Agent, AGENTS } from "./agents";
import type { Pose } from "./body";
import type { Sprite } from "./grid";
import { person } from "./person";
import { type Mood, rabbit, rabbitHead } from "./rabbit";

const agents = Object.keys(AGENTS) as Agent[];
const poses: Pose[] = ["stand", "run", "wave", "cheer", "hold", "sit"];
const moods: Mood[] = ["ready", "listening", "answered", "waiting", "asleep", "failed"];
const steps = [0, 1, 2, 3];

/** The first and last cells that a sprite covers. */
function boxOf({ runs }: Sprite) {
  return {
    left: Math.min(...runs.map(({ x }) => x)),
    right: Math.max(...runs.map(({ x, width }) => x + width - 1)),
    top: Math.min(...runs.map(({ y }) => y)),
    bottom: Math.max(...runs.map(({ y }) => y)),
  };
}

const drawingsOf = (sprites: Sprite[]) => new Set(sprites.map((sprite) => JSON.stringify(sprite)));

describe.each(poses)("the pose %s", (pose) => {
  test("fits in 36 by 36 cells in every mood, and stands on the ground", () => {
    const looks = moods.flatMap((mood) =>
      steps.map((step) => rabbit({ agent: "claude", pose, mood, step })),
    );
    for (const sprite of [...looks, ...steps.map((step) => person({ pose, step }))]) {
      const { left, right, top, bottom } = boxOf(sprite);
      expect(Math.max(-left, right)).toBeLessThanOrEqual(17);
      expect(top).toBeGreaterThanOrEqual(-36);
      expect(bottom).toBe(-1);
    }
  });
});

test("a head fits in 36 by 22 cells in every mood", () => {
  for (const mood of moods) {
    const { left, right, top, bottom } = boxOf(rabbitHead({ mood }));
    expect(Math.max(-left, right)).toBeLessThanOrEqual(17);
    expect(top).toBeGreaterThanOrEqual(-22);
    expect(bottom).toBe(-1);
  }
});

test("every agent, pose and mood has its own drawing", () => {
  expect(drawingsOf(agents.map((agent) => rabbit({ agent })))).toHaveLength(agents.length);
  expect(drawingsOf(poses.map((pose) => rabbit({ agent: "codex", pose })))).toHaveLength(6);
  expect(drawingsOf(moods.map((mood) => rabbitHead({ agent: "gemini", mood })))).toHaveLength(6);
});

test("every crest fits on a coat", () => {
  for (const { crest } of Object.values(AGENTS)) {
    expect(crest).toHaveLength(9);
    const [width = 0] = crest.map((row) => row.length);
    expect(crest.every((row) => row.length === width)).toBe(true);
    expect(width % 2).toBe(1);
    expect(width).toBeLessThanOrEqual(13);
  }
});
