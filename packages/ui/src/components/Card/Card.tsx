import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

const cardVariants = cva("flex flex-col gap-4 rounded-lg p-6 text-foreground", {
  variants: {
    variant: {
      outlined: "border border-border bg-surface",
      elevated: "border border-border bg-surface shadow-sm",
      muted: "bg-muted",
    },
  },
  defaultVariants: { variant: "outlined" },
});

export type CardProps = ComponentProps<"div"> & VariantProps<typeof cardVariants>;

export function Card({ className, variant, ...props }: CardProps) {
  return <div className={cn(cardVariants({ variant }), className)} {...props} />;
}
