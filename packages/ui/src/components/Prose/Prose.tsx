import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

export type ProseProps = ComponentProps<"div">;

/** A long text, such as a page written in Markdown. Styles the plain tags inside. */
export function Prose({ className, ...props }: ProseProps) {
  return <div className={cn("prose", className)} {...props} />;
}
