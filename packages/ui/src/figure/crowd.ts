import { type Agent, AGENTS } from "./agents";
import type { Figure } from "./drawFigure";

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
  /** Personal space, around the feet. Nobody else stands in it. */
  radius: number;
  /** How far from home it agrees to go. */
  reach: number;
  speed: number;
  /** Time to notice that the pointer moved, in seconds. */
  reaction: number;
  /** Where it believes the pointer is, and how long that has been wrong. */
  seen: Position | null;
  late: number;
  /** Where it goes, and the next point on the way, which is a corner when text is in between. */
  goal: Position;
  step: Position;
  /** The closest it got to that point, and for how long it has not got closer. */
  closest: number;
  stuck: number;
  /** Seconds before it looks the other way while it rests. */
  glance: number;
};

const NAMES = Object.keys(AGENTS) as Agent[];
const ARRIVED = 6;
const NOTICES = 20;
const GIVES_UP_AFTER = 0.4;
/** Around the pointer, a blocked one stays there. On the way home, it tries again. */
const TRIES_AGAIN_AFTER = 1.2;
/** Free space around the pointer. */
const POINTER = 50;
/** From the feet to the middle of the body, which is what comes to the pointer. */
const WAIST = 50;
/** From the feet to the tips of the ears, with some air above. */
const HEADROOM = 120;
/** From the feet to the side of someone who runs. */
const SIDE = 44;
/** Rounds of pushing per frame. One push can create another. */
const ROUNDS = 8;
/** The narrowest passage between text and the edge of the page. */
const PASSAGE = 40;
/** Average distance between two homes. */
const SPACING = 140;
/** Lets a runner follow the side of a box without counting as inside it. */
const EDGE = 2;

const distance = (a: Position, b: Position) => Math.hypot(a.x - b.x, a.y - b.y);
const clamp = (value: number, low: number, high: number) => Math.max(low, Math.min(high, value));

/** Where the feet can be with the whole figure visible. */
const stageOf = (scale: number, { width, height }: World): Box => ({
  left: SIDE * scale,
  top: HEADROOM * scale,
  right: width - SIDE * scale,
  bottom: height - 8 * scale,
});

const keepIn = ({ x, y }: Position, stage: Box): Position => ({
  x: clamp(x, stage.left, stage.right),
  y: clamp(y, stage.top, stage.bottom),
});

const isOn = ({ x, y }: Position, { left, top, right, bottom }: Box) =>
  x >= left && x <= right && y >= top && y <= bottom;

/** The box to keep the feet out of, so that the whole figure avoids the obstacle. */
function grow({ left, top, right, bottom }: Box, scale: number): Box {
  return {
    left: left - SIDE * scale,
    top: top - 8 * scale,
    right: right + SIDE * scale,
    bottom: bottom + HEADROOM * scale,
  };
}

/** What to go around. A passage too narrow for one figure is closed. */
function boxesOf(scale: number, world: World): Box[] {
  const stage = stageOf(scale, world);
  return world.obstacles.map((obstacle) => {
    const box = grow(obstacle, scale);
    if (box.left - stage.left < PASSAGE * scale) box.left = -world.width;
    if (stage.right - box.right < PASSAGE * scale) box.right = 2 * world.width;
    return box;
  });
}

const isInside = ({ x, y }: Position, box: Box) =>
  x > box.left && x < box.right && y > box.top && y < box.bottom;

