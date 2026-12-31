import { ThemeButton } from "@mikoshi/site";

export function Footer() {
  return (
    <footer className="mx-auto flex w-full max-w-2xl flex-wrap items-center justify-between gap-4 px-4 pt-12 pb-8 sm:px-8">
      <p className="text-sm text-muted-foreground">
        Mikoshi is open source, under the MIT license.
      </p>
      <ThemeButton />
    </footer>
  );
}
