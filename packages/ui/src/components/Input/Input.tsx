import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

// Phones zoom on a field whose text is smaller than text-base.
const inputVariants = cva(
  "w-full min-w-0 interactive rounded-md border-line border-border-strong bg-surface text-foreground placeholder:text-muted-foreground",
  {
    variants: {
      inputSize: {
        sm: "h-8 px-2.5 text-base sm:text-sm",
        md: "h-9 px-3 text-base sm:text-sm",
      },
    },
    defaultVariants: { inputSize: "md" },
  },
);

export type InputProps = ComponentProps<"input"> & VariantProps<typeof inputVariants>;

export function Input({ className, inputSize, ...props }: InputProps) {
  return <input className={cn(inputVariants({ inputSize }), className)} {...props} />;
}
