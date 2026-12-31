import type { Page } from "../content";

type ContentsProps = Pick<Page, "headings">;

/** The parts of the page, on a wide screen. */
export function Contents({ headings }: ContentsProps) {
  return (
    <nav aria-label="On this page" className="flex flex-col gap-0.5">
      <p className="border-line border-transparent px-3 pb-1 text-sm text-muted-foreground">
        On this page
      </p>
      {headings.map(({ id, title }) => (
        <a
          key={id}
          href={`#${id}`}
          className="interactive rounded-md border-line border-transparent px-3 py-1 text-sm wrap-anywhere text-muted-foreground"
        >
          {title}
        </a>
      ))}
    </nav>
  );
}
