import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

export type CardHeaderProps = ComponentProps<"div">;

export function CardHeader({ className, ...props }: CardHeaderProps) {
  return <div className={cn("flex flex-col gap-1", className)} {...props} />;
}
