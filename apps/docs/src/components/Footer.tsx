import { REPOSITORY, ThemeButton } from "@mikoshi/site";
import { TextLink } from "@mikoshi/ui";

/** Says which version these docs describe. scripts/check-docs-build.mjs checks it. */
export function Footer() {
  return (
    <footer className="mt-auto flex flex-wrap items-center justify-between gap-4 pt-16 pb-8">
      <p className="text-sm text-muted-foreground">
        {`Version ${__VERSION__} from commit `}
        <TextLink href={`${REPOSITORY}/commit/${__COMMIT__}`}>{__COMMIT__.slice(0, 7)}</TextLink>
      </p>
      <ThemeButton />
    </footer>
  );
}
