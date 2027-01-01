import { drawSprite, wholePixels } from "./drawSprite";
import { SHRINE } from "./festival";
import { rabbit } from "./rabbit";
import type { Stage } from "./runCanvas";

const STEPS = 4;
/** Steps per second of people who carry something together. */
const PACE = 6;
/** From the middle of the beam to each one who carries it, and how high it is, in cells. */
const SHOULDER = { x: 33, y: 27 };
const SIZE = { width: 110, height: 60 };

/** Your agent and the one of a teammate carry a small shrine together. */
export function drawProcession({ ctx, width, height, colors }: Stage, seconds: number) {
  const room = Math.min(width / SIZE.width, height / SIZE.height);
  const cell = wholePixels(ctx, Math.max(1, Math.floor(room)));
  const step = Math.floor(seconds * PACE) % STEPS;
  const middle = Math.round(width / 2);
  const lift = SHOULDER.y + (step % 2);
  drawSprite(ctx, SHRINE, { x: middle, y: height - lift * cell, cell }, colors);

  for (const [agent, owner, side, ahead] of [
    ["claude", "mine", -1, 0],
    ["codex", "theirs", 1, 2],
  ] as const) {
    const look = { agent, pose: "run", step: (step + ahead) % STEPS, isWalking: true } as const;
    const x = middle + side * SHOULDER.x * cell;
    drawSprite(ctx, rabbit(look), { x, y: height, cell, owner, hasHalo: true }, colors);
  }
}
