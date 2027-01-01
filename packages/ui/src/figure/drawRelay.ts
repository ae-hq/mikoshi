import { cellOf, drawFigure } from "./drawFigure";
import { type Colors, drawSprite } from "./drawSprite";
import { ANSWER, DROP, QUESTION } from "./festival";
import type { Relay } from "./relay";

/** Drops that fly off the head of someone who runs, from the back of the head. */
function drawSweat(ctx: CanvasRenderingContext2D, { person, scale }: Relay, colors: Colors) {
  const { x, y, facing, phase, stride } = person;
  const cell = cellOf(ctx, scale);
  for (const [index, height] of [88, 76].entries()) {
    const flight = (phase / (Math.PI * 2) + index / 2) % 1;
    if (stride < 0.5 || flight > 0.7) continue;
    const place = {
      x: x - facing * (34 + flight * 12) * scale,
      y: y - (height + flight * 6) * scale,
    };
    drawSprite(ctx, DROP, { ...place, cell, facing }, colors);
  }
}

export function drawRelay(ctx: CanvasRenderingContext2D, relay: Relay, colors: Colors) {
  const { left, right, person, sheet, scale } = relay;
  for (const figure of [left, right, person]) drawFigure(ctx, figure, colors);
  drawSweat(ctx, relay, colors);
  const { x, y, kind } = sheet;
  const sprite = kind === "answer" ? ANSWER : QUESTION;
  drawSprite(ctx, sprite, { x, y, cell: cellOf(ctx, scale), hasHalo: true }, colors);
}
