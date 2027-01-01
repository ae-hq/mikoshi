import { type Agent, AGENTS, PLAIN_EYES } from "./agents";
import { drawBody, type Pose } from "./body";
import {
  Drawing,
  flip,
  flipPoints,
  move,
  movePoints,
  type Point,
  repeat,
  type Shape,
  shape,
} from "./grid";
import { remember } from "./remember";

/** What an agent is doing. Its ears say it, and its face too when it matters. */
export type Mood = "ready" | "listening" | "answered" | "waiting" | "asleep" | "failed";

export type HeadLook = {
  /** Without one, it is any agent, with plain eyes. */
  agent?: Agent | undefined;
  mood?: Mood;
  /** Mirrors what has a direction, for a sprite that is drawn facing left. */
  isMirrored?: boolean;
};

export type RabbitLook = HeadLook & {
  pose?: Pose;
  /** From 0 to 3, the step of a run. */
  step?: number;
  /** Keeps the ears up during a run, as when someone walks. */
  isWalking?: boolean;
};

const HEAD = shape(
  [0, -5, 5],
  [1, -7, 7],
  [2, -8, 8],
  ...repeat(2, [3, -9, 9]),
  ...repeat(5, [5, -10, 10]),
  [10, -9, 9],
  [11, -8, 8],
  [12, -6, 6],
);

/** The right ear, and the line inside it. The left one is its mirror. */
const EARS = {
  up: {
    cells: shape([-9, 4, 6], ...repeat(10, [-8, 3, 7])),
    inside: [...shape(...repeat(6, [-7, 5, 5])).values()],
  },
  out: {
    cells: shape(
      [-9, 7, 9],
      ...repeat(2, [-8, 6, 10]),
      [-6, 5, 10],
      [-5, 5, 9],
      [-4, 4, 9],
      ...repeat(2, [-3, 4, 8]),
      ...repeat(3, [-1, 3, 7]),
    ),
    inside: [
      ...shape([-7, 8, 8], [-6, 8, 8], [-5, 7, 7], [-4, 7, 7], [-3, 6, 6], [-2, 6, 6]).values(),
    ],
  },
  folded: {
    cells: shape(
      [-6, 4, 9],
      [-5, 3, 11],
      ...repeat(2, [-4, 3, 12]),
      ...repeat(2, [-2, 3, 7, 9, 12]),
      [0, 3, 7, 10, 11],
      [1, 3, 7],
    ),
    inside: [...shape([-4, 6, 9]).values()],
  },
  droopy: {
    cells: shape(
      [-1, 4, 8],
      [0, 4, 10],
      [1, 5, 12],
      [2, 8, 13],
      [3, 9, 14],
      ...repeat(5, [4, 10, 14]),
      [9, 11, 13],
    ),
    inside: [...shape(...repeat(4, [4, 12, 12])).values()],
  },
  flat: {
    cells: shape([0, 4, 14], [1, 4, 16], [2, 4, 17], [3, 5, 17], [4, 6, 16]),
    inside: [...shape([2, 10, 13]).values()],
  },
};

const EARS_OF: Record<Mood, readonly [left: keyof typeof EARS, right: keyof typeof EARS]> = {
  ready: ["up", "up"],
  listening: ["up", "folded"],
  answered: ["out", "out"],
  waiting: ["folded", "up"],
  asleep: ["droopy", "droopy"],
  failed: ["flat", "flat"],
};

/** An ear in the wind of a run. Its slope is how far it leans at each row. */
function leaningEar(x: number, slope: number) {
  const at = (y: number) => x - Math.round((1 - y) * slope);
  const rows = Array.from({ length: 9 }, (_, index) => index - 7);
  return {
    cells: shape(
      ...rows.map((y) => [y, at(y) + (y === -7 ? 1 : 0), at(y) + (y === -7 ? 3 : 4)] as const),
    ),
    inside: rows.slice(2, 7).map((y): Point => [at(y) + 2, y]),
  };
}
const EAR_ROOTS = [-5, 3];
const EARS_IN_THE_WIND = [0.75, 0.5].map((slope) =>
  EAR_ROOTS.map((root) => leaningEar(root, slope)),
);

/** Eyes that say more than who it is. */
const EYES_OF: Partial<Record<Mood, Shape>> = {
  asleep: shape([6, -7, -7, -4, -4, 4, 4, 7, 7], [7, -6, -5, 5, 6]),
  answered: shape([5, -6, -5, 5, 6], [6, -7, -7, -4, -4, 4, 4, 7, 7]),
  failed: shape(
    [4, -6, -6, -4, -4, 4, 4, 6, 6],
    [5, -5, -5, 5, 5],
    [6, -6, -6, -4, -4, 4, 4, 6, 6],
  ),
};

