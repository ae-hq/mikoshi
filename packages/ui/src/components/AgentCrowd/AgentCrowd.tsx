import { type ComponentProps, useEffect, useRef } from "react";

import {
  type Box,
  countFor,
  fitCrowd,
  type Position,
  type Runner,
  settle,
  stepCrowd,
} from "../../figure/crowd";
import { drawFigure } from "../../figure/drawFigure";
import { FIGURE_COLORS, runCanvas } from "../../figure/runCanvas";
import { cn } from "../../lib/cn";

export type AgentCrowdProps = ComponentProps<"div">;

/** Below this width, figures are smaller. */
const NARROW = 700;
/** Cells of 2 or 3 pixels. */
const SCALE = { narrow: 0.64, wide: 0.96 };

/** How long a tap keeps the attention of the crowd, in milliseconds. */
const TAP = 3000;

function readBoxes(root: HTMLElement, selector: string, origin: DOMRect): Box[] {
  return [...root.querySelectorAll(selector)].map((element) => {
    const { left, top, right, bottom } = element.getBoundingClientRect();
    return {
      left: left - origin.left,
      top: top - origin.top,
      right: right - origin.left,
      bottom: bottom - origin.top,
    };
  });
}

/** Calls onMove with the position of the pointer, or null once it is away. */
function followPointer(onMove: (position: Position | null) => void): () => void {
  const listening = new AbortController();
  const { signal } = listening;
  let forget = 0;
  const follow = ({ clientX: x, clientY: y, pointerType }: PointerEvent) => {
    clearTimeout(forget);
    onMove({ x, y });
    // A finger leaves as soon as it is lifted, before anyone could react.
    if (pointerType === "touch") {
      forget = window.setTimeout(() => {
        onMove(null);
      }, TAP);
    }
  };
  const leave = ({ pointerType }: PointerEvent) => {
    if (pointerType !== "touch") onMove(null);
  };
  addEventListener("pointermove", follow, { signal, passive: true });
  addEventListener("pointerdown", follow, { signal, passive: true });
  document.documentElement.addEventListener("pointerleave", leave, { signal });
  return () => {
    clearTimeout(forget);
    listening.abort();
  };
}

/**
 * Agents that live below the text and lean toward the pointer. Each one stays near
 * its home and keeps some room around it. They go around an element with
 * data-obstacle, so that text stays readable.
 */
export function AgentCrowd({ className, children, ...props }: AgentCrowdProps) {
  const rootRef = useRef<HTMLDivElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const root = rootRef.current;
    const canvas = canvasRef.current;
    if (root === null || canvas === null) return;

    let crowd: Runner[] = [];
    let size = { width: 0, height: 0 };
    let pointer: Position | null = null;
    const stopFollowing = followPointer((position) => {
      pointer = position;
    });

    const stop = runCanvas(canvas, ({ ctx, width, height, colors, still }, seconds) => {
      const origin = canvas.getBoundingClientRect();
      const world = {
        width,
        height,
        obstacles: readBoxes(root, "[data-obstacle]", origin),
        pointer: pointer && { x: pointer.x - origin.left, y: pointer.y - origin.top },
      };
      const scale = width < NARROW ? SCALE.narrow : SCALE.wide;
      if (size.width !== width || size.height !== height) {
        crowd = fitCrowd(crowd, countFor(scale, world), scale, world);
      }
      size = { width, height };

      if (still) settle(crowd, world);
      else stepCrowd(crowd, world, seconds);
      for (const runner of crowd) drawFigure(ctx, runner, colors);
    });

    return () => {
      stopFollowing();
      stop();
    };
  }, []);

  return (
    <div ref={rootRef} className={cn("relative isolate", className)} {...props}>
      {children}
      <canvas
        ref={canvasRef}
        aria-hidden="true"
        className={cn("pointer-events-none absolute inset-0 z-decoration size-full", FIGURE_COLORS)}
      />
    </div>
  );
}
