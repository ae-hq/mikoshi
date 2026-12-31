import type { Figure } from "./drawFigure";

/** A person carries the messages by hand, or they fly from one agent to the other. */
export type RelayMode = "carried" | "direct";
export type Sheet = { x: number; y: number; tilt: number; kind: "question" | "answer" };
export type Relay = { left: Figure; right: Figure; person: Figure; sheet: Sheet; scale: number };

type Size = { width: number; height: number };

/** How long each part lasts, in seconds. */
const HANDOVER = 0.6;
const FLIGHT = 1;
const HOLD = 0.7;
const THROW = 0.35;

/** A stride of the run covers this distance. */
const STRIDE = 92;
/** The arm in front points forward at this step of the run. */
const ARM_FORWARD = Math.PI * 1.5;

const clamp = (value: number, low: number, high: number) => Math.max(low, Math.min(high, value));
const smooth = (value: number) => value * value * (3 - 2 * value);

function layout({ width, height }: Size) {
  const scale = Math.min(height / 140, width / 330);
  const y = height - 9 * scale;
  const stand = { y, scale, phase: 0.9, stride: 0 };
  const left: Figure = { ...stand, agent: "codex", x: 40 * scale, facing: 1 };
  const right: Figure = { ...stand, agent: "claude", x: width - 40 * scale, facing: -1 };
  const person: Figure = { ...stand, agent: "person", x: width / 2, facing: 1 };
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

function carried(seconds: number, size: Size): Relay {
  const { scale, left, right, person } = layout(size);
  const start = left.x + 60 * scale;
  const length = right.x - 60 * scale - start;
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
    tilt: direction * (0.1 + 0.08 * Math.sin(person.phase)),
    kind: isQuestion ? "question" : "answer",
  };
  return { left, right, person, sheet, scale };
}

function direct(seconds: number, size: Size): Relay {
  const { scale, left, right, person } = layout(size);
  const { direction, progress, waited } = trip(seconds, FLIGHT, HOLD);
  const [from, to] = direction === 1 ? [left, right] : [right, left];

  const flown = progress * FLIGHT;
  const reach = (agent: Figure, amount: number) => {
    agent.phase = ARM_FORWARD;
    agent.stride = 0.7 * Math.sin(clamp(amount, 0, 1) * Math.PI);
  };
  reach(from, flown / THROW);
  reach(to, (flown + waited - FLIGHT + THROW / 2) / THROW);

  // The one who holds the sheet turns the question into an answer.
  const answered = waited > HOLD / 2;
  const isQuestion = (direction === 1) !== answered;
  const start = from.x + direction * 28 * scale;
  const end = to.x - direction * 28 * scale;
  const sheet: Sheet = {
    x: start + (end - start) * progress,
    y: from.y - (43 + 4 * progress * (1 - progress) * 72) * scale,
    tilt: direction * (0.1 + progress * Math.PI * 2),
    kind: isQuestion ? "question" : "answer",
  };
  person.facing = sheet.x < person.x ? -1 : 1;
  return { left, right, person, sheet, scale };
}

/** Where everyone is at a given time. */
export function relayAt(seconds: number, mode: RelayMode, size: Size): Relay {
  return mode === "carried" ? carried(seconds, size) : direct(seconds, size);
}
