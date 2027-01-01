import type { Figure } from "./drawFigure";

/** A person carries the messages by hand, or they fly from one agent to the other. */
export type RelayMode = "carried" | "direct";
type Sheet = { x: number; y: number; kind: "question" | "answer" };
export type Relay = { left: Figure; right: Figure; person: Figure; sheet: Sheet; scale: number };

type Size = { width: number; height: number };

/** How long each part lasts, in seconds. */
const HANDOVER = 0.6;
const FLIGHT = 1;
const HOLD = 0.7;
const THROW = 0.35;

/** A stride of the run covers this distance. */
const STRIDE = 92;

const clamp = (value: number, low: number, high: number) => Math.max(low, Math.min(high, value));
const smooth = (value: number) => value * value * (3 - 2 * value);

/** How large the figures can be in this room. */
export const relayScale = ({ width, height }: Size) => Math.min(height / 140, width / 330);

function layout({ width, height }: Size, scale: number) {
  const y = height - 4 * scale;
  const stand = { y, scale, phase: 0, stride: 0 };
  const theirs = { ...stand, owner: "theirs" } as const;
  const left: Figure = { ...theirs, who: "codex", x: 48 * scale, facing: 1 };
  const right: Figure = {
    ...stand,
    who: "claude",
    owner: "mine",
    x: width - 48 * scale,
    facing: -1,
  };
  const person: Figure = { ...theirs, who: "person", x: width / 2, facing: 1 };
  return { scale, left, right, person };
}

/** The question goes right, the answer comes back. */
function trip(seconds: number, moving: number, waiting: number) {
  const index = Math.floor(seconds / (moving + waiting));
  const spent = seconds - index * (moving + waiting);
  return {
    index,
    direction: index % 2 === 0 ? (1 as const) : (-1 as const),
    progress: clamp(spent / moving, 0, 1),
    waited: Math.max(0, spent - moving),
  };
}

function carried(seconds: number, size: Size, scale: number): Relay {
  const { left, right, person } = layout(size, scale);
  const start = left.x + 84 * scale;
  const length = right.x - 84 * scale - start;
  const moving = clamp(length / (230 * scale), 0.8, 2.6);
  const { index, direction, progress, waited } = trip(seconds, moving, HANDOVER);

  const done = smooth(progress);
  person.x = start + length * (direction === 1 ? done : 1 - done);
  person.facing = direction;
  person.stride = clamp(6 * progress * (1 - progress), 0, 1);
  person.phase = (((index + done) * length) / (STRIDE * scale)) * Math.PI * 2;

  const answered = waited > HANDOVER / 2;
  const isQuestion = (direction === 1) !== answered;
  const sheet: Sheet = {
    x: person.x + direction * 28 * scale,
    y: person.y - (43 + 2 * person.stride * Math.sin(person.phase * 2)) * scale,
    kind: isQuestion ? "question" : "answer",
  };
  return { left, right, person, sheet, scale };
}

function direct(seconds: number, size: Size, scale: number): Relay {
  const { left, right, person } = layout(size, scale);
  const { direction, progress, waited } = trip(seconds, FLIGHT, HOLD);
  const [from, to] = direction === 1 ? [left, right] : [right, left];

  const flown = progress * FLIGHT;
  const isThrowing = flown < THROW;
  const isCatching = Math.abs(flown + waited - FLIGHT) < THROW / 2;
  if (isThrowing) from.pose = "wave";
  if (isCatching) to.pose = "wave";

  // The one who holds the sheet turns the question into an answer.
  const answered = waited > HOLD / 2;
  const isQuestion = (direction === 1) !== answered;
  const start = from.x + direction * 28 * scale;
  const end = to.x - direction * 28 * scale;
  const sheet: Sheet = {
    x: start + (end - start) * progress,
    y: from.y - (43 + 4 * progress * (1 - progress) * 72) * scale,
    kind: isQuestion ? "question" : "answer",
  };
  person.facing = sheet.x < person.x ? -1 : 1;
  return { left, right, person, sheet, scale };
}

/** Where everyone is at a given time. What they hold follows the scale they are drawn at. */
export function relayAt(
  seconds: number,
  mode: RelayMode,
  size: Size,
  scale = relayScale(size),
): Relay {
  return mode === "carried" ? carried(seconds, size, scale) : direct(seconds, size, scale);
}
