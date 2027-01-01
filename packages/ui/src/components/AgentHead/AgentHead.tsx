import { cva, type VariantProps } from "class-variance-authority";

import type { Agent } from "../../figure/agents";
import type { Owner } from "../../figure/drawSprite";
import { type Mood, rabbitHead } from "../../figure/rabbit";
import { PixelArt } from "../PixelArt/PixelArt";

/** A head with its ears up, or spread to the sides. */
const COLUMNS = 36;
const ROWS = 22;

const agentHeadVariants = cva("", {
  variants: {
    // Multiples of 36 by 22 pixels, so that every cell covers whole pixels.
    size: {
      sm: "h-5.5 w-9",
      md: "h-11 w-18",
      lg: "h-22 w-36",
    },
  },
  defaultVariants: { size: "md" },
});

export type AgentHeadProps = VariantProps<typeof agentHeadVariants> & {
  /** Without one, it is any agent. */
  agent?: Agent;
  /** Your own agent is black, and the ones of others are white. */
  owner?: Owner;
  /** What it is doing, said by its ears. */
  mood?: Mood;
  className?: string;
};

/** The head of an agent, for a small place. Decorative, so say its mood in words too. */
export function AgentHead({ agent, owner, mood, size, className }: AgentHeadProps) {
  return (
    <PixelArt
      frames={[rabbitHead({ agent, mood })]}
      columns={COLUMNS}
      rows={ROWS}
      owner={owner}
      className={agentHeadVariants({ size, className })}
    />
  );
}
