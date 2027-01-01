import { cva, type VariantProps } from "class-variance-authority";

import type { Agent } from "../../figure/agents";
import type { Pose } from "../../figure/body";
import type { Owner } from "../../figure/drawSprite";
import { type Mood, rabbit } from "../../figure/rabbit";
import { PixelArt } from "../PixelArt/PixelArt";

/** Every pose fits in a square of this many cells. */
const CELLS = 36;
const STEPS_OF_A_RUN = [0, 1, 2, 3];

const agentFigureVariants = cva("", {
  variants: {
    // Multiples of 36 pixels, so that every cell covers whole pixels.
    size: {
      sm: "size-18",
      md: "size-27",
      lg: "size-45",
    },
  },
  defaultVariants: { size: "md" },
});

export type AgentFigureProps = VariantProps<typeof agentFigureVariants> & {
  agent: Agent;
  /** Your own agent is black, and the ones of others are white. */
  owner?: Owner;
  pose?: Pose;
  /** What it is doing, said by its ears. */
  mood?: Mood;
  facing?: "left" | "right";
  className?: string;
};

/** One agent as a pixel rabbit. Decorative, so say what it does in words too. */
export function AgentFigure({
  agent,
  owner,
  pose = "stand",
  mood,
  facing = "right",
  size,
  className,
}: AgentFigureProps) {
  const isMirrored = facing === "left";
  const steps = pose === "run" ? STEPS_OF_A_RUN : [0];

  return (
    <PixelArt
      frames={steps.map((step) => rabbit({ agent, pose, mood, step, isMirrored }))}
      columns={CELLS}
      rows={CELLS}
      owner={owner}
      isMirrored={isMirrored}
      className={agentFigureVariants({ size, className })}
    />
  );
}
