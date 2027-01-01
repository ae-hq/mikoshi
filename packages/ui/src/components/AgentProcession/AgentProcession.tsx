import { drawProcession } from "../../figure/drawProcession";
import { FIGURE_COLORS } from "../../figure/runCanvas";
import { useScene } from "../../figure/useScene";
import { cn } from "../../lib/cn";

export type AgentProcessionProps = {
  className?: string;
};

/** Your agent and the one of a teammate carry a small shrine together. Decorative. */
export function AgentProcession({ className }: AgentProcessionProps) {
  const ref = useScene(drawProcession);

  return (
    <canvas ref={ref} aria-hidden="true" className={cn("h-80 w-full", FIGURE_COLORS, className)} />
  );
}
