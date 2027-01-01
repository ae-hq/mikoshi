import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

export type ButtonRowProps = ComponentProps<"div">;

/** Buttons side by side, that share the line between them. */
export function ButtonRow({ className, ...props }: ButtonRowProps) {
  return (
    <div
      className={cn("flex flex-wrap pt-line pl-line *:-mt-line *:-ml-line", className)}
      {...props}
    />
  );
}
