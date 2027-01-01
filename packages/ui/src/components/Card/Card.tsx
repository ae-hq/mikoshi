import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

const cardVariants = cva("flex flex-col gap-4 border-line border-foreground p-5", {
  variants: {
    variant: {
      outline: "bg-canvas text-foreground",
      solid: "border-canvas solid",
    },
  },
  defaultVariants: { variant: "outline" },
});

export type CardProps = ComponentProps<"div"> & VariantProps<typeof cardVariants>;

export function Card({ className, variant, ...props }: CardProps) {
  return <div className={cn(cardVariants({ variant }), className)} {...props} />;
}
