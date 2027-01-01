import { cva, type VariantProps } from "class-variance-authority";
import { Avatar as AvatarPrimitive } from "radix-ui";

import { cn } from "../../lib/cn";
import { initials } from "./initials";

const avatarVariants = cva(
  "inline-flex shrink-0 items-center justify-center overflow-hidden border-line border-foreground bg-canvas text-foreground select-none",
  {
    variants: {
      size: {
        sm: "size-8 text-sm",
        md: "size-11.5 text-base",
      },
    },
    defaultVariants: { size: "md" },
  },
);

export type AvatarProps = VariantProps<typeof avatarVariants> & {
  name: string;
  /** The address of a picture. Without it, or if it does not load, initials show. */
  src?: string;
  className?: string;
};

/** The picture of a person. Screen readers skip it, so always write the name next to it. */
export function Avatar({ name, src, size, className }: AvatarProps) {
  return (
    <AvatarPrimitive.Root aria-hidden="true" className={cn(avatarVariants({ size }), className)}>
      {/* The site that holds the picture does not learn which page shows it. */}
      <AvatarPrimitive.Image
        src={src}
        referrerPolicy="no-referrer"
        className="size-full object-cover"
      />
      <AvatarPrimitive.Fallback>{initials(name)}</AvatarPrimitive.Fallback>
    </AvatarPrimitive.Root>
  );
}
