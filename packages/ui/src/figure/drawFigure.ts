import { type Agent, LOGOS } from "./logos";

export type FigureColors = { line: string; fill: string };

export type Figure = {
  agent: Agent;
  /** Where the feet touch the ground. */
  x: number;
  y: number;
  /** 1 draws a figure about 100 pixels tall. */
  scale: number;
  /** 1 looks right, -1 looks left. */
  facing: 1 | -1;
  /** Position in the run cycle, in radians. */
  phase: number;
  /** 0 stands still, 1 runs. Values between blend the two. */
  stride: number;
};

type Point = readonly [x: number, y: number];

const OUTLINE = 2.8;
const HIP: Point = [0, -28];
const SHOULDER: Point = [1, -43];
/** The head is a thick coin, seen a little from the side. */
const COIN = { width: 23, height: 25.5, depth: 9 };
const LOGO_SIZE = 27;

const mix = (still: number, running: number, amount: number) => still + (running - still) * amount;

/** Follows bones from a joint. Angles start from straight down and turn forward. */
function chain(start: Point, bones: readonly (readonly [length: number, angle: number])[]) {
  const points: Point[] = [start];
  let [x, y] = start;
  for (const [length, angle] of bones) {
    x += Math.sin(angle) * length;
    y += Math.cos(angle) * length;
    points.push([x, y]);
  }
  return points;
}

function leg(phase: number, stride: number, side: number) {
  const thigh = mix(side * 0.2, 0.2 + 0.95 * Math.sin(phase), stride);
  const bend = mix(0.04, 0.25 + 1.25 * Math.max(0, Math.cos(phase) * 0.85 + 0.15), stride);
  const shin = thigh - bend;
  return chain(HIP, [
    [13, thigh],
    [12, shin],
    [6, shin + 1.4],
  ]);
}

function arm(phase: number, stride: number, side: number) {
  const upper = mix(side * 0.62, -1.1 * Math.sin(phase), stride);
  return chain(SHOULDER, [
    [10, upper],
    [9.5, upper + mix(0.1 - side * 0.35, 1.25, stride)],
  ]);
}

function trace(ctx: CanvasRenderingContext2D, points: readonly Point[], width: number) {
  ctx.lineWidth = width;
  ctx.beginPath();
  points.forEach(([x, y], index) => {
    const next = points[index + 1];
    if (index === 0) ctx.moveTo(x, y);
    else if (next === undefined) ctx.lineTo(x, y);
    else ctx.arcTo(x, y, next[0], next[1], 5);
  });
  ctx.stroke();
}

function drawBody(
  ctx: CanvasRenderingContext2D,
  { phase, stride }: Pick<Figure, "phase" | "stride">,
  colors: FigureColors,
) {
  const parts = {
    farArm: { points: arm(phase + Math.PI, stride, 1), width: 11 },
    farLeg: { points: leg(phase + Math.PI, stride, 1), width: 12.5 },
    torso: { points: [SHOULDER, HIP], width: 25 },
    nearLeg: { points: leg(phase, stride, -1), width: 12.5 },
    nearArm: { points: arm(phase, stride, -1), width: 11 },
  };
  const outline = ({ points, width }: { points: Point[]; width: number }) => {
    ctx.strokeStyle = colors.line;
    trace(ctx, points, width);
  };
  const fill = ({ points, width }: { points: Point[]; width: number }) => {
    ctx.strokeStyle = colors.fill;
    trace(ctx, points, width - 2 * OUTLINE);
  };

  // The order joins the legs to the torso, with no line between them.
  outline(parts.farArm);
  fill(parts.farArm);
  outline(parts.farLeg);
  outline(parts.torso);
  fill(parts.farLeg);
  outline(parts.nearLeg);
  fill(parts.torso);
  fill(parts.nearLeg);
  outline(parts.nearArm);
  fill(parts.nearArm);
}

/** A coin with the logo of the agent on its face. */
function drawHead(
  ctx: CanvasRenderingContext2D,
  { agent, facing }: Pick<Figure, "agent" | "facing">,
  colors: FigureColors,
) {
  const { width, height, depth } = COIN;
  ctx.lineWidth = OUTLINE;
  ctx.strokeStyle = colors.line;

  ctx.fillStyle = colors.fill;
  ctx.beginPath();
  ctx.moveTo(0, -height);
  ctx.lineTo(-depth, -height);
  ctx.ellipse(-depth, 0, width, height, 0, -Math.PI / 2, Math.PI / 2, true);
  ctx.lineTo(0, height);
  ctx.closePath();
  ctx.fill();
  ctx.stroke();

  ctx.beginPath();
  for (let angle = -1; angle <= 1; angle += 0.4) {
    const x = -Math.cos(angle) * width;
    const y = Math.sin(angle) * height;
    ctx.moveTo(x, y);
    ctx.lineTo(x - depth, y);
  }
  ctx.stroke();

  ctx.beginPath();
  ctx.ellipse(0, 0, width, height, 0, 0, Math.PI * 2);
  ctx.fill();
  ctx.stroke();

  // The figure is mirrored to look left, but its logo is not.
  ctx.scale((facing * LOGO_SIZE) / 24, LOGO_SIZE / 24);
  ctx.translate(-12, -12);
  ctx.fillStyle = colors.line;
  ctx.fill(new Path2D(LOGOS[agent]), "evenodd");
}

export function drawFigure(ctx: CanvasRenderingContext2D, figure: Figure, colors: FigureColors) {
  const { x, y, scale, facing, phase, stride } = figure;
  const lift = stride * Math.abs(Math.cos(phase)) * 5;

  ctx.save();
  ctx.lineCap = "round";
  ctx.lineJoin = "round";
  ctx.translate(x, y);
  ctx.scale(scale * facing, scale);

  ctx.fillStyle = colors.line;
  ctx.beginPath();
  ctx.ellipse(0, 1, 23 - lift * 0.6, 6 - lift * 0.2, 0, 0, Math.PI * 2);
  ctx.fill();

  ctx.translate(0, -lift);
  ctx.rotate(stride * 0.1);
  drawBody(ctx, figure, colors);

  ctx.translate(3, -75);
  ctx.rotate(-0.12 + stride * 0.05 * Math.sin(phase * 2));
  drawHead(ctx, figure, colors);
  ctx.restore();
}
