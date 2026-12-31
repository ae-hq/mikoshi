import { Icon } from "@mikoshi/ui";

import { Navigation } from "./Navigation";

type MenuProps = {
  path: string;
};

/** The list of pages on a small screen. It opens without any script. */
export function Menu({ path }: MenuProps) {
  return (
    <details className="lg:hidden">
      <summary className="flex interactive items-center justify-between rounded-md border-line border-border-strong px-3 py-2 text-sm font-medium">
        All pages
        <Icon name="chevron-down" size="sm" />
      </summary>
      <div className="py-4">
        <Navigation path={path} />
      </div>
    </details>
  );
}
