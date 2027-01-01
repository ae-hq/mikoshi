import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

const badgeVariants = cva(
  "inline-flex h-6 w-fit items-center gap-1.5 rounded-full px-2 text-xs font-medium whitespace-nowrap",
  {
    variants: {
      variant: {
        neutral: "bg-tint text-foreground",
        brand: "bg-brand-soft text-brand-text",
        outline: "border-line border-border-strong text-foreground",
        success: "bg-success-soft text-success-text",
        pending: "bg-pending-soft text-pending-text",
        danger: "bg-danger-soft text-danger-text",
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
