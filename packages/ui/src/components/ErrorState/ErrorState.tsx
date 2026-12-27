import type { ReactNode } from "react";

export type ErrorStateProps = {
  title: string;
  description?: string;
  /** Usually a Button that tries again. */
  action?: ReactNode;
  /** Heading level that fits the outline of the page. */
  titleAs?: "h1" | "h2" | "h3";
};

export function ErrorState({
  title,
  description,
  action,
  titleAs: Heading = "h2",
}: ErrorStateProps) {
  return (
    <div role="alert" className="flex flex-col items-center gap-2 p-8 text-center">
      <Heading className="text-lg font-semibold text-danger">{title}</Heading>
      {description !== undefined && (
        <p className="max-w-lg text-sm text-muted-foreground">{description}</p>
      )}
      {action}
    </div>
  );
}
