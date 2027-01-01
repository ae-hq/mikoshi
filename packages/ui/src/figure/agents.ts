import { type Shape, shape } from "./grid";

export type Agent = "claude" | "codex" | "gemini";

/**
 * What tells an agent from the others: its eyes, and the crest on its coat. The crests
 * are ours, in the style of old family crests. They are not the logos of the companies,
 * whose rules do not allow others to redraw them.
 */
type Marks = {
  /** Both eyes, from the middle of the top of the head. */
  eyes: Shape;
  /** Nine rows, centered on the coat. */
  crest: readonly string[];
};

/** Two dots, for any agent. */
export const PLAIN_EYES = shape([5, -6, -5, 5, 6], [6, -6, -5, 5, 6]);

export const AGENTS: Record<Agent, Marks> = {
  // A ring around a cross
  claude: {
    eyes: PLAIN_EYES,
    crest: [
      "..#####..",
      ".##...##.",
      "##.....##",
      "#...#...#",
      "#..###..#",
      "#...#...#",
      "##.....##",
      ".##...##.",
      "..#####..",
    ],
  },
  // Three bars, and the prompt of a terminal for eyes
  codex: {
    eyes: shape([3, -6, -6], [4, -5, -5], [5, -4, -4], [6, -5, -5], [7, -6, -6, 4, 6]),
    crest: [
      ".........",
      "#########",
      "#########",
      ".........",
      "#########",
      "#########",
      ".........",
      "#########",
      "#########",
    ],
  },
  // Twin diamonds
  gemini: {
    eyes: shape([4, -5, -5, 5, 5], [5, -6, -4, 4, 6], [6, -5, -5, 5, 5]),
    crest: [
      "...........",
      "...........",
      "...#...#...",
      "..###.###..",
      ".####.####.",
      "..###.###..",
      "...#...#...",
      "...........",
      "...........",
    ],
  },
};
