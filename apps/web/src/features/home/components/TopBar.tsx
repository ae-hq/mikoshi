import { Logo, REPOSITORY } from "@mikoshi/site";
import { ButtonLink } from "@mikoshi/ui";

export function TopBar() {
  return (
    <header
      data-obstacle=""
      className="mx-auto flex w-full max-w-5xl flex-wrap items-center justify-between gap-2 px-4 pt-6 sm:px-8"
    >
      <Logo />
      <nav aria-label="Main" className="flex">
        <ButtonLink variant="ghost" size="sm" href="/docs/">
          Docs
        </ButtonLink>
        <ButtonLink variant="ghost" size="sm" href={REPOSITORY}>
          Source
        </ButtonLink>
        <ButtonLink variant="ghost" size="sm" href="/sign-in">
          Sign in
        </ButtonLink>
      </nav>
    </header>
  );
}
