import type { FigureColors } from "./drawFigure";

export type Stage = {
  ctx: CanvasRenderingContext2D;
  width: number;
  height: number;
  colors: FigureColors;
};

const LONGEST_FRAME = 0.05;

/** Colors come from the text, fill and stroke classes of the canvas. */
function readColors(canvas: HTMLCanvasElement): FigureColors {
  const { color, fill, stroke } = getComputedStyle(canvas);
  return { line: color, fill, side: stroke };
}

/**
 * Calls frame with the seconds since the last one, while the canvas is visible.
 * Draws a single still frame if not animated, or if the user prefers no motion.
 */
export function runCanvas(
  canvas: HTMLCanvasElement,
  frame: (stage: Stage, seconds: number) => void,
  animated = true,
): () => void {
  const ctx = canvas.getContext("2d");
  if (ctx === null) return () => undefined;

  const moves = animated && !matchMedia("(prefers-reduced-motion: reduce)").matches;
  let request = 0;
  let last = 0;

  const draw = (seconds: number) => {
    const ratio = devicePixelRatio;
    const width = canvas.clientWidth;
    const height = canvas.clientHeight;
    ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
    ctx.clearRect(0, 0, width, height);
    frame({ ctx, width, height, colors: readColors(canvas) }, seconds);
  };
  const tick = (now: number) => {
    draw(Math.min((now - last) / 1000, LONGEST_FRAME));
    last = now;
    request = requestAnimationFrame(tick);
  };

  const resize = new ResizeObserver(() => {
    canvas.width = Math.round(canvas.clientWidth * devicePixelRatio);
    canvas.height = Math.round(canvas.clientHeight * devicePixelRatio);
    draw(0);
  });
  resize.observe(canvas);

  const visibility = new IntersectionObserver(([entry]) => {
    cancelAnimationFrame(request);
    if (entry?.isIntersecting !== true) return;
    last = performance.now();
    request = requestAnimationFrame(tick);
  });
  if (moves) visibility.observe(canvas);

  return () => {
    cancelAnimationFrame(request);
    resize.disconnect();
    visibility.disconnect();
  };
}
