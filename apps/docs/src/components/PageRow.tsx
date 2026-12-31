import { Icon } from "@mikoshi/ui";

import { linkTo, type Page } from "../content";

type PageRowProps = {
  page: Page;
};

/** A page to go to, with what it says. */
export function PageRow({ page: { path, title, description } }: PageRowProps) {
  return (
    <a
      href={linkTo(path)}
      className="flex interactive items-start justify-between gap-6 rounded-xl border-line border-border bg-surface p-5"
    >
      <span className="flex flex-col gap-1">
        <span className="font-medium">{title}</span>
        <span className="text-sm text-muted-foreground">{description}</span>
      </span>
      <Icon name="arrow-right" size="sm" />
    </a>
  );
}
