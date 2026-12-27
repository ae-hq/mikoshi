import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

const inputVariants = cva(
  "w-full min-w-0 rounded-md border-2 border-foreground bg-surface text-foreground transition placeholder:text-muted-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-foreground disabled:pointer-events-none disabled:opacity-45 aria-invalid:border-danger aria-invalid:focus-visible:outline-danger",
  {
    variants: {
      inputSize: {
        sm: "h-9 px-3 text-sm",
        md: "h-11 px-4 text-base",
      },
    },
    defaultVariants: { inputSize: "md" },
  },
);

export type InputProps = ComponentProps<"input"> & VariantProps<typeof inputVariants>;

export function Input({ className, inputSize, ...props }: InputProps) {
  return <input className={cn(inputVariants({ inputSize }), className)} {...props} />;
}
