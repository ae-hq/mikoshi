import { cva, type VariantProps } from "class-variance-authority";

export const buttonVariants = cva(
  "relative interactive inline-flex shrink-0 items-center justify-center gap-2 border-line whitespace-nowrap select-none",
  {
    variants: {
      variant: {
        primary: "solid",
        secondary: "border-foreground bg-canvas text-foreground",
        ghost: "border-transparent text-foreground",
      },
      size: {
        sm: "h-9 px-3 text-sm",
        md: "h-11.5 px-4 text-base",
      },
    },
    defaultVariants: { variant: "primary", size: "md" },
  },
);

export type ButtonVariants = VariantProps<typeof buttonVariants>;
