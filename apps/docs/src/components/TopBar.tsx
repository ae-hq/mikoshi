import { Logo, REPOSITORY } from "@mikoshi/site";
import { ButtonLink } from "@mikoshi/ui";

import { linkTo } from "../content";

export function TopBar() {
  return (
    <header className="sticky top-0 z-decoration flex h-20 shrink-0 items-center justify-between bg-canvas">
      <a
        href={linkTo("")}
        className="interactive -ml-2 flex items-center gap-2 border-line border-transparent pr-2"
      >
        <Logo />
        <span className="text-lg sm:text-xl">Docs</span>
      </a>
      <ButtonLink variant="ghost" size="sm" href={REPOSITORY}>
        Source
      </ButtonLink>
    </header>
  );
}
