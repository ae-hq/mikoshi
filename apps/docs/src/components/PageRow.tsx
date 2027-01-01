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
      className="interactive flex items-start justify-between gap-6 border-line border-foreground bg-canvas p-5"
    >
      <span className="flex flex-col gap-1">
        <span className="text-lg">{title}</span>
        <span className="text-sm">{description}</span>
      </span>
      <Icon name="arrow-right" size="sm" />
    </a>
  );
}
