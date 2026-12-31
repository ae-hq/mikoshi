import type { FigureColors } from "./drawFigure";

export type Stage = {
  ctx: CanvasRenderingContext2D;
  width: number;
  height: number;
  colors: FigureColors;
  /** Nothing should move. */
  still: boolean;
};

const LONGEST_FRAME = 0.05;

/** Colors come from the text, fill and accent classes of the canvas. */
function readColors(canvas: HTMLCanvasElement): FigureColors {
  const { color, fill, accentColor } = getComputedStyle(canvas);
  return { line: color, fill, accent: accentColor };
}

/**
 * Calls frame with the seconds since the last one, while the canvas is visible.
 * Draws still frames if not animated, or while the user prefers no motion.
 */
export function runCanvas(
  canvas: HTMLCanvasElement,
  frame: (stage: Stage, seconds: number) => void,
  animated = true,
): () => void {
  const ctx = canvas.getContext("2d");
  if (ctx === null) return () => undefined;

  const reduced = matchMedia("(prefers-reduced-motion: reduce)");
  let visible = false;
  let request = 0;
  let last = 0;

  const draw = (seconds: number) => {
    const { clientWidth: width, clientHeight: height } = canvas;
    // Read every time: the ratio changes with the zoom and from screen to screen.
    const ratio = devicePixelRatio;
    const pixels = [Math.round(width * ratio), Math.round(height * ratio)] as const;
    if (canvas.width !== pixels[0]) canvas.width = pixels[0];
    if (canvas.height !== pixels[1]) canvas.height = pixels[1];
    ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
    ctx.clearRect(0, 0, width, height);
    const still = !animated || reduced.matches;
    frame({ ctx, width, height, colors: readColors(canvas), still }, seconds);
  };
  const tick = (now: number) => {
    draw(Math.min((now - last) / 1000, LONGEST_FRAME));
    last = now;
    request = requestAnimationFrame(tick);
  };
  const restart = () => {
    cancelAnimationFrame(request);
    if (visible && animated && !reduced.matches) {
      last = performance.now();
      request = requestAnimationFrame(tick);
    } else {
      draw(0);
    }
  };

  const listening = new AbortController();
  reduced.addEventListener("change", restart, { signal: listening.signal });
  addEventListener("resize", restart, { signal: listening.signal });
  const size = new ResizeObserver(() => {
    draw(0);
  });
  size.observe(canvas);
  const visibility = new IntersectionObserver((entries) => {
    visible = entries.at(-1)?.isIntersecting === true;
    restart();
  });
  visibility.observe(canvas);

  return () => {
    cancelAnimationFrame(request);
    listening.abort();
    size.disconnect();
    visibility.disconnect();
  };
}
