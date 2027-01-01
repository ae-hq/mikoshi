import type { ReactNode } from "react";

import { cn } from "../../lib/cn";

export type ListItemProps = {
  /** What the row is about. Use a TextLink when it has a page of its own. */
  title: ReactNode;
  /** Quieter than the title: a date, a state, a place. */
  details?: ReactNode;
  /** What stands before the title, such as an Avatar. */
  media?: ReactNode;
  /** Buttons, or a Badge. They go under the text when there is no room. */
  actions?: ReactNode;
  className?: string;
};

export function ListItem({ title, details, media, actions, className }: ListItemProps) {
  return (
    // The row itself is not a flex box, or Safari would no longer see it as part of a list.
    <li className={cn("py-3 text-sm text-foreground", className)}>
      <div className="flex items-start gap-3">
        {media}
        <div className="flex min-w-0 grow flex-wrap items-center gap-x-4 gap-y-2">
          <div className="min-w-0 grow basis-48 wrap-anywhere">
            <div className="font-medium">{title}</div>
            <div className="text-muted-foreground empty:hidden">{details}</div>
          </div>
          <div className="flex flex-wrap gap-2 empty:hidden">{actions}</div>
        </div>
      </div>
    </li>
  );
}
