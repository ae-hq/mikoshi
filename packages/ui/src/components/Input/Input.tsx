import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

const inputVariants = cva(
  "w-full min-w-0 bg-tint text-foreground transition placeholder:text-muted-foreground hover:bg-tint-strong focus-visible:bg-raised focus-visible:ring-4 focus-visible:ring-ring/20 focus-visible:outline-2 focus-visible:-outline-offset-1 focus-visible:outline-ring disabled:pointer-events-none disabled:opacity-45 aria-invalid:outline-2 aria-invalid:-outline-offset-1 aria-invalid:outline-danger",
  {
    variants: {
      inputSize: {
        sm: "h-9 rounded-md px-3 text-sm",
        md: "h-11 rounded-lg px-4 text-base",
      },
    },
    defaultVariants: { inputSize: "md" },
  },
);

export type InputProps = ComponentProps<"input"> & VariantProps<typeof inputVariants>;

export function Input({ className, inputSize, ...props }: InputProps) {
  return <input className={cn(inputVariants({ inputSize }), className)} {...props} />;
}
