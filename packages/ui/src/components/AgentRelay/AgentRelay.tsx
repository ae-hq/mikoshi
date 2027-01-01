import { useCallback } from "react";

import { wholeScale } from "../../figure/drawFigure";
import { drawRelay } from "../../figure/drawRelay";
import { relayAt, type RelayMode, relayScale } from "../../figure/relay";
import { FIGURE_COLORS, type Stage } from "../../figure/runCanvas";
import { useScene } from "../../figure/useScene";
import { cn } from "../../lib/cn";

export type AgentRelayProps = {
  mode: RelayMode;
  className?: string;
};

/** The moment that tells the story best, for people who prefer no motion. */
const STILL_AT = 0.5;

/**
 * Two agents that exchange sheets of paper. A person runs between them with each
 * one, or they throw them to each other while the person watches. Decorative, so
 * say the same thing in the text.
 */
export function AgentRelay({ mode, className }: AgentRelayProps) {
  const draw = useCallback(
    ({ ctx, width, height, colors, still }: Stage, elapsed: number) => {
      const size = { width, height };
      const scale = wholeScale(ctx, relayScale(size));
      drawRelay(ctx, relayAt(still ? STILL_AT : elapsed, mode, size, scale), colors);
    },
    [mode],
  );
  const ref = useScene(draw);

  return (
    <canvas ref={ref} aria-hidden="true" className={cn("h-44 w-full", FIGURE_COLORS, className)} />
  );
}
