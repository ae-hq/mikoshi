import { type Agent, LOGOS } from "./logos";

export type FigureColors = {
  line: string;
  fill: string;
  /** The side of the computer. */
  accent: string;
};

export type Figure = {
  /** An agent has a computer for a head, a person has a face. */
  agent: Agent | "person";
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

const OUTLINE = 2.7;
/** How far each hip is from the middle, and how high. */
const HIP: Point = [3.5, -25];
const CHEST: Point = [2, -50];
const NEAR_SHOULDER: Point = [-3, -50];
const FAR_SHOULDER: Point = [7, -47];
/** The head of an agent is an old computer. */
const COMPUTER = { left: -20, right: 25, top: -23, bottom: 25, depth: 8, corner: 7, tilt: -0.07 };
const SCREEN = { height: 30, logo: 23 };
/** How many points draw each side of a limb. */
const STEPS = 12;

const mix = (still: number, running: number, amount: number) => still + (running - still) * amount;

/** A soft limb: a curve that bends at its joint, and its width from start to end. */
type Limb = { from: Point; joint: Point; to: Point; widths: readonly [number, number] };

/** Follows two bones from a joint. Angles start from straight down and turn forward. */
function bend(
  from: Point,
  [upper, lower]: readonly [number, number],
  [first, second]: readonly [number, number],
  widths: Limb["widths"],
): Limb {
  const joint: Point = [from[0] + Math.sin(first) * upper, from[1] + Math.cos(first) * upper];
  const to: Point = [joint[0] + Math.sin(second) * lower, joint[1] + Math.cos(second) * lower];
  return { from, joint, to, widths };
}

function legOf(phase: number, stride: number, side: number): Limb {
  const thigh = mix(side * 0.06, 0.2 + 1.05 * Math.sin(phase), stride);
  const knee = mix(0.04, 0.2 + 1.6 * Math.max(0, Math.cos(phase) * 0.85 + 0.15), stride);
  return bend([side * HIP[0], HIP[1]], [10, 9.5], [thigh, thigh - knee], [12.5, 8.5]);
}

function armOf(phase: number, stride: number, side: number): Limb {
  const upper = mix(side * 0.38, -1.05 * Math.sin(phase), stride);
  const fore = upper + mix(0.1 - side * 0.38, 1.05, stride);
  return bend(side < 0 ? NEAR_SHOULDER : FAR_SHOULDER, [13.5, 13.5], [upper, fore], [11.5, 6.5]);
}

/** The point of a limb at t, from 0 to 1, with the directions of its end and its front. */
function along({ from, joint, to, widths }: Limb, t: number) {
  const curve = (axis: 0 | 1) =>
    (1 - t) ** 2 * from[axis] + 2 * t * (1 - t) * joint[axis] + t ** 2 * to[axis];
  const slope = (axis: 0 | 1) =>
    (1 - t) * (joint[axis] - from[axis]) + t * (to[axis] - joint[axis]);
  const length = Math.hypot(slope(0), slope(1)) || 1;
  const down: Point = [slope(0) / length, slope(1) / length];
  const front: Point = [down[1], -down[0]];
  return { x: curve(0), y: curve(1), down, front, half: mix(widths[0], widths[1], t) / 2 };
}

/** One side of a limb, from start to end: 1 is its front, -1 its back. */
function sideOf(limb: Limb, side: 1 | -1, start = 0, grow = 0): Point[] {
  return Array.from({ length: STEPS + 1 }, (_, index): Point => {
    const { x, y, front, half } = along(limb, start + ((1 - start) * index) / STEPS);
    return [x + front[0] * side * (half + grow), y + front[1] * side * (half + grow)];
  });
}

function lineThrough(path: Path2D, points: readonly Point[]) {
  for (const [x, y] of points) path.lineTo(x, y);
}

/** A leg with a round hip, that ends in a foot with a pointed toe. */
function legPath(limb: Limb): Path2D {
  const path = new Path2D();
  const hip = along(limb, 0);
  const angle = Math.atan2(hip.down[1], hip.down[0]);
  path.arc(hip.x, hip.y, hip.half, angle + Math.PI / 2, angle - Math.PI / 2);
  const { x, y, down, front } = along(limb, 1);
  const at = (forward: number, below: number) =>
    [x + front[0] * forward + down[0] * below, y + front[1] * forward + down[1] * below] as const;
  lineThrough(path, sideOf(limb, 1));
  path.quadraticCurveTo(...at(8, 0.5), ...at(10.5, 4.5));
  path.quadraticCurveTo(...at(4, 7), ...at(-4.5, 5));
  lineThrough(path, sideOf(limb, -1).reverse());
  path.closePath();
  return path;
}

/**
 * An arm that gets thinner down to a round hand. The line of its front starts
 * lower, so that the shoulder opens into the body.
 */
function armPath(limb: Limb, armpit: number, grow = 0): Path2D {
  const path = new Path2D();
  const { x, y, down, half } = along(limb, 1);
  const angle = Math.atan2(down[1], down[0]);
  lineThrough(path, sideOf(limb, -1, 0, grow));
  path.arc(x, y, half + grow, angle + Math.PI / 2, angle - Math.PI / 2, true);
  lineThrough(path, sideOf(limb, 1, armpit, grow).reverse());
  return path;
}

/** Narrow under the head, wider at the hips. */
function torsoPath(): Path2D {
  const path = new Path2D();
  const [chest, top] = CHEST;
  const [, hip] = HIP;
  path.moveTo(chest - 9.5, top);
  path.quadraticCurveTo(-11, hip - 10, -9.5, hip);
  path.quadraticCurveTo(0, hip + 5, 9.5, hip);
  path.quadraticCurveTo(11.5, hip - 10, chest + 9.5, top);
  path.closePath();
  return path;
}

function drawBody(
  ctx: CanvasRenderingContext2D,
  { phase, stride }: Pick<Figure, "phase" | "stride">,
  colors: FigureColors,
) {
  const farArm = armPath(armOf(phase + Math.PI, stride, 1), 0);
  const farLeg = legPath(legOf(phase + Math.PI, stride, 1));
  const torso = torsoPath();
  const nearLimb = legOf(phase, stride, -1);
  const nearLeg = legPath(nearLimb);
  const nearArm = armOf(phase, stride, -1);

  ctx.strokeStyle = colors.line;
  ctx.fillStyle = colors.fill;

  // Filling a shape hides the inner half of its line, and any line it covers. So
  // the order below joins the legs to the body, with no line between them.
  ctx.lineWidth = OUTLINE * 2;
  ctx.stroke(farArm);
  ctx.fill(farArm);
  ctx.stroke(farLeg);
  ctx.stroke(torso);
  ctx.fill(farLeg);
  ctx.stroke(nearLeg);
  ctx.fill(torso);
  ctx.fill(nearLeg);

  // The fold of the hip, and an arm that is open at the shoulder.
  ctx.lineWidth = OUTLINE;
  const fold = new Path2D();
  lineThrough(fold, sideOf(nearLimb, 1, 0.12, OUTLINE / 2));
  ctx.stroke(fold);
  ctx.fill(armPath(nearArm, 0));
  ctx.stroke(armPath(nearArm, 0.35, OUTLINE / 2));
}

/** A face with short hair, that smiles, or is out of breath when it runs. */
function drawFace(ctx: CanvasRenderingContext2D, stride: number, colors: FigureColors) {
  ctx.lineWidth = OUTLINE;
  ctx.strokeStyle = colors.line;
  ctx.fillStyle = colors.fill;
  ctx.beginPath();
  ctx.ellipse(0, 5, 17.5, 19.5, 0, 0, Math.PI * 2);
  ctx.fill();
  ctx.stroke();

  const hair = new Path2D();
  hair.moveTo(15.5, -6);
  hair.quadraticCurveTo(4, -3, -5, -8);
  hair.quadraticCurveTo(-6, 2, -11, 5);
  hair.quadraticCurveTo(-13, 11, -16.5, 11);
  hair.bezierCurveTo(-25, -8, -14, -22, 1, -21);
  hair.quadraticCurveTo(6, -26, 11, -22);
  hair.quadraticCurveTo(18, -16, 15.5, -6);
  hair.closePath();
  // A light edge, or dark hair would vanish on a dark page.
  ctx.strokeStyle = colors.fill;
  ctx.stroke(hair);
  ctx.strokeStyle = colors.line;
  ctx.fillStyle = colors.line;
  ctx.fill(hair);
  for (const x of [3, 11]) {
    ctx.beginPath();
    ctx.ellipse(x, 5, 1.7, 2.8, 0, 0, Math.PI * 2);
    ctx.fill();
  }
  ctx.beginPath();
  if (stride > 0.3) {
    ctx.ellipse(7, 14, 2.6, 3.4, 0, 0, Math.PI * 2);
    ctx.fill();
  } else {
    ctx.arc(7, 11.5, 3.5, 0.3, Math.PI - 0.3);
    ctx.stroke();
  }
}

/** An old computer, seen a little from the side, with the logo of the agent on its screen. */
function drawComputer(
  ctx: CanvasRenderingContext2D,
  { agent, facing }: { agent: Agent; facing: Figure["facing"] },
  colors: FigureColors,
) {
  const { left, right, top, bottom, depth, corner } = COMPUTER;
  const width = right - left;
  ctx.lineWidth = OUTLINE;
  ctx.strokeStyle = colors.line;

  // The side, with its vents, then the front.
  ctx.fillStyle = colors.accent;
  ctx.beginPath();
  ctx.roundRect(left - depth, top + 2, width, bottom - top - 4, corner);
  ctx.fill();
  ctx.stroke();
  ctx.beginPath();
  for (const y of [-9, -2, 5]) {
    ctx.moveTo(left - depth + 3.5, y);
    ctx.lineTo(left - 1, y);
  }
  ctx.stroke();
  ctx.fillStyle = colors.fill;
  ctx.beginPath();
  ctx.roundRect(left, top, width, bottom - top, corner);
  ctx.fill();
  ctx.stroke();

  // The screen, then the slot and the light under it.
  ctx.lineWidth = OUTLINE * 0.75;
  ctx.beginPath();
  ctx.roundRect(left + 5, top + 5, width - 10, SCREEN.height, 4);
  ctx.stroke();
  ctx.beginPath();
  ctx.moveTo(right - 17, bottom - 6);
  ctx.lineTo(right - 7, bottom - 6);
  ctx.stroke();
  ctx.fillStyle = colors.line;
  ctx.beginPath();
  ctx.arc(left + 8, bottom - 6, 1.7, 0, Math.PI * 2);
  ctx.fill();

  // The figure is mirrored to look left, but its logo is not.
  ctx.translate((left + right) / 2, top + 5 + SCREEN.height / 2);
  ctx.scale((facing * SCREEN.logo) / 24, SCREEN.logo / 24);
  ctx.translate(-12, -12);
  ctx.fill(new Path2D(LOGOS[agent]), "evenodd");
}

export function drawFigure(ctx: CanvasRenderingContext2D, figure: Figure, colors: FigureColors) {
  const { agent, x, y, scale, facing, phase, stride } = figure;
  const lift = stride * Math.abs(Math.cos(phase)) * 3;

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
  const sway = stride * 0.05 * Math.sin(phase * 2);
  if (agent === "person") {
    ctx.rotate(sway);
    drawFace(ctx, stride, colors);
  } else {
    ctx.rotate(COMPUTER.tilt + sway);
    drawComputer(ctx, { agent, facing }, colors);
  }
  ctx.restore();
}
