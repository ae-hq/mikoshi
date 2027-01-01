import { Icon } from "@mikoshi/ui";

import { Navigation } from "./Navigation";

type MenuProps = {
  path: string;
};

/** The list of pages on a small screen. It opens without any script. */
export function Menu({ path }: MenuProps) {
  return (
    <details className="lg:hidden">
      <summary className="interactive flex items-center justify-between border-line border-foreground px-3 py-2">
        All pages
        <Icon name="chevron-down" size="sm" />
      </summary>
      <div className="py-4">
        <Navigation path={path} />
      </div>
    </details>
  );
}
