import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

const inputVariants = cva(
  "w-full min-w-0 rounded-md border border-input bg-background text-foreground outline-none placeholder:text-muted-foreground focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-danger",
  {
    variants: {
      inputSize: {
        sm: "h-8 px-2 text-sm",
        md: "h-10 px-3 text-base",
      },
    },
    defaultVariants: { inputSize: "md" },
  },
);

export type InputProps = ComponentProps<"input"> & VariantProps<typeof inputVariants>;

export function Input({ className, inputSize, ...props }: InputProps) {
  return <input className={cn(inputVariants({ inputSize }), className)} {...props} />;
}
