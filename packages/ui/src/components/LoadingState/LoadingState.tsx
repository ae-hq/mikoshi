import { cva, type VariantProps } from "class-variance-authority";

import { cn } from "../../lib/cn";

const spinnerVariants = cva(
  "animate-spin rounded-full border-2 border-border border-t-foreground motion-reduce:animate-none",
  {
    variants: {
      size: {
        sm: "size-4",
        md: "size-8",
      },
    },
    defaultVariants: { size: "md" },
  },
);

export type LoadingStateProps = VariantProps<typeof spinnerVariants> & {
  /** Says what is loading, for everyone including screen reader users. */
  label: string;
};

export function LoadingState({ label, size }: LoadingStateProps) {
  return (
    <div role="status" className="flex flex-col items-center gap-3 p-8">
      <span aria-hidden="true" className={cn(spinnerVariants({ size }))} />
      <p className="text-sm text-muted-foreground">{label}</p>
    </div>
  );
}
