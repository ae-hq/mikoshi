import type { Role, Sprite } from "./grid";

export type Colors = {
  /** The color of the lines, which is also the one of the text. */
  ink: string;
  /** What is behind the figures. */
  ground: string;
  black: string;
  white: string;
};

/** Your own agent is black, and the ones of others are white, in both modes. */
export type Owner = "mine" | "theirs";

export type Placement = {
  /** Between the feet, on the ground. */
  x: number;
  y: number;
  /** The side of one cell. Take it from wholePixels, or the cells will not join. */
  cell: number;
  owner?: Owner;
  facing?: 1 | -1;
  /** Keeps it apart from what is behind. */
  hasHalo?: boolean;
};

const ratioOf = (ctx: CanvasRenderingContext2D) => ctx.getTransform().a;

/** The size below that covers whole pixels of the screen, so that a figure never outgrows its room. */
export function wholePixels(ctx: CanvasRenderingContext2D, size: number): number {
  const ratio = ratioOf(ctx);
  return Math.max(1, Math.floor(size * ratio)) / ratio;
}

export function drawSprite(
  ctx: CanvasRenderingContext2D,
  sprite: Sprite,
  { x, y, cell, owner = "mine", facing = 1, hasHalo = false }: Placement,
  { ink, ground, black, white }: Colors,
) {
  const [fur, other] = owner === "mine" ? [black, white] : [white, black];
  const colors: Record<Role, string> = {
    line: ink,
    fur,
    face: other,
    coat: other,
    crest: fur,
    ground,
  };

  const ratio = ratioOf(ctx);
  const size = Math.round(cell * ratio);
  ctx.save();
  ctx.setTransform(1, 0, 0, 1, Math.round(x * ratio), Math.round(y * ratio));
  for (const run of hasHalo ? [...sprite.halo, ...sprite.runs] : sprite.runs) {
    ctx.fillStyle = colors[run.role];
    const left = facing === 1 ? run.x : -run.x - run.width;
    ctx.fillRect(left * size, run.y * size, run.width * size, size);
  }
  ctx.restore();
}