function moveOut(point: Position, box: Box, stage: Box): Position {
  if (!isInside(point, box)) return point;
  const exits = [
    { x: box.left, y: point.y },
    { x: box.right, y: point.y },
    { x: point.x, y: box.top },
    { x: point.x, y: box.bottom },
  ].filter((exit) => isOn(exit, stage));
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
function nextStep(from: Position, target: Position, boxes: readonly Box[], stage: Box): Position {
  const box = boxes.find((candidate) => crosses(from, target, candidate));
  if (box === undefined) return target;
  const corners = [
    { x: box.left, y: box.top },
    { x: box.right, y: box.top },
    { x: box.left, y: box.bottom },
    { x: box.right, y: box.bottom },
  ].filter(
    (corner) => isOn(corner, stage) && distance(from, corner) > EDGE && !crosses(from, corner, box),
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

/** The ground below the text, or everywhere around it when there is no room below. */
function findGround(scale: number, world: World): Box {
  const lowest = Math.max(0, ...world.obstacles.map((box) => grow(box, scale).bottom));
  const bottom = world.height - 12 * scale;
  const top = bottom - lowest > 60 * scale ? lowest : 0;
  return {
    left: SIDE * scale,
    top: Math.max(top, HEADROOM * scale),
    right: world.width - SIDE * scale,
    bottom,
  };
}

/** How many figures fill the ground without a crush. */
export function countFor(scale: number, world: World): number {
  const { left, top, right, bottom } = findGround(scale, world);
  const area = Math.max(0, right - left) * Math.max(0, bottom - top);
  return clamp(Math.round(area / (SPACING * scale) ** 2), 6, 32);
}

/** Spreads homes evenly: each one is the most isolated of a few random places. */
function findHomes(count: number, scale: number, world: World): Position[] {
  const random = createRandom();
  const ground = findGround(scale, world);
  const boxes = boxesOf(scale, world);
  const homes: Position[] = [];
  const isolation = (place: Position) =>
    boxes.some((box) => isInside(place, box))
      ? -1
      : Math.min(Infinity, ...homes.map((home) => distance(home, place)));
  while (homes.length < count) {
    const places = Array.from({ length: 40 }, () => ({
      x: ground.left + random() * (ground.right - ground.left),
      y: ground.top + random() * (ground.bottom - ground.top),
    }));
    homes.push(places.reduce((best, place) => (isolation(place) > isolation(best) ? place : best)));
  }
  return homes.sort((a, b) => a.x - b.x);
}

/** Someone who waits outside. It gets its place and its home from fitCrowd. */
function createRunner(index: number, random: () => number): Runner {
  return {
    who: NAMES[index % NAMES.length] ?? "claude",
    owner: index % 2 === 0 ? "mine" : "theirs",
    x: 0,
    y: 0,
    scale: 1,
    facing: random() < 0.5 ? 1 : -1,
    phase: random() * Math.PI * 2,
    stride: 0,
    home: { x: 0, y: 0 },
    radius: 41 + random() * 10,
    reach: 220 + random() * 80,
    speed: 290 + random() * 60,
    reaction: 0.1 + random() * 0.4,
    seen: null,
    late: 0,
    goal: { x: 0, y: 0 },
    step: { x: 0, y: 0 },
    closest: Infinity,
    stuck: 0,
    glance: random() * 8,
  };
}

/**
 * Fits the crowd to a new world: how many there are, and where they live. The new
 * ones wait just outside the edges, so that they run in.
 */
export function fitCrowd(crowd: readonly Runner[], count: number, scale: number, world: World) {
  const random = createRandom();
  const boxes = boxesOf(scale, world);
  const homes = findHomes(count, scale, world);
  const kept = crowd.slice(0, count);
  const fresh = homes.slice(kept.length).map((_, index) => {
    const runner = createRunner(kept.length + index, random);
    return { ...runner, x: random() * world.width };
  });
  // From left to right, so that nobody has to cross the page.
  const everyone = [...kept, ...fresh].sort((a, b) => a.x - b.x);
  everyone.forEach((runner, index) => {
    const home = homes[index] ?? runner.home;
    Object.assign(runner, { scale, home });
    if (fresh.includes(runner)) {
      const side = home.x < world.width / 2 ? -1 : 1;
      runner.x = home.x + side * (world.width / 2 + 60);
      runner.y = home.y;
    } else if (boxes.some((box) => crosses(runner, home, box))) {
      // The text moved in between, and there may be no way around it.
      Object.assign(runner, home);
    }
  });
  return everyone;
}

export const createCrowd = (count: number, scale: number, world: World) =>
  fitCrowd([], count, scale, world);

/** Puts everyone home at once, for people who prefer no motion. */
export function settle(crowd: Runner[], world: World) {
  for (const runner of crowd) {
    Object.assign(runner, keepOut(runner.home, runner.scale, world), { stride: 0, seen: null });
  }
  sortByDepth(crowd);
}

/** The closest ones are drawn last. */
function sortByDepth(crowd: Runner[]) {
  crowd.sort((a, b) => a.y - b.y);
}

function keepOut(place: Position, scale: number, world: World): Position {
  const stage = stageOf(scale, world);
  return boxesOf(scale, world).reduce(
    (point, box) => moveOut(point, box, stage),
    keepIn(place, stage),
  );
}

/** Follows the pointer with a delay, which differs for everyone. */
function notice(runner: Runner, pointer: Position | null, seconds: number) {
  const { seen } = runner;
  const moved =
    pointer === null || seen === null ? pointer !== seen : distance(pointer, seen) > NOTICES;
  runner.late = moved ? runner.late + seconds : 0;
  if (runner.late > runner.reaction) {
    runner.seen = pointer;
    runner.late = 0;
  }
}

const waistAt = ({ x, y }: Position, scale: number): Position => ({ x, y: y + WAIST * scale });

/** Toward the pointer, but never too far from home. So the crowd leans, and stays spread. */
function goalOf({ seen, home, reach, scale }: Runner, world: World): Position {
  if (seen === null) return keepOut(home, scale, world);
  const wanted = waistAt(seen, scale);
  const share = Math.min(1, (reach * scale) / Math.max(1, distance(home, wanted)));
  const place = {
    x: home.x + (wanted.x - home.x) * share,
    y: home.y + (wanted.y - home.y) * share,
  };
  return keepOut(place, scale, world);
}

/** Runs to its goal, and stops there, next to the pointer, or once others block the way. */
function run(runner: Runner, world: World, seconds: number) {
  const { scale, seen } = runner;
  const stage = stageOf(scale, world);
  const isOnStage = isOn(runner, stage);
  const goal = goalOf(runner, world);
  runner.goal = goal;
  const left = distance(runner, goal);
  const isNextToPointer =
    seen !== null && distance(runner, waistAt(seen, scale)) < (POINTER + runner.radius) * scale;
  if (isOnStage && (left < ARRIVED * scale || isNextToPointer)) {
    Object.assign(runner, { closest: Infinity, stuck: 0 });
    return;
  }

  // From outside, it first comes straight in.
  const step = isOnStage
    ? nextStep(runner, goal, boxesOf(scale, world), stage)
    : keepIn(runner, stage);
  if (distance(runner.step, step) > ARRIVED * scale) {
    Object.assign(runner, { step, closest: Infinity, stuck: 0 });
  }
  const way = distance(runner, step);
  if (way < runner.closest - scale) Object.assign(runner, { closest: way, stuck: 0 });
  else runner.stuck += seconds;
  if (runner.stuck > GIVES_UP_AFTER) {
    if (seen !== null || runner.stuck < TRIES_AGAIN_AFTER) return;
    Object.assign(runner, { closest: Infinity, stuck: 0 });
  }

  const speed = Math.min(runner.speed * scale, left * 6 + 40);
  const share = Math.min(1, (speed * seconds) / way);
  runner.x += (step.x - runner.x) * share;
  runner.y += (step.y - runner.y) * share;
}

/** Around the pointer, the first ones there keep their place. At home, they let others pass. */
const priority = (runner: Runner) =>
  distance(runner, runner.goal) * (runner.seen === null ? -1 : 1);

/**
 * Clears the personal space of everyone. The one with priority keeps its place, and
 * pushes the others back.
 */
function keepApart(crowd: readonly Runner[], world: World) {
  const inOrder = [...crowd].sort((a, b) => priority(a) - priority(b));
  for (let round = 0; round < ROUNDS; round += 1) {
    inOrder.forEach((one, index) => {
      for (const other of inOrder.slice(index + 1)) {
        const gap = distance(one, other);
        const room = (one.radius + other.radius) * one.scale;
        if (gap >= room) continue;
        const push = gap === 0 ? { x: 1, y: 0 } : { x: other.x - one.x, y: other.y - one.y };
        const share = (room - gap) / (gap || 1);
        // Against a wall there is no room to move back, so then both of them move.
        const given = round < ROUNDS / 2 ? 0 : 0.5;
        one.x -= push.x * share * given;
        one.y -= push.y * share * given;
        other.x += push.x * share * (1 - given);
        other.y += push.y * share * (1 - given);
      }
    });
    for (const runner of crowd) Object.assign(runner, keepOut(runner, runner.scale, world));
  }
}

/** Moves the legs as fast as the ground goes by, whatever the runner wanted. */
function animate(runner: Runner, from: Position, seconds: number) {
  const { scale, seen } = runner;
  const moved = distance(from, runner);
  const pace = moved / seconds / scale;
  const stride = pace < 25 ? 0 : Math.min(1, pace / 170);
  runner.stride += (stride - runner.stride) * Math.min(1, seconds * 12);
  runner.phase += (moved / (92 * scale)) * Math.PI * 2;

  if (stride > 0) {
    if (Math.abs(runner.x - from.x) > moved / 4) runner.facing = runner.x > from.x ? 1 : -1;
  } else if (seen !== null) {
    if (Math.abs(seen.x - runner.x) > 10 * scale) runner.facing = seen.x > runner.x ? 1 : -1;
  } else {
    runner.glance -= seconds;
    if (runner.glance < 0) {
      runner.facing = runner.facing === 1 ? -1 : 1;
      runner.glance = 3 + Math.random() * 7;
    }
  }
}

export function stepCrowd(crowd: Runner[], world: World, seconds: number) {
  if (seconds === 0) return;
  const before = crowd.map(({ x, y }) => ({ x, y }));
  for (const runner of crowd) {
    notice(runner, world.pointer, seconds);
    run(runner, world, seconds);
  }
  // Those who come in from outside do not push anyone yet.
  keepApart(
    crowd.filter((runner) => isOn(runner, stageOf(runner.scale, world))),
    world,
  );
  crowd.forEach((runner, index) => {
    animate(runner, before[index] ?? runner, seconds);
  });
  sortByDepth(crowd);
}
