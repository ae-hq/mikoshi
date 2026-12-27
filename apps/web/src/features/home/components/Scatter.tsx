type ScatterProps = {
  /** Spaces are kept, so they set where each letter falls. */
  lines: string[];
};

/** A word that falls apart, line after line. Decorative. */
export function Scatter({ lines }: ScatterProps) {
  return (
    <p
      aria-hidden="true"
      className="max-h-scatter overflow-hidden text-scatter whitespace-pre uppercase select-none max-sm:max-h-24"
    >
      {lines.join("\n")}
    </p>
  );
}
