import { cva, type VariantProps } from "class-variance-authority";
import { Dialog as DialogPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";

const dialogContentVariants = cva(
  "fixed inset-x-4 top-1/2 z-dialog mx-auto flex max-h-dvh -translate-y-1/2 flex-col gap-5 overflow-y-auto rounded-xl border-line border-border bg-surface p-6 text-foreground shadow-overlay outline-none motion-safe:animate-pop-in closed:pointer-events-none! motion-safe:closed:animate-pop-out",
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

/**
 * Needs a DialogTitle inside, which names the dialog for screen readers. It ignores
 * the pointer while it closes, so a double click does not run an action twice.
 */
export function DialogContent({ className, size, ...props }: DialogContentProps) {
  return (
    <DialogPrimitive.Portal>
      <DialogPrimitive.Overlay className="fixed inset-0 z-dialog bg-overlay backdrop-blur-overlay motion-safe:animate-fade-in motion-safe:closed:animate-fade-out" />
      <DialogPrimitive.Content
        className={cn(dialogContentVariants({ size }), className)}
        {...props}
      />
    </DialogPrimitive.Portal>
  );
}
