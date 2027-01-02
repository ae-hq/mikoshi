import { Logo, ThemeButton } from "@mikoshi/site";
import { ButtonLink } from "@mikoshi/ui";
import type { ReactNode } from "react";

export function Layout({ children }: { children: ReactNode }) {
  return (
    <div className="mx-auto flex min-h-dvh w-full max-w-5xl flex-col px-4 pt-6 pb-8 sm:px-8">
      <header className="flex flex-wrap items-center justify-between gap-2">
        <Logo />
        <nav aria-label="Main" className="flex">
          <ButtonLink variant="ghost" size="sm" href="/">
            Home
          </ButtonLink>
          <ButtonLink variant="ghost" size="sm" href="/docs/sign-in/">
            Help
          </ButtonLink>
        </nav>
      </header>
      <div className="flex grow flex-col justify-center py-12">{children}</div>
      <footer className="flex justify-end">
        <ThemeButton />
      </footer>
    </div>
  );
}
