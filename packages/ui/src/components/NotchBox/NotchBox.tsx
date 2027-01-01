import { cva, type VariantProps } from "class-variance-authority";
import type { ReactNode } from "react";

import { cn } from "../../lib/cn";

const notchBoxVariants = cva("flex flex-col text-foreground", {
  variants: {
    variant: {
      outline: "border-line border-foreground bg-canvas",
      solid: "solid",
    },
  },
  defaultVariants: { variant: "outline" },
});

// The notch hides the corner of the box, then draws its own. Inside a solid box, solid
// swaps back to the colors of the page, and no line is needed.
const notchVariants = cva("max-w-full min-w-0 text-sm wrap-anywhere empty:hidden", {
  variants: {
    variant: {
      outline: "border-foreground bg-canvas",
      solid: "solid",
    },
    corner: {
      topLeft: "mr-auto pr-3 pb-2",
      topRight: "ml-auto pb-2 pl-3",
      bottomLeft: "mr-auto pt-2 pr-3",
      bottomRight: "ml-auto pt-2 pl-3",
    },
  },
  // One pixel more hides the edge of a solid box that ends between two pixels.
  compoundVariants: [
    { variant: "solid", corner: "topLeft", className: "-mt-px -ml-px" },
    { variant: "solid", corner: "topRight", className: "-mt-px -mr-px" },
    { variant: "solid", corner: "bottomLeft", className: "-mb-px -ml-px" },
    { variant: "solid", corner: "bottomRight", className: "-mr-px -mb-px" },
    {
      variant: "outline",
      corner: "topLeft",
      className: "-mt-line -ml-line border-r-line border-b-line",
    },
    {
      variant: "outline",
      corner: "topRight",
      className: "-mt-line -mr-line border-b-line border-l-line",
    },
    {
      variant: "outline",
      corner: "bottomLeft",
      className: "-mb-line -ml-line border-t-line border-r-line",
    },
    {
      variant: "outline",
      corner: "bottomRight",
      className: "-mr-line -mb-line border-t-line border-l-line",
    },
  ],
});

export type NotchBoxProps = VariantProps<typeof notchBoxVariants> & {
  children: ReactNode;
  /** Short texts that sit in the corners: who speaks, when, where it comes from. */
  topLeft?: ReactNode;
  topRight?: ReactNode;
  bottomLeft?: ReactNode;
  bottomRight?: ReactNode;
  className?: string;
};

/** A box whose corners step back to make room for short texts. */
export function NotchBox({
  variant = "outline",
  children,
  topLeft,
  topRight,
  bottomLeft,
  bottomRight,
  className,
}: NotchBoxProps) {
  return (
    <div className={cn(notchBoxVariants({ variant }), className)}>
      <div className="flex items-start gap-4">
        <div className={cn(notchVariants({ variant, corner: "topLeft" }))}>{topLeft}</div>
        <div className={cn(notchVariants({ variant, corner: "topRight" }))}>{topRight}</div>
      </div>
      <div className="grow p-4">{children}</div>
      <div className="flex items-end gap-4">
        <div className={cn(notchVariants({ variant, corner: "bottomLeft" }))}>{bottomLeft}</div>
        <div className={cn(notchVariants({ variant, corner: "bottomRight" }))}>{bottomRight}</div>
      </div>
    </div>
  );
}
