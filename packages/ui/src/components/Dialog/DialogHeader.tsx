import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

export type DialogHeaderProps = ComponentProps<"div">;

export function DialogHeader({ className, ...props }: DialogHeaderProps) {
  return <div className={cn("flex flex-col gap-2", className)} {...props} />;
}
