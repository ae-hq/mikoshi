import { cva, type VariantProps } from "class-variance-authority";
import type { ReactNode } from "react";

import { cn } from "../../lib/cn";

const titleVariants = cva("text-balance", {
  variants: {
    size: {
      md: "text-lg font-semibold",
      lg: "text-display font-medium",
    },
  },
  defaultVariants: { size: "md" },
});

export type EmptyStateProps = VariantProps<typeof titleVariants> & {
  title: string;
  description?: string;
  /** An illustration above the title, such as AgentFigure. */
  media?: ReactNode;
  /** Usually a Button that creates the first item. */
  action?: ReactNode;
  /** Heading level that fits the outline of the page. */
  titleAs?: "h1" | "h2" | "h3";
};

export function EmptyState({
  title,
  description,
  media,
  action,
  size,
  titleAs: Heading = "h2",
}: EmptyStateProps) {
  return (
    <div className="flex flex-col items-center gap-3 p-8 text-center">
      {media !== undefined && <div className="pb-3">{media}</div>}
      <Heading className={cn(titleVariants({ size }))}>{title}</Heading>
      {description !== undefined && (
        <p className="max-w-sm text-sm text-balance text-muted-foreground">{description}</p>
      )}
      {action !== undefined && (
        <div className="flex flex-wrap justify-center gap-2 pt-4">{action}</div>
      )}
    </div>
  );
}
