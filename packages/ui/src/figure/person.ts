import { drawBody, type Pose } from "./body";
import { Drawing, move, movePoints, type Point, repeat, shape } from "./grid";
import { remember } from "./remember";

export type PersonLook = {
  pose?: Pose;
  /** From 0 to 3, the step of a run. */
  step?: number;
};

const HEAD = shape(...repeat(9, [0, -8, 8]), [9, -7, 7], [10, -6, 6], [11, -4, 4]);
const HAIR = shape(
  [-4, -2, 4],
  [-3, -6, 7],
  [-2, -8, 8],
  ...repeat(3, [-1, -9, 9]),
  [2, -9, 6, 8, 9],
  [3, -9, 1, 4, 5, 8, 9],
  [4, -9, -3, 8, 9],
  ...repeat(3, [5, -9, -7]),
);
const EYES = shape([5, -2, -2, 5, 5], [6, -2, -2, 5, 5]);
const SMILE: readonly Point[] = [
  [0, 8],
  [1, 9],
  [2, 9],
  [3, 8],
];
const OUT_OF_BREATH = shape([8, 0, 3], [9, 0, 3]);

const SHIRT = shape([0, -6, 6], ...repeat(8, [1, -7, 7]));
const TROUSERS = shape(...repeat(4, [9, -7, 7]));

/** Someone of the team: bare-headed, in a plain shirt. People are not rabbits. */
export const person = remember(({ pose = "stand", step = 0 }: PersonLook) => {
  const drawing = new Drawing();
  const isRunning = pose === "run";
  const top = drawBody(drawing, pose, step, {
    legs: "coat",
    hands: "fur",
    sleeves: "fur",
    hasTail: false,
    drawCoat: (target, row) => {
      target.paint(move(TROUSERS, 0, row), "coat");
      target.paint(move(SHIRT, 0, row), "fur");
    },
  });
  const dx = isRunning ? 1 : 0;
  const head = top - 11;
  drawing.cutAround(move(HEAD, dx, head));
  drawing.paint(move(HEAD, dx, head), "fur");
  drawing.paint(move(HAIR, dx, head), "coat");
  drawing.dots([...move(EYES, dx, head).values()], "face");
  const mouth = isRunning ? [...OUT_OF_BREATH.values()] : SMILE;
  drawing.dots(movePoints(mouth, dx, head), "face");
  return drawing.finish();
});
