import { Prose } from "@mikoshi/ui";
import type { ReactNode } from "react";

import type { Page } from "../content";
import { CodeBlock } from "./CodeBlock";
import { TableBlock } from "./TableBlock";
import { MarkdownLink } from "./MarkdownLink";

type ArticleProps = {
  page: Page;
  /** A drawing between the title and the text. */
  media?: ReactNode;
};

/** The title and the text of a page. */
export function Article({ page: { title, description, Content }, media }: ArticleProps) {
  return (
    <article className="flex flex-col gap-8">
      <header className="flex flex-col gap-3">
        <h1 className="text-title font-medium text-balance">{title}</h1>
        <p className="text-lg text-pretty text-muted-foreground">{description}</p>
      </header>
      {media}
      <Prose>
        <Content components={{ a: MarkdownLink, pre: CodeBlock, table: TableBlock }} />
      </Prose>
    </article>
  );
}
