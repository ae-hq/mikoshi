import type { ReactNode } from "react";

import { Icon } from "../Icon/Icon";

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
      <Icon name="alert" size="lg" className="mb-1 text-danger" />
      <Heading className="text-lg font-semibold text-balance">{title}</Heading>
      {description !== undefined && (
        <p className="max-w-sm text-sm text-balance text-muted-foreground">{description}</p>
      )}
      {action !== undefined && <div className="pt-4">{action}</div>}
    </div>
  );
}
