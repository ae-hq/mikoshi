import { expect, test } from "vitest";

import { createCrowd, type Runner, settle, stepCrowd, type World } from "./crowd";

const SCALE = 1;
const world: World = { width: 1200, height: 800, pointer: null, obstacles: [], quiet: [] };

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

test("stops running once the places around the pointer are taken", () => {
  const box = { left: 347, top: 424, right: 1019, bottom: 737 };
  const page = { ...world, width: 1440, height: 900, obstacles: [box] };
  for (const pointer of [
    { x: 440, y: 710 },
    { x: 616, y: 710 },
    { x: 600, y: 500 },
  ]) {
    const crowd = createCrowd(27, 1.08, page);
    settle(crowd, page);
    play(crowd, { ...page, pointer });
    play(crowd, { ...page, pointer });
    expect(crowd.filter(({ stride }) => stride > 0.1)).toEqual([]);
  }
});

test("gives up when an obstacle closes the way", () => {
  const wall = { left: 0, top: 380, right: world.width, bottom: 420 };
  const crowd = createCrowd(6, SCALE, world);
  settle(crowd, world);
  const during = { ...world, pointer: { x: 600, y: 200 }, obstacles: [wall] };
  play(crowd, during);
  play(crowd, during);
  expect(crowd.every(({ rested }) => rested !== null)).toBe(true);
});

test("leaves quiet areas free, and keeps the same homes for the same world", () => {
  const quiet = { left: 0, top: 0, right: 300, bottom: 800 };
  const homes = () => createCrowd(12, SCALE, { ...world, quiet: [quiet] }).map(({ home }) => home);
  expect(homes().every(({ x }) => x > quiet.right)).toBe(true);
  expect(homes()).toEqual(homes());
});

test("keeps running when the pointer passes by and goes further", () => {
  const crowd = createCrowd(12, SCALE, world);
  settle(crowd, world);
  for (let frame = 0; frame < 60; frame += 1) {
    stepCrowd(crowd, { ...world, pointer: { x: 100 + frame * 17, y: 700 } }, 1 / 60);
  }
  play(crowd, { ...world, pointer: { x: 1100, y: 300 } });
  play(crowd, { ...world, pointer: { x: 1100, y: 300 } });
  expect(crowd.filter(({ x, y }) => Math.hypot(x - 1100, y - 300) > 260)).toEqual([]);
});
