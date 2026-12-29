import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

const badgeVariants = cva(
  "inline-flex h-6 w-fit items-center gap-1.5 rounded-full px-2.5 text-xs font-medium whitespace-nowrap",
  {
    variants: {
      variant: {
        neutral: "bg-tint text-muted-foreground",
        brand: "bg-brand/14 text-brand-text",
        info: "bg-brand-alt/16 text-brand-alt-text",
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
