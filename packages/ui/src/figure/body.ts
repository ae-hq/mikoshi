import { type Drawing, flip, move, repeat, type Role, type Shape, shape } from "./grid";

export type Pose = "stand" | "run" | "wave" | "cheer" | "hold" | "sit";

/** What the body wears, which differs between an agent and a person. */
type Clothes = {
  legs: Role;
  hands: Role;
  sleeves: Role;
  /** Draws what covers the body, its top at a given row. */
  drawCoat: (drawing: Drawing, top: number) => void;
  hasTail: boolean;
};

const LEG = shape([-3, 0, 3], [-2, 0, 3], [-1, 0, 4]);
const LEG_BEHIND = shape([-4, -2, 1], [-3, -4, 1], [-2, -6, -1], [-1, -6, -3]);
const LEG_AHEAD = shape([-4, 0, 3], [-3, 1, 6], [-2, 3, 8], [-1, 5, 8]);
const LEFT_FOOT = shape([-4, 1, 4], [-3, 0, 5], [-2, 0, 5], [-1, 1, 5]);
const RIGHT_FOOT = shape([-4, 1, 4], [-3, 0, 5], [-2, 0, 5], [-1, 0, 4]);

/** Both legs at each of the four steps of a run. */
const STRIDES: readonly (readonly [Shape, Shape])[] = [
  [move(LEG_BEHIND, -4, 0), move(LEG_AHEAD, 2, 0)],
  [move(LEG, -4, -1), move(LEG, 1, 0)],
  [move(LEG_BEHIND, -2, 0), move(LEG_AHEAD, 1, 0)],
  [move(LEG, -5, 0), move(LEG, 2, -1)],
];

const ARM = shape([0, 8, 10], [1, 8, 11], [2, 8, 12], [3, 9, 12], [4, 9, 12]);
const HAND = shape([5, 10, 12], [6, 10, 12]);
const RAISED_ARM = shape([2, 8, 11], [1, 8, 13], [0, 9, 14], [-1, 11, 15], [-2, 12, 15]);
const RAISED_HAND = shape(...repeat(3, [-5, 12, 14]));
const HAND_AHEAD = shape([0, 0, 2], [1, 0, 3], [2, 1, 3]);
const HAND_BEHIND = shape([0, -2, 0], [1, -3, 0], [2, -3, -1]);
const HAND_ON_SHEET = shape([0, 6, 8], [1, 6, 9], [2, 6, 8]);
const TAIL = shape([0, 1, 2], [1, 0, 2], [2, 0, 2], [3, 1, 2]);

const SHEET = shape(...repeat(9, [0, 7, 15]));
const WRITING = shape([2, 9, 13], [4, 9, 13], [6, 9, 11]);

/** Draws a body, and returns the row where the coat starts. */
export function drawBody(drawing: Drawing, pose: Pose, step: number, clothes: Clothes): number {
  const isRunning = pose === "run";
  const top = pose === "sit" ? -13 : isRunning && step % 2 === 1 ? -16 : -15;

  const legs = isRunning ? STRIDES[step % STRIDES.length] : [move(LEG, -6, 0), move(LEG, 2, 0)];
  if (pose !== "sit") for (const leg of legs ?? []) drawing.paint(leg, clothes.legs);

  const arm = (side: 1 | -1, isRaised = false) => {
    const place = (cells: Shape) => move(side === 1 ? cells : flip(cells), 0, top + 1);
    drawing.paint(place(isRaised ? RAISED_HAND : HAND), clothes.hands);
    drawing.paint(place(isRaised ? RAISED_ARM : ARM), clothes.sleeves);
  };
  if (!isRunning) {
    arm(-1, pose === "cheer");
    if (pose !== "hold") arm(1, pose === "cheer" || pose === "wave");
  }

  clothes.drawCoat(drawing, top);

  if (pose === "hold") {
    drawing.paint(move(SHEET, 0, top + 1), "ground");
    drawing.dots([...move(WRITING, 0, top + 1).values()], "line");
    const hand = move(HAND_ON_SHEET, 0, top + 6);
    drawing.cutAround(hand);
    drawing.paint(hand, clothes.hands);
  }
  if (isRunning) {
    const isFirstHalf = step < 2;
    drawing.paint(
      move(HAND_AHEAD, isFirstHalf ? 9 : 8, top + (isFirstHalf ? 4 : 6)),
      clothes.hands,
    );
    drawing.paint(move(HAND_BEHIND, -8, top + (isFirstHalf ? 6 : 4)), clothes.hands);
    if (clothes.hasTail) drawing.paint(move(TAIL, -12, top + 8), clothes.hands);
  }
  if (pose === "sit") {
    drawing.paint(move(LEFT_FOOT, -9, 0), clothes.legs);
    drawing.paint(move(RIGHT_FOOT, 4, 0), clothes.legs);
  }
  return top;
}
