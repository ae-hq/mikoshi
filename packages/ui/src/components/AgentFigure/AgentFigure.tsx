import { cva, type VariantProps } from "class-variance-authority";
import { useEffect, useRef } from "react";

import { drawFigure } from "../../figure/drawFigure";
import type { Agent } from "../../figure/logos";
import { runCanvas } from "../../figure/runCanvas";
import { cn } from "../../lib/cn";

const agentFigureVariants = cva("fill-figure text-figure-line accent-brand-vivid", {
  variants: {
    size: {
      sm: "size-16",
      md: "size-28",
      lg: "size-44",
    },
  },
  defaultVariants: { size: "md" },
});

export type AgentFigureProps = VariantProps<typeof agentFigureVariants> & {
  agent: Agent;
  motion?: "stand" | "run";
};

/** One agent as a small character. Decorative, so hidden from screen readers. */
export function AgentFigure({ agent, motion = "stand", size }: AgentFigureProps) {
  const ref = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    if (ref.current === null) return;
    const running = motion === "run";
    let phase = 0.9;
    return runCanvas(
      ref.current,
      ({ ctx, width, height, colors }, seconds) => {
        phase += seconds * 13;
        const scale = height / 112;
        const stride = running ? 1 : 0;
        const y = height - 8 * scale;
        drawFigure(ctx, { agent, x: width / 2, y, scale, facing: 1, phase, stride }, colors);
      },
      running,
    );
  }, [agent, motion]);

  return <canvas ref={ref} aria-hidden="true" className={cn(agentFigureVariants({ size }))} />;
}
