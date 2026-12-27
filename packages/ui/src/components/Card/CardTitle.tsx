import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

export type CardTitleProps = ComponentProps<"h2"> & {
  /** Heading level that fits the outline of the page. */
  as?: "h1" | "h2" | "h3";
};

export function CardTitle({ as: Heading = "h2", className, ...props }: CardTitleProps) {
  return <Heading className={cn("text-lg font-semibold text-balance", className)} {...props} />;
}
