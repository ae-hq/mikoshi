import { Article } from "../components/Article";
import { Contents } from "../components/Contents";
import { PageColumns } from "../components/PageColumns";
import { PageEnd } from "../components/PageEnd";
import type { Page } from "../content";

type MarkdownPageProps = {
  page: Page;
};

export function MarkdownPage({ page }: MarkdownPageProps) {
  return (
    <PageColumns
      side={page.headings.length > 1 ? <Contents headings={page.headings} /> : undefined}
    >
      <Article page={page} />
      <PageEnd page={page} />
    </PageColumns>
  );
}
