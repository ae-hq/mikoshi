import type { Figure } from "./drawFigure";
import { type Agent, LOGOS } from "./logos";

export type Position = { x: number; y: number };
export type Box = { left: number; top: number; right: number; bottom: number };
export type World = {
  width: number;
  height: number;
  /** Null when the pointer is away: everyone goes home. */
  pointer: Position | null;
  /** Areas that nobody enters, such as text. */
  obstacles: readonly Box[];
  /** Areas to run across, but where nobody stays. */
  quiet: readonly Box[];
};
export type Runner = Figure & {
  home: Position;
  /** Place around the pointer. */
  slot: Position;
  /** Side to look at when resting at home. */
  looks: 1 | -1;
  speed: number;
  reaction: number;
  /** Seconds left before a runner that rests notices that its target moved. */
  wait: number;
  /** Where a runner was going when it stopped, or null while it runs. */
  rested: Position | null;
  /** Where it is going, the closest it got, and for how long it has not got closer. */
  goal: Position;
  closest: number;
  stuck: number;
};

const AGENTS = Object.keys(LOGOS) as Agent[];
const GOLDEN_ANGLE = 2.39996;
const ARRIVED = 6;
const WAKES_UP = 45;
const GIVES_UP_AFTER = 1.5;
/** The ground is seen from the front, so depth looks shorter than width. */
const DEPTH = 1.7;
/** Lets a runner follow the side of a box without counting as inside it. */
const EDGE = 2;

const distance = (a: Position, b: Position) => Math.hypot(a.x - b.x, a.y - b.y);
const clamp = (value: number, low: number, high: number) => Math.max(low, Math.min(high, value));

/** The box to keep the feet out of, so that the whole figure avoids the obstacle. */
function grow({ left, top, right, bottom }: Box, scale: number): Box {
  return {
    left: left - 36 * scale,
    top: top - 8 * scale,
    right: right + 36 * scale,
    bottom: bottom + 109 * scale,
  };
}

const isInside = ({ x, y }: Position, box: Box) =>
  x > box.left && x < box.right && y > box.top && y < box.bottom;

function moveOut(point: Position, box: Box, { width, height }: World): Position {
  if (!isInside(point, box)) return point;
  const exits = [
    { x: box.left, y: point.y },
    { x: box.right, y: point.y },
    { x: point.x, y: box.top },
    { x: point.x, y: box.bottom },
  ].filter(({ x, y }) => x >= 0 && x <= width && y >= 0 && y <= height);
  return exits.sort((a, b) => distance(a, point) - distance(b, point))[0] ?? point;
}

/** Whether the straight way from one point to the other goes through the box, and not along it. */
function crosses(from: Position, to: Position, box: Box): boolean {
  let enter = 0;
  let leave = 1;
  for (const [start, end, low, high] of [
    [from.x, to.x, box.left + EDGE, box.right - EDGE],
    [from.y, to.y, box.top + EDGE, box.bottom - EDGE],
  ] as const) {
    const length = end - start;
    if (length === 0) {
      if (start <= low || start >= high) return false;
    } else {
      const one = (low - start) / length;
      const other = (high - start) / length;
      enter = Math.max(enter, Math.min(one, other));
      leave = Math.min(leave, Math.max(one, other));
    }
  }
  return enter < leave;
}

/** The next point to run to: the target, or a corner of the box in the way. */
function nextStep(from: Position, target: Position, boxes: readonly Box[], world: World): Position {
  const box = boxes.find((candidate) => crosses(from, target, candidate));
  if (box === undefined) return target;
  const corners = [
    { x: box.left, y: box.top },
    { x: box.right, y: box.top },
    { x: box.left, y: box.bottom },
    { x: box.right, y: box.bottom },
  ].filter(
    (corner) =>
      corner.x >= 0 &&
      corner.x <= world.width &&
      corner.y >= 0 &&
      corner.y <= world.height &&
      distance(from, corner) > EDGE &&
      !crosses(from, corner, box),
  );
  // A corner that still has the box between it and the target needs one more turn.
  const detour = box.right - box.left + box.bottom - box.top;
  const length = (corner: Position) =>
    distance(from, corner) + distance(corner, target) + (crosses(corner, target, box) ? detour : 0);
  return corners.sort((a, b) => length(a) - length(b))[0] ?? target;
}

