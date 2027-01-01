import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

const badgeVariants = cva(
  "inline-flex h-7 w-fit items-center gap-1.5 border-line border-foreground px-2 text-sm whitespace-nowrap",
  {
    variants: {
      variant: {
        outline: "bg-canvas text-foreground",
        solid: "border-canvas solid",
      },
      /** A square before the text: full when something is on, empty when it is not. Lines
          fill it, because high contrast modes drop backgrounds. */
      mark: {
        on: "before:size-2 before:border-mark before:border-current",
        off: "before:size-2 before:border-line before:border-current",
      },
      mono: {
        true: "font-mono",
      },
    },
    defaultVariants: { variant: "outline" },
  },
);

export type BadgeProps = ComponentProps<"span"> & VariantProps<typeof badgeVariants>;

export function Badge({ className, variant, mark, mono, ...props }: BadgeProps) {
  return <span className={cn(badgeVariants({ variant, mark, mono }), className)} {...props} />;
}
