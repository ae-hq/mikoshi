import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

export type CardFooterProps = ComponentProps<"div">;

export function CardFooter({ className, ...props }: CardFooterProps) {
  return <div className={cn("flex items-center gap-2", className)} {...props} />;
}
