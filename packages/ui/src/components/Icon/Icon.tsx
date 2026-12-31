import { cva, type VariantProps } from "class-variance-authority";

import { cn } from "../../lib/cn";
import { icons } from "./icons";

const iconVariants = cva("shrink-0 icon-line", {
  variants: {
    size: {
      sm: "size-4",
      md: "size-5",
      lg: "size-6",
    },
  },
  defaultVariants: { size: "md" },
});

export type IconProps = VariantProps<typeof iconVariants> & {
  name: keyof typeof icons;
  className?: string;
};

/** Takes the color of the text. Screen readers skip it, so never use it without words. */
export function Icon({ name, size, className }: IconProps) {
  const Drawing = icons[name];
  return <Drawing aria-hidden="true" className={cn(iconVariants({ size }), className)} />;
}
