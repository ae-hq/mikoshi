import { expect, test } from "vitest";

import {
  countFor,
  createCrowd,
  fitCrowd,
  type Runner,
  settle,
  stepCrowd,
  type World,
} from "./crowd";

const SCALE = 1;
const world: World = { width: 1200, height: 800, pointer: null, obstacles: [] };

/** Runs four seconds of animation. */
function play(crowd: Runner[], during: World, onFrame?: () => void) {
  for (let frame = 0; frame < 240; frame += 1) {
    stepCrowd(crowd, during, 1 / 60);
    onFrame?.();
  }
}

/** How far the most lost one is from its home, in pixels. */
const furthestFromHome = (crowd: readonly Runner[]) =>
  Math.max(...crowd.map(({ x, y, home }) => Math.hypot(x - home.x, y - home.y)));

const averageDistance = (crowd: Runner[], x: number, y: number) =>
  crowd.reduce((sum, runner) => sum + Math.hypot(runner.x - x, runner.y - y), 0) / crowd.length;

test("runs in from outside, then rests at home", () => {
  const crowd = createCrowd(12, SCALE, world);
  expect(crowd.every(({ x }) => x < 0 || x > world.width)).toBe(true);

  play(crowd, world);

  expect(furthestFromHome(crowd)).toBeLessThan(15);
  expect(crowd.every(({ stride }) => stride < 0.05)).toBe(true);
});

/** How much the two closest ones step into the space of each other, in pixels. */
function worstOverlap(crowd: readonly Runner[]) {
  return Math.max(
    ...crowd.flatMap((one, index) =>
      crowd
        .slice(index + 1)
        .map(
          (other) =>
            (one.radius + other.radius) * one.scale - Math.hypot(one.x - other.x, one.y - other.y),
        ),
    ),
  );
}

test("leans toward the pointer", () => {
  const crowd = createCrowd(20, SCALE, world);
  settle(crowd, world);
  const before = averageDistance(crowd, 600, 400);
  play(crowd, { ...world, pointer: { x: 600, y: 350 } });
  expect(averageDistance(crowd, 600, 400)).toBeLessThan(before - 80);
});

test.each([
  {
    scale: 1.08,
    width: 1440,
    height: 900,
    text: { left: 420, top: 220, right: 1020, bottom: 440 },
  },
  { scale: 1.08, width: 768, height: 1024, text: { left: 84, top: 220, right: 684, bottom: 440 } },
  { scale: 0.72, width: 390, height: 844, text: { left: 16, top: 190, right: 374, bottom: 450 } },
])("everyone gets back home after the pointer went around, on $width px", (page) => {
  const { scale, width, height, text } = page;
  const home: World = { width, height, pointer: null, obstacles: [text] };
  const crowd = createCrowd(countFor(scale, home), scale, home);
  for (const [x, y] of [
    [0.1, 0.9],
    [0.8, 0.6],
    [0.5, 0.1],
    [0.02, 0.5],
  ] as const) {
    play(crowd, { ...home, pointer: { x: x * width, y: y * height } });
    expect(worstOverlap(crowd)).toBeLessThan(6);
    expect(crowd.every((one) => one.x > 30 * scale && one.x < width - 30 * scale)).toBe(true);
  }
  play(crowd, home);
  play(crowd, home);
  expect(furthestFromHome(crowd)).toBeLessThan(15);
});

test("goes around text that is right on the way home", () => {
  const page = { ...world, obstacles: [{ left: 450, top: 250, right: 750, bottom: 400 }] };
  const crowd = createCrowd(1, SCALE, page);
  for (const runner of crowd) {
    Object.assign(runner, { x: 600, y: 200, home: { x: 600, y: 700 } });
  }
  play(crowd, page);
  expect(furthestFromHome(crowd)).toBeLessThan(15);
});

test("fits a new size: the right number, all at home", () => {
  const phone = { ...world, width: 360, height: 640 };
  let crowd = createCrowd(24, SCALE, world);
  settle(crowd, world);

  crowd = fitCrowd(crowd, 7, 0.72, phone);
  play(crowd, phone);
  play(crowd, phone);
  expect(crowd.map(({ scale }) => scale)).toEqual(Array.from({ length: 7 }, () => 0.72));
  expect(furthestFromHome(crowd)).toBeLessThan(15);

  crowd = fitCrowd(crowd, 24, SCALE, world);
  play(crowd, world);
  play(crowd, world);
  expect(crowd).toHaveLength(24);
  expect(furthestFromHome(crowd)).toBeLessThan(15);
});

test("nobody goes further from home than its reach", () => {
  const crowd = createCrowd(20, SCALE, world);
  settle(crowd, world);
  play(crowd, { ...world, pointer: { x: 100, y: 700 } });
  for (const { x, y, home, reach, radius } of crowd) {
    // The others can still push it a little.
    expect(Math.hypot(x - home.x, y - home.y)).toBeLessThan(reach + 2 * radius);
  }
});

test("nobody stands on someone else, at rest or around the pointer", () => {
  const page = { ...world, obstacles: [{ left: 340, top: 200, right: 940, bottom: 400 }] };
  const crowd = createCrowd(countFor(SCALE, page), SCALE, page);
  play(crowd, page);
  expect(worstOverlap(crowd)).toBeLessThan(3);
  for (const pointer of [
    { x: 600, y: 700 },
    { x: 60, y: 780 },
    { x: 1150, y: 500 },
  ]) {
    play(crowd, { ...page, pointer });
    expect(worstOverlap(crowd)).toBeLessThan(6);
  }
});

test("lives below the text", () => {
  const text = { left: 340, top: 200, right: 940, bottom: 400 };
  const homes = createCrowd(20, SCALE, { ...world, obstacles: [text] }).map(({ home }) => home);
  expect(homes.every(({ y }) => y > text.bottom + 100)).toBe(true);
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

test("stops when an obstacle closes the way", () => {
  const wall = { left: 0, top: 380, right: world.width, bottom: 420 };
  const crowd = createCrowd(6, SCALE, world);
  settle(crowd, world);
  play(crowd, { ...world, pointer: { x: 600, y: 200 }, obstacles: [wall] });
  expect(crowd.filter(({ stride }) => stride > 0.1)).toEqual([]);
});

test("keeps the same homes for the same world", () => {
  const homes = () => createCrowd(12, SCALE, world).map(({ home }) => home);
  expect(homes()).toEqual(homes());
});

test("fits fewer agents on a small screen", () => {
  expect(countFor(SCALE, { ...world, width: 360, height: 640 })).toBeLessThan(
    countFor(SCALE, world),
  );
});
