import { Drawing, flip, repeat, shape } from "./grid";

/** The right half of the small shrine, from the ball on its roof to its floor. */
const HALF_SHRINE = shape(
  [-27, 0, 0],
  [-26, 0, 1],
  [-25, 0, 2],
  [-24, 0, 1],
  [-23, 0, 0],
  [-22, 0, 2],
  [-21, 0, 3],
  [-20, 0, 4],
  [-19, 0, 6],
  [-18, 0, 8, 22, 23],
  [-17, 0, 11, 20, 23],
  [-16, 0, 23],
  [-15, 0, 22],
  [-14, 0, 20],
  [-13, 18, 18],
  [-12, 0, 10, 18, 18],
  ...repeat(2, [-11, 8, 10, 17, 19]),
  [-9, 4, 5, 8, 10, 18, 18],
  [-8, 4, 5, 8, 10, 17, 19],
  [-7, 8, 10, 17, 19],
  [-6, 0, 0, 2, 2, 8, 10, 16, 20],
  [-5, 1, 1, 8, 10],
  [-4, 8, 10],
  [-3, 0, 10],
  ...repeat(2, [-2, 0, 14]),
);
/** The beam that people carry on their shoulders. */
const BEAM = shape(...repeat(3, [0, -50, 50]));

/** The shrine that gives Mikoshi its name, on its beam. */
export const SHRINE = (() => {
  const drawing = new Drawing();
  for (const half of [HALF_SHRINE, flip(HALF_SHRINE)]) drawing.dots([...half.values()], "line");
  drawing.dots([...BEAM.values()], "line");
  return drawing.finish();
})();

const SHEET = shape(...repeat(11, [-5, -4, 4]));
const WRITING = [...shape([-3, -2, 2], [-1, -2, 2], [1, -2, 2], [3, -2, 0]).values()];

/** A sheet of paper with a question, its middle at 0. */
export const QUESTION = (() => {
  const drawing = new Drawing();
  drawing.paint(SHEET, "ground");
  drawing.dots(WRITING, "line");
  return drawing.finish();
})();

/** The answer is the reverse of the question. */
export const ANSWER = (() => {
  const drawing = new Drawing();
  drawing.dots([...SHEET.values()], "line");
  drawing.dots(WRITING, "ground");
  return drawing.finish();
})();

/** A drop that flies off someone who runs. */
export const DROP = (() => {
  const drawing = new Drawing();
  drawing.dots([...shape([-2, 0, 0], [-1, -1, 0]).values()], "line");
  return drawing.finish();
})();
