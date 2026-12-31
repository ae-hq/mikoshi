import { StrictMode } from "react";
import { renderToString } from "react-dom/server";

import { App } from "./App";
import { overview, pages } from "./content";

const escape = (text: string) =>
  text.replaceAll("&", "&amp;").replaceAll('"', "&quot;").replaceAll("<", "&lt;");

export const paths = ["", ...pages.map(({ path }) => path)];

/** The HTML of one page, for prerender.ts. */
export function render(path: string) {
  const page = pages.find((candidate) => candidate.path === path);
  return {
    title: escape(page === undefined ? "Mikoshi docs" : `${page.title} | Mikoshi docs`),
    description: escape((page ?? overview).description),
    html: renderToString(
      <StrictMode>
        <App path={path} />
      </StrictMode>,
    ),
  };
}
