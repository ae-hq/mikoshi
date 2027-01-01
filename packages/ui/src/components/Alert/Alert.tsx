import type { ReactNode } from "react";

import { cn } from "../../lib/cn";
import { AgentHead } from "../AgentHead/AgentHead";

const MOODS = {
  info: "listening",
  success: "answered",
  pending: "waiting",
  danger: "failed",
} as const;

export type AlertProps = {
  variant: keyof typeof MOODS;
  /** Says what happened in words. The head next to it is not read aloud. */
  title: string;
  /** More details, or what to do next. */
  children?: ReactNode;
  /** Usually a Button or a TextLink. */
  action?: ReactNode;
  className?: string;
};

/**
 * A message inside a page. Screen readers announce it when it changes, so keep the
 * same Alert on the page when a wait becomes a success.
 */
export function Alert({ variant, title, children, action, className }: AlertProps) {
  const isDanger = variant === "danger";
  return (
    <div
      role={isDanger ? "alert" : "status"}
      className={cn(
        "flex items-center gap-3 border-line border-foreground p-4 text-sm text-foreground",
        isDanger && "border-canvas solid",
        className,
      )}
    >
      <AgentHead mood={MOODS[variant]} />
      <div className="flex min-w-0 grow flex-col gap-1 wrap-anywhere">
        <p className="text-base">{title}</p>
        <div className="empty:hidden">{children}</div>
        <div className="flex flex-wrap gap-2 pt-2 empty:hidden">{action}</div>
      </div>
    </div>
  );
}
