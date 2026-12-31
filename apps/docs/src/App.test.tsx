import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";

import { App } from "./App";
import { linkTo, pages } from "./content";
import { render as renderToHtml } from "./render";

afterEach(cleanup);

test("the overview leads to every page", () => {
  render(<App path="" />);
  const links = within(screen.getByRole("main")).getAllByRole("link");
  const addresses = links.map((link) => link.getAttribute("href"));
  expect(addresses).toEqual(expect.arrayContaining(pages.map(({ path }) => linkTo(path))));
});

test.each(pages)("$path has one title, and marks its place in the menu", ({ path, title }) => {
  render(<App path={path} />);
  expect(screen.getAllByRole("heading", { level: 1 }).map((one) => one.textContent)).toEqual([
    title,
  ]);
  for (const link of screen.getAllByRole("link", { current: "page" })) {
    expect(link.getAttribute("href")).toBe(linkTo(path));
  }
});

test("a part of a page can be reached from the list on the side", () => {
  render(<App path="reference/api/" />);
  const side = screen.getByRole("navigation", { name: "On this page" });
  const link = within(side).getByRole("link", { name: "GET /api/connect" });
  expect(link.getAttribute("href")).toBe("#get-apiconnect");
  expect(document.querySelector("#get-apiconnect")?.textContent).toBe("GET /api/connect");
});

test("only commands have a button to copy them", () => {
  render(<App path="reference/cli/" />);
  expect(screen.getAllByRole("button", { name: "Copy" }).length).toBeGreaterThan(0);
  cleanup();
  render(<App path="reference/protocol/" />);
  expect(screen.queryByRole("button", { name: "Copy" })).toBeNull();
});

test("an unknown address says so", () => {
  render(<App path="nope/" />);
  expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("No agent here");
});

test("the HTML of a page holds its text, for people without scripts", () => {
  const { title, html } = renderToHtml("getting-started/");
  expect(title).toBe("Run from source | Mikoshi docs");
  expect(html).toContain("There is no release to download yet");
});
