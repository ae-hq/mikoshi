import { cva, type VariantProps } from "class-variance-authority";

import { cn } from "../../lib/cn";

const orbsVariants = cva("relative isolate flex items-center justify-center", {
  variants: {
    size: {
      sm: "h-5 w-8 *:size-5",
      md: "h-10 w-16 *:size-10",
      lg: "h-24 w-40 *:size-24",
    },
    motion: {
      still: "",
      orbit: "animate-orbit motion-reduce:animate-none",
    },
  },
  defaultVariants: { size: "md", motion: "still" },
});

export type OrbsProps = VariantProps<typeof orbsVariants>;

/** The brand mark: two lights that meet. Decorative, so hidden from screen readers. */
export function Orbs({ size, motion }: OrbsProps) {
  return (
    <span aria-hidden="true" className={cn(orbsVariants({ size, motion }))}>
      <span className="absolute left-0 rounded-full bg-linear-to-r from-brand-alt/5 to-brand-alt" />
      <span className="absolute right-0 rounded-full bg-linear-to-l from-brand/5 to-brand mix-blend-screen" />
    </span>
  );
}
