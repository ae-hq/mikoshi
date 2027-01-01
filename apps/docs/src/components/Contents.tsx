import type { Page } from "../content";

type ContentsProps = Pick<Page, "headings">;

/** The parts of the page, on a wide screen. */
export function Contents({ headings }: ContentsProps) {
  return (
    <nav aria-label="On this page" className="flex flex-col gap-0.5">
      <p className="border-line border-transparent px-3 pb-1 text-sm">On this page</p>
      {headings.map(({ id, title }) => (
        <a
          key={id}
          href={`#${id}`}
          className="interactive border-line border-transparent px-3 py-1 text-sm wrap-anywhere"
        >
          {title}
        </a>
      ))}
    </nav>
  );
}
