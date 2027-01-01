/** What a cell stands for. drawSprite gives each one its color. */
export type Role = "line" | "fur" | "face" | "coat" | "crest" | "ground";

export type Point = readonly [x: number, y: number];
/** Where a row is, then the first and the last cell of each of its parts. */
export type Row = readonly [y: number, ...ends: number[]];
/** Cells by their position. */
export type Shape = ReadonlyMap<string, Point>;

type Cell = { x: number; y: number; role: Role };
/** Neighbors of a row that look the same. */
type Run = Cell & { width: number };
/** A drawing on a grid. The middle of the feet is at 0, and the ground is under row -1. */
export type Sprite = { runs: readonly Run[]; halo: readonly Run[] };

const SIDES: readonly Point[] = [
  [1, 0],
  [-1, 0],
  [0, 1],
  [0, -1],
];
const CORNERS: readonly Point[] = [
  [1, 1],
  [1, -1],
  [-1, 1],
  [-1, -1],
];

const keyOf = (x: number, y: number) => `${String(x)},${String(y)}`;
const shapeOf = (points: readonly Point[]): Shape =>
  new Map(points.map(([x, y]) => [keyOf(x, y), [x, y]]));

export function shape(...rows: readonly Row[]): Shape {
  const points: Point[] = [];
  for (const [y, ...ends] of rows) {
    for (let index = 0; index < ends.length; index += 2) {
      for (let x = ends[index] ?? 0; x <= (ends[index + 1] ?? 0); x += 1) points.push([x, y]);
    }
  }
  return shapeOf(points);
}

/** The same row, several times down from the first one. */
export const repeat = (count: number, [y, ...ends]: Row): Row[] =>
  Array.from({ length: count }, (_, index) => [y + index, ...ends]);

export const movePoints = (points: readonly Point[], dx: number, dy: number): Point[] =>
  points.map(([x, y]) => [x + dx, y + dy]);
export const flipPoints = (points: readonly Point[]): Point[] => points.map(([x, y]) => [-x, y]);

export const move = (cells: Shape, dx: number, dy: number) =>
  shapeOf(movePoints([...cells.values()], dx, dy));
export const flip = (cells: Shape) => shapeOf(flipPoints([...cells.values()]));

/** Joins the neighbors of a row that look the same, so that there is less to draw. */
function runsOf(cells: ReadonlyMap<string, Cell>): Run[] {
  const runs: Run[] = [];
  for (const cell of [...cells.values()].sort((a, b) => a.y - b.y || a.x - b.x)) {
    const last = runs.at(-1);
    const follows = last?.y === cell.y && last.x + last.width === cell.x && last.role === cell.role;
    if (follows) last.width += 1;
    else runs.push({ ...cell, width: 1 });
  }
  return runs;
}

/** What a cell becomes next to a shape of the same color. The coat never has the color of the fur. */
const CUT: Record<Role, Role> = {
  line: "coat",
  face: "coat",
  coat: "coat",
  fur: "ground",
  crest: "ground",
  ground: "ground",
};

/** Builds a sprite, from the back to the front. */
export class Drawing {
  readonly #cells = new Map<string, Cell>();

  set(x: number, y: number, role: Role) {
    this.#cells.set(keyOf(x, y), { x, y, role });
  }

  dots(points: readonly Point[], role: Role) {
    for (const [x, y] of points) this.set(x, y, role);
  }

  /** Fills a shape, with a line on its edge. */
  paint(cells: Shape, fill: Role) {
    for (const [x, y] of cells.values()) {
      const isEdge = SIDES.some(([dx, dy]) => !cells.has(keyOf(x + dx, y + dy)));
      this.set(x, y, isEdge ? "line" : fill);
    }
  }

  /** Separates a shape from what it is about to cover, when both have the same color. */
  cutAround(cells: Shape) {
    for (const [x, y] of cells.values()) {
      for (const [dx, dy] of SIDES) {
        const key = keyOf(x + dx, y + dy);
        const neighbor = this.#cells.get(key);
        if (neighbor !== undefined && !cells.has(key)) neighbor.role = CUT[neighbor.role];
      }
    }
  }

  finish(): Sprite {
    const halo = new Map<string, Cell>();
    for (const { x, y } of this.#cells.values()) {
      for (const [dx, dy] of [...SIDES, ...CORNERS]) {
        const key = keyOf(x + dx, y + dy);
        if (!this.#cells.has(key)) {
          halo.set(key, { x: x + dx, y: y + dy, role: "ground" });
        }
      }
    }
    return { runs: runsOf(this.#cells), halo: runsOf(halo) };
  }
}
