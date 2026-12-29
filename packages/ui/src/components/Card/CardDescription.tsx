import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

export type CardDescriptionProps = ComponentProps<"p">;

export function CardDescription({ className, ...props }: CardDescriptionProps) {
  return <p className={cn("text-base", className)} {...props} />;
}
