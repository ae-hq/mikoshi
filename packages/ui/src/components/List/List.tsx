import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

export type ListProps = ComponentProps<"ul">;

/** Rows of things of the same kind, each one in a ListItem. */
export function List({ className, ...props }: ListProps) {
  return <ul className={cn("list-plain divide-y-line divide-foreground", className)} {...props} />;
}
