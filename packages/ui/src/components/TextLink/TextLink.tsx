import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

export type TextLinkProps = ComponentProps<"a"> & { href: string };

/** A link in the middle of a text. */
export function TextLink({ className, children, ...props }: TextLinkProps) {
  return (
    <a
      className={cn(
        "interactive rounded-sm text-brand-text underline underline-offset-4",
        className,
      )}
      {...props}
    >
      {children}
    </a>
  );
}
