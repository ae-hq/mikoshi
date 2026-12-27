import { type ComponentProps, useEffect, useRef } from "react";

import {
  type Box,
  createCrowd,
  type Position,
  type Runner,
  settle,
  stepCrowd,
} from "../../figure/crowd";
import { drawFigure } from "../../figure/drawFigure";
import { runCanvas } from "../../figure/runCanvas";
import { cn } from "../../lib/cn";

export type AgentCrowdProps = ComponentProps<"div">;

/** Below this width, figures are smaller. */
const NARROW = 700;

function readObstacles(root: HTMLElement, origin: DOMRect): Box[] {
  return [...root.querySelectorAll("[data-obstacle]")].map((element) => {
    const { left, top, right, bottom } = element.getBoundingClientRect();
    return {
      left: left - origin.left,
      top: top - origin.top,
      right: right - origin.left,
      bottom: bottom - origin.top,
    };
  });
}

/**
 * Agents that run after the pointer, over the content. They go around any
 * element that has a data-obstacle attribute, so that text stays readable.
 */
export function AgentCrowd({ className, children, ...props }: AgentCrowdProps) {
  const rootRef = useRef<HTMLDivElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const root = rootRef.current;
    const canvas = canvasRef.current;
    if (root === null || canvas === null) return;

    let crowd: Runner[] = [];
    let crowdWidth = 0;
    let pointer: Position | null = null;
    const listening = new AbortController();
    const follow = ({ clientX: x, clientY: y }: PointerEvent) => {
      pointer = { x, y };
    };
    const leave = () => {
      pointer = null;
    };
    addEventListener("pointermove", follow, { signal: listening.signal, passive: true });
    addEventListener("pointerdown", follow, { signal: listening.signal, passive: true });
    document.documentElement.addEventListener("pointerleave", leave, { signal: listening.signal });

    const stop = runCanvas(canvas, ({ ctx, width, height, colors }, seconds) => {
      const origin = canvas.getBoundingClientRect();
      const world = {
        width,
        height,
        obstacles: readObstacles(root, origin),
        pointer: pointer && { x: pointer.x - origin.left, y: pointer.y - origin.top },
      };
      if (width !== crowdWidth) {
        const isFirst = crowd.length === 0;
        crowdWidth = width;
        crowd = createCrowd(
          Math.round(Math.max(9, Math.min(28, width / 54))),
          width < NARROW ? 0.72 : 1.08,
          world,
        );
        const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
        if (!isFirst || still) settle(crowd, world);
      }
      stepCrowd(crowd, world, seconds);
      for (const runner of crowd) drawFigure(ctx, runner, colors);
    });

    return () => {
      listening.abort();
      stop();
    };
  }, []);

  return (
    <div ref={rootRef} className={cn("relative isolate", className)} {...props}>
      {children}
      <canvas
        ref={canvasRef}
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 z-10 size-full fill-figure stroke-brand text-figure-line"
      />
    </div>
  );
}