const SMILE = shape([8, -2, -2, 0, 0, 2, 2], [9, -1, -1, 1, 1]);
const MOUTH_OF: Partial<Record<Mood, Shape>> = {
  asleep: shape([9, 0, 1]),
  waiting: shape([8, -1, 1], [9, -1, -1, 1, 1], [10, -1, 1]),
  failed: shape([9, -2, 2]),
};
const CHEEKS: readonly Point[] = [
  [-8, 8],
  [8, 8],
];

function eyesOf({ agent, mood = "ready", isMirrored = false }: HeadLook): readonly Point[] {
  const eyes = EYES_OF[mood] ?? (agent === undefined ? PLAIN_EYES : AGENTS[agent].eyes);
  return [...(isMirrored ? flip(eyes) : eyes).values()];
}

type Place = {
  dx: number;
  top: number;
  /** How far the face is turned. */
  look: number;
  /** 0 or 1 in the wind of a run, or null when the ears say the mood. */
  wind: number | null;
};

function drawHead(drawing: Drawing, look: HeadLook, place: Place) {
  const { mood = "ready" } = look;
  const { dx, top, wind } = place;
  const head = move(HEAD, dx, top);
  const sides = ([-1, 1] as const).map((side, index) => {
    const name = EARS_OF[mood][index] ?? "up";
    const { cells, inside } = EARS[name];
    return {
      name,
      cells: move(side === 1 ? cells : flip(cells), dx, top),
      inside: movePoints(side === 1 ? inside : flipPoints(inside), dx, top),
      /** The line of the head stops where the ear starts. */
      root: shape(...repeat(2, side === 1 ? [0, 4, 6] : [0, -6, -4])),
    };
  });
  const drawEars = (ears: typeof sides) => {
    for (const { cells, inside } of ears) {
      drawing.cutAround(cells);
      drawing.paint(cells, "fur");
      drawing.dots(inside, "face");
    }
  };

  const windy = wind === null ? undefined : EARS_IN_THE_WIND[wind];
  if (windy !== undefined) {
    for (const { cells, inside } of windy) {
      drawing.paint(move(cells, dx, top), "fur");
      drawing.dots(movePoints(inside, dx, top), "face");
    }
  } else if (mood !== "asleep") {
    drawEars(sides);
  }

  drawing.paint(head, "fur");
  const roots =
    windy === undefined
      ? sides.filter(({ name }) => name !== "droopy" && name !== "flat").map(({ root }) => root)
      : EAR_ROOTS.map((root) => shape(...repeat(2, [0, root + 1, root + 3])));
  for (const root of roots) drawing.dots([...move(root, dx, top).values()], "fur");

  const face = (points: readonly Point[]) => {
    drawing.dots(movePoints(points, dx + place.look, top), "face");
  };
  face(eyesOf(look));
  face([...(MOUTH_OF[mood] ?? SMILE).values()]);
  // A cheek that the turned head hides is not drawn.
  if (mood !== "failed") face(CHEEKS.filter(([x]) => Math.abs(x + place.look) < 10));

  // These ears hang in front of the face.
  if (windy === undefined && mood === "asleep") drawEars(sides);
}

const COAT = shape([0, -7, 7], ...repeat(11, [1, -8, 8]), [12, -9, 9]);
const HEM = Array.from({ length: 8 }, (_, index): Point => [index * 2 - 7, 11]);

/** The coat of a festival, with a crest on it and small squares along its hem. */
function drawCoat(drawing: Drawing, top: number, { agent, pose }: RabbitLook) {
  drawing.paint(move(COAT, 0, top), "coat");
  drawing.dots(movePoints(HEM, 0, top), "crest");
  if (agent === undefined) return;
  // A sheet in front of it pushes the crest aside.
  const middle = pose === "hold" ? -1 : 0;
  AGENTS[agent].crest.forEach((row, y) => {
    const left = middle - (row.length - 1) / 2;
    for (const { index } of row.matchAll(/#/g)) drawing.set(left + index, top + 1 + y, "crest");
  });
}

/** An agent, looking to the right. It fits in 36 by 36 cells in every pose. */
export const rabbit = remember((look: RabbitLook) => {
  const { pose = "stand", step = 0, isWalking = false } = look;
  const drawing = new Drawing();
  const isRunning = pose === "run";
  const coatTop = drawBody(drawing, pose, step, {
    legs: "fur",
    hands: "fur",
    sleeves: "coat",
    hasTail: true,
    drawCoat: (target, top) => {
      drawCoat(target, top, look);
    },
  });
  drawHead(drawing, look, {
    dx: isRunning ? 1 : 0,
    top: coatTop - 11,
    look: isRunning ? 2 : pose === "hold" ? 1 : 0,
    wind: isRunning && !isWalking ? step % 2 : null,
  });
  return drawing.finish();
});

/** Only the head, in 36 by 22 cells. */
export const rabbitHead = remember((look: HeadLook) => {
  const drawing = new Drawing();
  drawHead(drawing, look, { dx: 0, top: -13, look: 0, wind: null });
  return drawing.finish();
});