/** Always the same places, so that a resize does not shuffle everyone. */
function createRandom() {
  let seed = 7;
  return () => {
    seed = (seed * 16807) % 2147483647;
    return seed / 2147483647;
  };
}

/** A free place near the bottom, higher up when text takes the room there. */
function findHome(
  share: number,
  scale: number,
  world: World,
  taken: Position[],
  random: () => number,
) {
  const boxes = [...world.obstacles, ...world.quiet].map((box) => grow(box, scale));
  const isFree = (place: Position) =>
    !boxes.some((box) => isInside(place, box)) &&
    taken.every((other) => distance(place, other) > 50 * scale);
  const side = 40 * scale;
  const pick = (x: number, depth: number) => ({
    x: side + x * (world.width - 2 * side),
    y: Math.max(110 * scale, world.height - (12 + random() * depth) * scale),
  });
  for (let attempt = 0; attempt < 60; attempt += 1) {
    const place = pick(attempt < 6 ? share : random(), 110 + attempt * 6);
    if (isFree(place)) return place;
  }
  return pick(share, 110);
}

/** Gives everyone a home that fits the world, from left to right. */
export function placeHomes(crowd: readonly Runner[], scale: number, world: World) {
  const random = createRandom();
  const homes: Position[] = [];
  [...crowd]
    .sort((a, b) => a.home.x - b.home.x)
    .forEach((runner, index) => {
      runner.scale = scale;
      runner.home = findHome((index + random()) / crowd.length, scale, world, homes, random);
      homes.push(runner.home);
    });
}

/** Places a crowd just outside the edges, so that it runs in. */
export function createCrowd(count: number, scale: number, world: World): Runner[] {
  const random = createRandom();
  const crowd = Array.from({ length: count }, (_, index): Runner => {
    const angle = index * GOLDEN_ANGLE;
    const radius = (50 + 23 * Math.sqrt(index)) * scale;
    return {
      agent: AGENTS[index % AGENTS.length] ?? "claude",
      x: 0,
      y: 0,
      scale,
      facing: 1,
      looks: random() < 0.5 ? 1 : -1,
      phase: random() * Math.PI * 2,
      stride: 0,
      home: { x: index, y: 0 },
      slot: { x: Math.cos(angle) * radius, y: (Math.sin(angle) * radius) / DEPTH + 40 * scale },
      speed: (270 + random() * 110) * scale,
      reaction: 0.05 + random() * 0.4,
      wait: 0,
      rested: null,
      goal: { x: 0, y: 0 },
      closest: Infinity,
      stuck: 0,
    };
  });
  placeHomes(crowd, scale, world);
  for (const runner of crowd) {
    const side = runner.home.x < world.width / 2 ? -1 : 1;
    runner.x = runner.home.x + side * (world.width / 2 + 60);
    runner.y = runner.home.y;
  }
  return crowd;
}

/** Puts everyone home at once, for people who prefer no motion. */
export function settle(crowd: Runner[], world: World) {
  for (const runner of crowd) {
    const target = targetOf(runner, { ...world, pointer: null });
    Object.assign(runner, target, { stride: 0, rested: target, facing: runner.looks });
  }
  sortByDepth(crowd);
}

/** The closest ones are drawn last. */
function sortByDepth(crowd: Runner[]) {
  crowd.sort((a, b) => a.y - b.y);
}

