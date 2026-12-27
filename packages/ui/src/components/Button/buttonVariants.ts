import { cva, type VariantProps } from "class-variance-authority";

export const buttonVariants = cva(
  "inline-flex shrink-0 cursor-pointer items-center justify-center gap-2 rounded-full font-medium whitespace-nowrap transition  select-none focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring active:scale-97 disabled:pointer-events-none disabled:opacity-45",
  {
    variants: {
      variant: {
        primary:
          "bg-primary text-primary-foreground shadow-md inset-shadow-sheen hover:bg-primary/88",
        secondary: "bg-raised text-foreground shadow-sm hover:shadow-md",
        soft: "bg-tint text-foreground hover:bg-tint-strong",
        ghost: "text-muted-foreground hover:bg-tint hover:text-foreground",
        danger: "bg-danger text-danger-foreground shadow-md inset-shadow-sheen hover:bg-danger/88",
      },
      size: {
        sm: "h-8 px-3.5 text-sm",
        md: "h-10 px-5 text-sm",
        lg: "h-12 px-7 text-base",
      },
    },
    defaultVariants: { variant: "primary", size: "md" },
  },
);

export type ButtonVariants = VariantProps<typeof buttonVariants>;
