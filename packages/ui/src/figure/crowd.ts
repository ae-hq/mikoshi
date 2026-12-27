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
  resting: boolean;
};

const AGENTS = Object.keys(LOGOS) as Agent[];
const GOLDEN_ANGLE = 2.39996;
const ARRIVED = 6;
const WAKES_UP = 45;
/** The ground is seen from the front, so depth looks shorter than width. */
const DEPTH = 1.7;
/** Lets a runner follow the side of a box without counting as inside it. */
const EDGE = 2;

const distance = (a: Position, b: Position) => Math.hypot(a.x - b.x, a.y - b.y);
const clamp = (value: number, low: number, high: number) => Math.max(low, Math.min(high, value));

/** The box to keep the feet out of, so that the whole figure avoids the obstacle. */
function grow({ left, top, right, bottom }: Box, scale: number): Box {
  return {
    left: left - 30 * scale,
    top: top - 8 * scale,
    right: right + 30 * scale,
    bottom: bottom + 104 * scale,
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

/** A free place near the bottom, higher up when text takes the room there. */
function findHome(
  share: number,
  scale: number,
  world: World,
  taken: Position[],
  random: () => number,
) {
  const boxes = world.obstacles.map((box) => grow(box, scale));
  const isFree = (place: Position) =>
    !boxes.some((box) => isInside(place, box)) &&
    taken.every((other) => distance(place, other) > 44 * scale);
  const side = 34 * scale;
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

/** Places a crowd just outside the edges, so that it runs in. */
export function createCrowd(
  count: number,
  scale: number,
  world: World,
  random: () => number = Math.random,
): Runner[] {
  const homes: Position[] = [];
  return Array.from({ length: count }, (_, index) => {
    const angle = index * GOLDEN_ANGLE;
    const radius = (46 + 21 * Math.sqrt(index)) * scale;
    const home = findHome((index + random()) / count, scale, world, homes, random);
    homes.push(home);
    const fromLeft = home.x < world.width / 2;
    return {
      agent: AGENTS[index % AGENTS.length] ?? "claude",
      x: fromLeft ? home.x - world.width / 2 - 60 : home.x + world.width / 2 + 60,
      y: home.y,
      scale,
      facing: fromLeft ? 1 : -1,
      looks: random() < 0.5 ? 1 : -1,
      phase: random() * Math.PI * 2,
      stride: 0,
      home,
      slot: { x: Math.cos(angle) * radius, y: (Math.sin(angle) * radius) / DEPTH + 40 * scale },
      speed: (270 + random() * 110) * scale,
      reaction: 0.05 + random() * 0.4,
      wait: 0,
      resting: false,
    };
  });
}

/** Puts everyone home at once, for people who prefer no motion. */
export function settle(crowd: Runner[], world: World) {
  for (const runner of crowd) {
    const target = targetOf(runner, { ...world, pointer: null });
    Object.assign(runner, target, { stride: 0, resting: true, facing: runner.looks });
  }
}

function targetOf(runner: Runner, world: World): Position {
  const { pointer, width, height, obstacles } = world;
  const wanted =
    pointer === null ? runner.home : { x: pointer.x + runner.slot.x, y: pointer.y + runner.slot.y };
  const inWorld = {
    x: clamp(wanted.x, 24 * runner.scale, width - 24 * runner.scale),
    y: clamp(wanted.y, 100 * runner.scale, height - 8 * runner.scale),
  };
  return obstacles.reduce((point, box) => moveOut(point, grow(box, runner.scale), world), inWorld);
}

function run(runner: Runner, world: World, seconds: number) {
  const target = targetOf(runner, world);
  const left = distance(runner, target);

  if (runner.resting && left > WAKES_UP * runner.scale) {
    runner.wait -= seconds;
    if (runner.wait <= 0) runner.resting = false;
  }
  let speed = 0;
  if (!runner.resting) {
    if (left < ARRIVED * runner.scale) {
      runner.resting = true;
      runner.wait = runner.reaction;
    } else {
      const boxes = world.obstacles.map((box) => grow(box, runner.scale));
      const step = nextStep(runner, target, boxes, world);
      const length = distance(runner, step);
      speed = Math.min(runner.speed, left * 5 + 40);
      const share = Math.min(1, (speed * seconds) / length);
      if (Math.abs(step.x - runner.x) > 3) runner.facing = step.x > runner.x ? 1 : -1;
      runner.x += (step.x - runner.x) * share;
      runner.y += (step.y - runner.y) * share;
    }
  } else if (world.pointer === null) {
    runner.facing = runner.looks;
  } else {
    runner.facing = world.pointer.x > runner.x ? 1 : -1;
  }

  const stride = Math.min(1, speed / (170 * runner.scale));
  runner.stride += (stride - runner.stride) * Math.min(1, seconds * 12);
  runner.phase += ((speed * seconds) / (92 * runner.scale)) * Math.PI * 2;
}

function keepApart(crowd: readonly Runner[]) {
  crowd.forEach((one, index) => {
    for (const other of crowd.slice(index + 1)) {
      const dx = other.x - one.x;
      const dy = (other.y - one.y) * DEPTH;
      const gap = Math.hypot(dx, dy);
      const room = 40 * one.scale;
      if (gap > 0 && gap < room) {
        const push = ((room - gap) / gap) * 0.12;
        one.x -= dx * push;
        other.x += dx * push;
        one.y -= (dy / DEPTH) * push;
        other.y += (dy / DEPTH) * push;
      }
    }
  });
}

/** Moves everyone, then sorts them so that the closest ones are drawn last. */
export function stepCrowd(crowd: Runner[], world: World, seconds: number) {
  for (const runner of crowd) run(runner, world, seconds);
  keepApart(crowd);
  for (const runner of crowd) {
    for (const box of world.obstacles) {
      Object.assign(runner, moveOut(runner, grow(box, runner.scale), world));
    }
  }
  crowd.sort((a, b) => a.y - b.y);
}
