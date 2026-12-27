import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";
import { type ButtonVariants, buttonVariants } from "./buttonVariants";

export type ButtonLinkProps = ComponentProps<"a"> & ButtonVariants & { href: string };

/** Looks like a Button and goes to another page. */
export function ButtonLink({ className, variant, size, children, ...props }: ButtonLinkProps) {
  return (
    <a className={cn(buttonVariants({ variant, size }), className)} {...props}>
      {children}
    </a>
  );
}
