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
      <span
        aria-hidden="true"
        className="mb-3 flex size-14 flex-col items-center justify-center gap-1 rounded-xl bg-danger before:h-5 before:w-2 before:rounded-full before:bg-danger-foreground after:size-2 after:rounded-full after:bg-danger-foreground"
      />
      <Heading className="font-display text-xl font-extrabold text-balance">{title}</Heading>
      {description !== undefined && (
        <p className="max-w-sm text-base text-balance">{description}</p>
      )}
      {action !== undefined && <div className="pt-4">{action}</div>}
    </div>
  );
}
