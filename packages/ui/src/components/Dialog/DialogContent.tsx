import { cva, type VariantProps } from "class-variance-authority";
import { Dialog as DialogPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

const dialogContentVariants = cva(
  "fixed inset-x-4 top-1/2 z-50 mx-auto flex max-h-dvh -translate-y-1/2 animate-pop-in flex-col gap-5 overflow-y-auto rounded-2xl bg-raised p-7 text-foreground shadow-lg outline-none motion-reduce:animate-none",
  {
    variants: {
      size: {
        sm: "max-w-sm",
        lg: "max-w-lg",
      },
    },
    defaultVariants: { size: "lg" },
  },
);

export type DialogContentProps = ComponentProps<typeof DialogPrimitive.Content> &
  VariantProps<typeof dialogContentVariants>;

/** Needs a DialogTitle inside, which names the dialog for screen readers. */
export function DialogContent({ className, size, ...props }: DialogContentProps) {
  return (
    <DialogPrimitive.Portal>
      <DialogPrimitive.Overlay className="fixed inset-0 z-50 animate-fade-in bg-overlay backdrop-blur-md motion-reduce:animate-none" />
      <DialogPrimitive.Content
        className={cn(dialogContentVariants({ size }), className)}
        {...props}
      />
    </DialogPrimitive.Portal>
  );
}
