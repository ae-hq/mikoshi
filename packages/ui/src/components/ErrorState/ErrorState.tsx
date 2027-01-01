import type { ReactNode } from "react";

import { AgentHead } from "../AgentHead/AgentHead";

export type ErrorStateProps = {
  title: string;
  description?: string;
  /** Usually a Button that tries again. */
  action?: ReactNode;
  /** Heading level that fits the outline of the page. */
  titleAs?: "h1" | "h2" | "h3";
};

/** A solid block, because there is no red to say that something went wrong. */
export function ErrorState({
  title,
  description,
  action,
  titleAs: Heading = "h2",
}: ErrorStateProps) {
  return (
    <div role="alert" className="flex flex-col items-center gap-3 solid p-8 text-center">
      <AgentHead mood="failed" />
      <Heading className="text-xl text-balance">{title}</Heading>
      {description !== undefined && <p className="max-w-sm text-balance">{description}</p>}
      {action !== undefined && <div className="pt-4">{action}</div>}
    </div>
  );
}
