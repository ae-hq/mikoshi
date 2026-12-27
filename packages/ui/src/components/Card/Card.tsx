import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

const cardVariants = cva("flex flex-col text-foreground", {
  variants: {
    variant: {
      raised: "gap-5 rounded-xl bg-surface p-6 shadow-md",
      flat: "gap-5 rounded-xl bg-tint p-6",
      glow: "gap-5 rounded-xl bg-surface glow p-6 shadow-md",
      /** Holds other cards, a few pixels apart. */
      tray: "gap-1.5 rounded-2xl bg-tint p-1.5 *:shadow-sm",
    },
  },
  defaultVariants: { variant: "raised" },
});

export type CardProps = ComponentProps<"div"> & VariantProps<typeof cardVariants>;

export function Card({ className, variant, ...props }: CardProps) {
  return <div className={cn(cardVariants({ variant }), className)} {...props} />;
}
