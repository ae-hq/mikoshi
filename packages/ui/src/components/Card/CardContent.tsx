import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

export type CardContentProps = ComponentProps<"div">;

export function CardContent({ className, ...props }: CardContentProps) {
  return <div className={cn("text-sm text-muted-foreground", className)} {...props} />;
}
