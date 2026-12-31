import { cva, type VariantProps } from "class-variance-authority";

export const buttonVariants = cva(
  "relative inline-flex shrink-0 interactive items-center justify-center gap-1.5 rounded-full border-line border-transparent font-medium whitespace-nowrap select-none",
  {
    variants: {
      variant: {
        primary: "bg-foreground text-inverse",
        brand: "bg-brand text-brand-foreground",
        secondary: "border-border-strong bg-surface text-foreground",
        soft: "bg-tint text-foreground",
        ghost: "text-foreground",
        danger: "bg-danger text-danger-foreground",
      },
      size: {
        sm: "h-8 px-3 text-sm",
        md: "h-9 px-4 text-sm",
        lg: "h-11 px-5 text-base",
      },
    },
    defaultVariants: { variant: "primary", size: "md" },
  },
);

export type ButtonVariants = VariantProps<typeof buttonVariants>;
