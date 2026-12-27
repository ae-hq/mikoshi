import { expect, test } from "vitest";

import { createCrowd, type Runner, settle, stepCrowd, type World } from "./crowd";

const SCALE = 1;
const world: World = { width: 1200, height: 800, pointer: null, obstacles: [] };

/** Runs four seconds of animation. */
function play(crowd: Runner[], during: World, onFrame?: () => void) {
  for (let frame = 0; frame < 240; frame += 1) {
    stepCrowd(crowd, during, 1 / 60);
    onFrame?.();
  }
}

const averageDistance = (crowd: Runner[], x: number, y: number) =>
  crowd.reduce((sum, runner) => sum + Math.hypot(runner.x - x, runner.y - y), 0) / crowd.length;

test("runs in from outside, then rests at home", () => {
  const crowd = createCrowd(12, SCALE, world);
  expect(crowd.every(({ x }) => x < 0 || x > world.width)).toBe(true);

  play(crowd, world);

  expect(crowd.every(({ x }) => x >= 0 && x <= world.width)).toBe(true);
  expect(crowd.every(({ stride }) => stride < 0.05)).toBe(true);
});

test("gathers around the pointer, and goes home when it leaves", () => {
  const crowd = createCrowd(12, SCALE, world);
  settle(crowd, world);
  const before = averageDistance(crowd, 600, 300);

  play(crowd, { ...world, pointer: { x: 600, y: 300 } });
  expect(averageDistance(crowd, 600, 300)).toBeLessThan(160);

  play(crowd, world);
  expect(averageDistance(crowd, 600, 300)).toBeGreaterThan(before * 0.8);
});

test("goes around an obstacle and never stands on it", () => {
  const box = { left: 450, top: 300, right: 750, bottom: 420 };
  const crowd = createCrowd(12, SCALE, world);
  settle(crowd, world);

  play(crowd, { ...world, pointer: { x: 600, y: 200 }, obstacles: [box] }, () => {
    for (const { x, y } of crowd) {
      const covers = x > box.left && x < box.right && y > box.top && y < box.bottom + 100;
      expect(covers).toBe(false);
    }
  });

  expect(averageDistance(crowd, 600, 200)).toBeLessThan(200);
});

test("includes every agent", () => {
  const agents = new Set(createCrowd(6, SCALE, world).map(({ agent }) => agent));
  expect([...agents].sort()).toEqual(["claude", "codex", "gemini"]);
});
