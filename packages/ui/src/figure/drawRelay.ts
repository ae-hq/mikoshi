import { drawFigure, type FigureColors } from "./drawFigure";
import type { Relay, Sheet } from "./relay";

const LINE = 2.7;

/** A sheet of paper with a few lines on it. An answer is in color. */
function drawSheet(
  ctx: CanvasRenderingContext2D,
  { x, y, tilt, kind }: Sheet,
  scale: number,
  colors: FigureColors,
) {
  ctx.save();
  ctx.translate(x, y);
  ctx.scale(scale, scale);
  ctx.rotate(tilt);
  ctx.lineJoin = "round";
  ctx.lineCap = "round";
  ctx.strokeStyle = colors.line;
  ctx.fillStyle = kind === "answer" ? colors.accent : colors.fill;
  ctx.lineWidth = LINE;
  ctx.beginPath();
  ctx.roundRect(-8.5, -11, 17, 22, 2);
  ctx.fill();
  ctx.stroke();
  ctx.lineWidth = 1.8;
  ctx.beginPath();
  for (const [row, end] of [
    [-5, 4],
    [0, 4],
    [5, 0],
  ] as const) {
    ctx.moveTo(-4, row);
    ctx.lineTo(end, row);
  }
  ctx.stroke();
  ctx.restore();
}

/** Drops that fly off the head of someone who runs. */
function drawSweat(ctx: CanvasRenderingContext2D, { person, scale }: Relay, colors: FigureColors) {
  const { x, y, facing, phase, stride } = person;
  ctx.save();
  ctx.translate(x, y);
  ctx.scale(scale * facing, scale);
  ctx.strokeStyle = colors.line;
  ctx.fillStyle = colors.fill;
  ctx.lineWidth = 1.8;
  for (const [index, height] of [-88, -78].entries()) {
    const flight = (phase / (Math.PI * 2) + index / 2) % 1;
    ctx.globalAlpha = stride * (1 - flight);
    ctx.beginPath();
    ctx.ellipse(-25 - flight * 10, height - flight * 5, 3.6, 2.2, 0.4, 0, Math.PI * 2);
    ctx.fill();
    ctx.stroke();
  }
  ctx.restore();
}

export function drawRelay(ctx: CanvasRenderingContext2D, relay: Relay, colors: FigureColors) {
  for (const figure of [relay.left, relay.right, relay.person]) drawFigure(ctx, figure, colors);
  drawSweat(ctx, relay, colors);
  drawSheet(ctx, relay.sheet, relay.scale, colors);
}
