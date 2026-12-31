import { REPOSITORY } from "@mikoshi/site";
import { ButtonLink } from "@mikoshi/ui";

import { linkTo } from "../content";

export function TopBar() {
  return (
    <header className="sticky top-0 z-decoration flex h-16 shrink-0 items-center justify-between bg-canvas">
      <a
        href={linkTo("")}
        className="-ml-2 flex interactive gap-2 rounded-md border-line border-transparent px-2 py-1 font-semibold"
      >
        Mikoshi
        <span className="font-normal text-muted-foreground">Docs</span>
      </a>
      <ButtonLink variant="ghost" size="sm" href={REPOSITORY}>
        GitHub
      </ButtonLink>
    </header>
  );
}
