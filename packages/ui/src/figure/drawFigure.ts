import type { Agent } from "./agents";
import type { Pose } from "./body";
import { type Colors, drawSprite, type Owner, wholePixels } from "./drawSprite";
import { person } from "./person";
import { rabbit } from "./rabbit";

/** Someone in a scene. An agent is a rabbit, a person is not. */
export type Figure = {
  who: Agent | "person";
  owner: Owner;
  /** Where the feet touch the ground. */
  x: number;
  y: number;
  /** 1 draws a figure about 110 pixels tall. */
  scale: number;
  /** 1 looks right, -1 looks left. */
  facing: 1 | -1;
  /** Position in the run cycle, in radians. */
  phase: number;
  /** 0 stands still, 1 runs. */
  stride: number;
  /** What it does when it does not run. */
  pose?: Pose;
};

/** The side of a cell, at a scale of 1. */
const CELL = 3.125;
const STEPS = 4;
/** From this stride, it runs. Below, it only slides to its place. */
const RUNS_FROM = 0.25;

export const cellOf = (ctx: CanvasRenderingContext2D, scale: number) =>
  wholePixels(ctx, CELL * scale);

/** The scale that figures really have once their cells cover whole pixels. */
export const wholeScale = (ctx: CanvasRenderingContext2D, scale: number) =>
  cellOf(ctx, scale) / CELL;

export function drawFigure(ctx: CanvasRenderingContext2D, figure: Figure, colors: Colors) {
  const { who, owner, x, y, scale, facing, phase, stride, pose = "stand" } = figure;
  const turn = (phase / (Math.PI * 2)) % 1;
  const look =
    stride > RUNS_FROM ? ({ pose: "run", step: Math.floor(turn * STEPS) } as const) : { pose };
  const sprite =
    who === "person" ? person(look) : rabbit({ ...look, agent: who, isMirrored: facing === -1 });
  const cell = cellOf(ctx, scale);
  drawSprite(ctx, sprite, { x, y, cell, owner, facing, hasHalo: true }, colors);
}
