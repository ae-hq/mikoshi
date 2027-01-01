import type { Owner } from "../../figure/drawSprite";
import type { Role, Sprite } from "../../figure/grid";
import { cn } from "../../lib/cn";

export type PixelArtProps = {
  /** One drawing, or the four steps of a run. */
  frames: readonly Sprite[];
  /** The size of the grid, in cells. Give the element a multiple of it, to stay sharp. */
  columns: number;
  rows: number;
  /** Your own agent is black, and the ones of others are white. */
  owner?: Owner;
  isMirrored?: boolean;
  className?: string;
};

/** The ground is not here, because nothing is behind. */
const FILLS = {
  mine: { line: "fill-current", fur: "fill-black", other: "fill-white" },
  theirs: { line: "fill-current", fur: "fill-white", other: "fill-black" },
};
const LAYERS: { roles: readonly Role[]; fill: "line" | "fur" | "other" }[] = [
  { roles: ["line"], fill: "line" },
  { roles: ["fur", "crest"], fill: "fur" },
  { roles: ["face", "coat"], fill: "other" },
];

const pathOf = ({ runs }: Sprite, roles: readonly Role[]) =>
  runs
    .filter(({ role }) => roles.includes(role))
    .map(({ x, y, width }) => `M${String(x)} ${String(y)}h${String(width)}v1h-${String(width)}z`)
    .join("");

/** A sprite, its feet at the bottom. Decorative, so hidden from screen readers. */
export function PixelArt({
  frames,
  columns,
  rows,
  owner = "mine",
  isMirrored = false,
  className,
}: PixelArtProps) {
  const drawings = frames.map((sprite) =>
    LAYERS.map(({ roles, fill }) => ({ fill, path: pathOf(sprite, roles) })),
  );

  return (
    <svg
      aria-hidden="true"
      viewBox={[-columns / 2, -rows, columns, rows].join(" ")}
      shapeRendering="crispEdges"
      className={cn("shrink-0", frames.length > 1 && "frames", className)}
    >
      {drawings.map((layers) => (
        <g
          key={layers.map(({ path }) => path).join("")}
          transform={isMirrored ? "scale(-1 1)" : undefined}
        >
          {layers.map(({ fill, path }) => (
            <path key={fill} d={path} className={FILLS[owner][fill]} />
          ))}
        </g>
      ))}
    </svg>
  );
}
