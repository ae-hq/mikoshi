import type { Colors } from "./drawSprite";

export type Stage = {
  ctx: CanvasRenderingContext2D;
  width: number;
  height: number;
  colors: Colors;
  /** Nothing should move. */
  still: boolean;
};

const LONGEST_FRAME = 0.05;

/** The class that gives a canvas its colors, for readColors. */
export const FIGURE_COLORS = "figure-colors";

/** Canvas has no classes, so the colors come from the ones of its element. */
function readColors(canvas: HTMLCanvasElement): Colors {
  const { color, stroke, fill, accentColor } = getComputedStyle(canvas);
  return { ink: color, ground: stroke, black: fill, white: accentColor };
}

/**
 * Calls frame with the seconds since the last one, while the canvas is visible.
 * Draws still frames while the user prefers no motion.
 */
export function runCanvas(
  canvas: HTMLCanvasElement,
  frame: (stage: Stage, seconds: number) => void,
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
    frame({ ctx, width, height, colors: readColors(canvas), still: reduced.matches }, seconds);
  };
  const tick = (now: number) => {
    // The first frame can be dated from before the restart.
    draw(Math.max(0, Math.min((now - last) / 1000, LONGEST_FRAME)));
    last = now;
    request = requestAnimationFrame(tick);
  };
  const restart = () => {
    cancelAnimationFrame(request);
    if (visible && !reduced.matches) {
      last = performance.now();
      request = requestAnimationFrame(tick);
    } else {
      draw(0);
    }
  };

  const listening = new AbortController();
  reduced.addEventListener("change", restart, { signal: listening.signal });
  const redraw = () => {
    draw(0);
  };
  addEventListener("resize", redraw, { signal: listening.signal });
  const size = new ResizeObserver(redraw);
  size.observe(canvas);
  const visibility = new IntersectionObserver((entries) => {
    visible = entries.at(-1)?.isIntersecting === true;
    restart();
  });
  visibility.observe(canvas);
  // A still drawing has to follow the mode of the page.
  const theme = new MutationObserver(restart);
  theme.observe(document, { attributeFilter: ["data-theme"], subtree: true });

  return () => {
    cancelAnimationFrame(request);
    listening.abort();
    size.disconnect();
    visibility.disconnect();
    theme.disconnect();
  };
}
