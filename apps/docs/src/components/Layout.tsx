import type { ReactNode } from "react";

import { Footer } from "./Footer";
import { Menu } from "./Menu";
import { Navigation } from "./Navigation";
import { TopBar } from "./TopBar";

type LayoutProps = {
  path: string;
  children: ReactNode;
};

/** The frame of every page: the list of pages on the left, or in a menu on a small screen. */
export function Layout({ path, children }: LayoutProps) {
  return (
    <div className="mx-auto flex min-h-dvh w-full max-w-7xl flex-col px-4 sm:px-8">
      <TopBar />
      <Menu path={path} />
      <div className="flex grow gap-12">
        <aside className="sticky top-20 hidden h-fit w-56 shrink-0 py-10 lg:block">
          <Navigation path={path} />
        </aside>
        <div className="flex min-w-0 grow flex-col">
          {children}
          <Footer />
        </div>
      </div>
    </div>
  );
}
