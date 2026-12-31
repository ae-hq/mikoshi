import type { Page } from "../content";
import { PageRow } from "./PageRow";

type PageGroupProps = {
  title: string;
  pages: readonly Page[];
};

export function PageGroup({ title, pages }: PageGroupProps) {
  return (
    <section className="flex flex-col gap-4">
      <h2 className="text-xl font-medium">{title}</h2>
      <div className="grid gap-3 sm:grid-cols-2">
        {pages.map((page) => (
          <PageRow key={page.path} page={page} />
        ))}
      </div>
    </section>
  );
}
