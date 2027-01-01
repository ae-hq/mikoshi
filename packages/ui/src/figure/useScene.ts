import { useEffect, useRef } from "react";

import { runCanvas, type Stage } from "./runCanvas";

/**
 * Draws a scene that moves with time, in seconds, on the canvas that gets the ref. Keep
 * the same function between renders, or the scene starts again.
 */
export function useScene(draw: (stage: Stage, elapsed: number) => void) {
  const ref = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    if (ref.current === null) return;
    let elapsed = 0;
    return runCanvas(ref.current, (stage, seconds) => {
      elapsed += seconds;
      draw(stage, elapsed);
    });
  }, [draw]);

  return ref;
}
