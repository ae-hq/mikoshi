import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

export type SpotlightProps = ComponentProps<"section">;

/** A large rounded panel lit by the brand glow. One per page at most. */
export function Spotlight({ className, ...props }: SpotlightProps) {
  return (
    <section
      className={cn(
        "flex flex-col items-center justify-center rounded-2xl bg-surface glow p-6 text-foreground shadow-md",
        className,
      )}
      {...props}
    />
  );
}
