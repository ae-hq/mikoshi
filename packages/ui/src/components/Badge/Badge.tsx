import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

const badgeVariants = cva(
  "inline-flex h-6 w-fit items-center gap-1.5 rounded-sm px-2 text-xs font-semibold whitespace-nowrap",
  {
    variants: {
      variant: {
        neutral: "bg-tint text-foreground",
        brand: "bg-brand text-brand-foreground",
        outline: "border border-foreground text-foreground",
        success: "bg-success/16 text-success-text",
        danger: "bg-danger/12 text-danger-text",
      },
      dot: {
        true: "before:size-1.5 before:rounded-full before:bg-current",
      },
      mono: {
        true: "font-mono",
      },
    },
    defaultVariants: { variant: "neutral" },
  },
);

export type BadgeProps = ComponentProps<"span"> & VariantProps<typeof badgeVariants>;

export function Badge({ className, variant, dot, mono, ...props }: BadgeProps) {
  return <span className={cn(badgeVariants({ variant, dot, mono }), className)} {...props} />;
}
