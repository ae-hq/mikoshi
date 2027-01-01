const ROWS = [
  "####.....#######..##.....#",
  "...###.........#....#....#",
  "...............#.........#",
  "####...........#..##....#.",
  "...###.........#....#...#.",
  "...............#.......#..",
  "#####....#######.....##...",
  "....###...........###.....",
];

const PIXELS = ROWS.flatMap((row, y) =>
  Array.from(row.matchAll(/#+/g), ({ 0: run, index }) => {
    const width = String(run.length);
    return `M${String(index)} ${String(y)}h${width}v1h-${width}z`;
  }),
).join("");

/** "Mikoshi" in Japanese. Decorative, because the name is always next to it. */
export function Kana() {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 26 8"
      shapeRendering="crispEdges"
      className="mt-1 h-4 w-13 fill-current sm:h-6 sm:w-19.5"
    >
      <path d={PIXELS} />
    </svg>
  );
}