function targetOf(runner: Runner, world: World): Position {
  const { pointer, width, height, obstacles } = world;
  const wanted =
    pointer === null ? runner.home : { x: pointer.x + runner.slot.x, y: pointer.y + runner.slot.y };
  const inWorld = {
    x: clamp(wanted.x, 36 * runner.scale, width - 36 * runner.scale),
    y: clamp(wanted.y, 108 * runner.scale, height - 8 * runner.scale),
  };
  return obstacles.reduce((point, box) => moveOut(point, grow(box, runner.scale), world), inWorld);
}

function rest(runner: Runner, target: Position) {
  Object.assign(runner, { rested: target, wait: runner.reaction, closest: Infinity, stuck: 0 });
}

/** Wakes a runner up once its target has moved, after its reaction time. */
function notice(runner: Runner, target: Position, seconds: number) {
  if (runner.rested === null || distance(runner.rested, target) < WAKES_UP * runner.scale) return;
  runner.wait -= seconds;
  if (runner.wait <= 0) runner.rested = null;
}

function run(runner: Runner, target: Position, world: World, seconds: number) {
  if (distance(runner.goal, target) > ARRIVED * runner.scale) {
    Object.assign(runner, { goal: target, closest: Infinity, stuck: 0 });
  }
  const left = distance(runner, target);
  if (left < runner.closest - ARRIVED * runner.scale) {
    runner.closest = left;
    runner.stuck = 0;
  } else {
    runner.stuck += seconds;
  }
  // The place may be taken, or have no way to it.
  if (left < ARRIVED * runner.scale || runner.stuck > GIVES_UP_AFTER) {
    rest(runner, target);
    return;
  }
  const boxes = world.obstacles.map((box) => grow(box, runner.scale));
  const step = nextStep(runner, target, boxes, world);
  const speed = Math.min(runner.speed, left * 5 + 40);
  const share = Math.min(1, (speed * seconds) / distance(runner, step));
  if (Math.abs(step.x - runner.x) > 3) runner.facing = step.x > runner.x ? 1 : -1;
  runner.x += (step.x - runner.x) * share;
  runner.y += (step.y - runner.y) * share;
}

/** Moves the legs as fast as the ground goes by, whatever the runner wanted. */
function animate(runner: Runner, from: Position, seconds: number) {
  const moved = distance(from, runner);
  const stride = runner.rested === null ? Math.min(1, moved / seconds / (170 * runner.scale)) : 0;
  runner.stride += (stride - runner.stride) * Math.min(1, seconds * 12);
  runner.phase += (moved / (92 * runner.scale)) * Math.PI * 2;
}

function keepApart(crowd: readonly Runner[], seconds: number) {
  const strength = 1 - Math.exp(-7.5 * seconds);
  crowd.forEach((one, index) => {
    for (const other of crowd.slice(index + 1)) {
      const dx = other.x - one.x;
      const dy = (other.y - one.y) * DEPTH;
      const gap = Math.hypot(dx, dy);
      const room = 46 * one.scale;
      if (gap > 0 && gap < room) {
        const push = ((room - gap) / gap) * strength;
        one.x -= dx * push;
        other.x += dx * push;
        one.y -= (dy / DEPTH) * push;
        other.y += (dy / DEPTH) * push;
      }
    }
  });
}

export function stepCrowd(crowd: Runner[], world: World, seconds: number) {
  if (seconds === 0) return;
  const before = crowd.map(({ x, y }) => ({ x, y }));
  for (const runner of crowd) {
    const target = targetOf(runner, world);
    notice(runner, target, seconds);
    if (runner.rested === null) run(runner, target, world, seconds);
    else if (world.pointer === null) runner.facing = runner.looks;
    else runner.facing = world.pointer.x > runner.x ? 1 : -1;
  }
  keepApart(crowd, seconds);
  crowd.forEach((runner, index) => {
    for (const box of world.obstacles) {
      Object.assign(runner, moveOut(runner, grow(box, runner.scale), world));
    }
    animate(runner, before[index] ?? runner, seconds);
  });
  sortByDepth(crowd);
}
