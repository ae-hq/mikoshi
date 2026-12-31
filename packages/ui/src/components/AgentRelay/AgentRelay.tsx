import { useEffect, useRef } from "react";

import { drawRelay } from "../../figure/drawRelay";
import { relayAt, type RelayMode } from "../../figure/relay";
import { runCanvas } from "../../figure/runCanvas";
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
  const ref = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    if (ref.current === null) return;
    let elapsed = 0;
    return runCanvas(ref.current, ({ ctx, width, height, colors, still }, seconds) => {
      elapsed += seconds;
      drawRelay(ctx, relayAt(still ? STILL_AT : elapsed, mode, { width, height }), colors);
    });
  }, [mode]);

  return (
    <canvas
      ref={ref}
      aria-hidden="true"
      className={cn("h-44 w-full fill-figure text-figure-line accent-brand-vivid", className)}
    />
  );
}
