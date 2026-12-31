import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

const cardVariants = cva("flex flex-col gap-4 rounded-xl border-line p-5 text-foreground", {
  variants: {
    variant: {
      outline: "border-border bg-surface",
      flat: "border-transparent bg-tint",
    },
  },
  defaultVariants: { variant: "outline" },
});

export type CardProps = ComponentProps<"div"> & VariantProps<typeof cardVariants>;

export function Card({ className, variant, ...props }: CardProps) {
  return <div className={cn(cardVariants({ variant }), className)} {...props} />;
}
