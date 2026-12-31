import { REPOSITORY } from "@mikoshi/site";
import { TextLink } from "@mikoshi/ui";

import { type Page, pages } from "../content";
import { PageRow } from "./PageRow";

type PageEndProps = {
  page: Page;
};

/** Where to go after a page: the next one, or the file to improve this one. */
export function PageEnd({ page }: PageEndProps) {
  const next = pages[pages.indexOf(page) + 1];
  const editUrl = page.editUrl ?? `${REPOSITORY}/edit/develop/${page.file}`;

  return (
    <div className="flex flex-col gap-6">
      {next !== undefined && <PageRow page={next} />}
      {editUrl !== false && (
        <p className="text-sm">
          <TextLink href={editUrl}>Improve this page</TextLink>
        </p>
      )}
    </div>
  );
}
