import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

const cardVariants = cva("flex flex-col", {
  variants: {
    variant: {
      outline: "border-2 border-foreground bg-surface text-foreground",
      flat: "bg-tint text-foreground",
      /** Always light: the green is the same in both modes. */
      brand: "bg-brand text-brand-foreground scheme-light",
    },
    size: {
      md: "gap-5 rounded-xl p-6",
      /** A large area that holds one idea. */
      lg: "gap-8 rounded-2xl p-8 lg:p-12",
    },
  },
  defaultVariants: { variant: "outline", size: "md" },
});

export type CardProps = ComponentProps<"div"> & VariantProps<typeof cardVariants>;

export function Card({ className, variant, size, ...props }: CardProps) {
  return <div className={cn(cardVariants({ variant, size }), className)} {...props} />;
}
