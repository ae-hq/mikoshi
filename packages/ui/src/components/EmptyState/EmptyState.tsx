import type { ReactNode } from "react";

export type EmptyStateProps = {
  title: string;
  description?: string;
  /** Usually a Button that creates the first item. */
  action?: ReactNode;
  /** Heading level that fits the outline of the page. */
  titleAs?: "h1" | "h2" | "h3";
};

export function EmptyState({
  title,
  description,
  action,
  titleAs: Heading = "h2",
}: EmptyStateProps) {
  return (
    <div className="flex flex-col items-center gap-2 p-8 text-center">
      <Heading className="text-lg font-semibold">{title}</Heading>
      {description !== undefined && (
        <p className="max-w-lg text-sm text-muted-foreground">{description}</p>
      )}
      {action}
    </div>
  );
}
