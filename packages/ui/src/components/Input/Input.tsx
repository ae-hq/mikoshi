import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

// Phones zoom on a field whose text is smaller than text-base.
const inputVariants = cva(
  "interactive w-full min-w-0 border-line border-foreground bg-canvas text-base text-foreground",
  {
    variants: {
      inputSize: {
        sm: "h-9 px-3",
        md: "h-11.5 px-4",
      },
    },
    defaultVariants: { inputSize: "md" },
  },
);

export type InputProps = ComponentProps<"input"> & VariantProps<typeof inputVariants>;

export function Input({ className, inputSize, ...props }: InputProps) {
  return <input className={cn(inputVariants({ inputSize }), className)} {...props} />;
}
