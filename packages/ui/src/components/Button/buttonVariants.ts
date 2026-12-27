import { cva, type VariantProps } from "class-variance-authority";

export const buttonVariants = cva(
  "inline-flex shrink-0 cursor-pointer items-center justify-center gap-2 rounded-md font-semibold whitespace-nowrap transition select-none focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-foreground active:translate-y-px disabled:pointer-events-none disabled:opacity-45",
  {
    variants: {
      variant: {
        primary: "bg-foreground text-inverse hover:bg-foreground/85",
        brand: "bg-brand text-brand-foreground hover:bg-brand/85",
        secondary:
          "border-2 border-foreground bg-surface text-foreground hover:bg-foreground hover:text-inverse",
        soft: "bg-tint text-foreground hover:bg-tint-strong",
        ghost: "text-foreground hover:bg-tint",
        danger: "bg-danger text-danger-foreground hover:bg-danger/85",
      },
      size: {
        sm: "h-9 px-4 text-sm",
        md: "h-11 px-6 text-base",
        lg: "h-13 px-8 text-base",
      },
    },
    defaultVariants: { variant: "primary", size: "md" },
  },
);

export type ButtonVariants = VariantProps<typeof buttonVariants>;
