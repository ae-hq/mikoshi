import { groups } from "../content";
import { NavigationLink } from "./NavigationLink";

type NavigationProps = {
  /** The page people are on. */
  path: string;
};

/** Every page of the docs. */
export function Navigation({ path }: NavigationProps) {
  return (
    <nav aria-label="Docs" className="flex flex-col gap-6">
      <NavigationLink path="" isCurrent={path === ""}>
        Overview
      </NavigationLink>
      {groups.map((group) => (
        <section key={group.title} className="flex flex-col gap-0.5">
          <p className="border-line border-transparent px-3 pb-1 text-sm text-muted-foreground">
            {group.title}
          </p>
          {group.pages.map((page) => (
            <NavigationLink key={page.path} path={page.path} isCurrent={path === page.path}>
              {page.title}
            </NavigationLink>
          ))}
        </section>
      ))}
    </nav>
  );
}
