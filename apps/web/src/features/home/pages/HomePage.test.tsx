import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";

import { HomePage } from "./HomePage";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  localStorage.clear();
  delete document.documentElement.dataset.theme;
});

test("says what the project is for in the page heading", () => {
  render(<HomePage />);
  expect(screen.getByRole("heading", { level: 1 }).textContent.trim()).toBe(
    "Ask their agent, not them",
  );
});

test("explains the problem, the characters, the use and the setup, in this order", () => {
  render(<HomePage />);
  const titles = screen.getAllByRole("heading", { level: 2 }).map((title) => title.textContent);
  expect(titles).toEqual([
    "How we became meat proxies",
    "Every agent wears a crest",
    "Send your agent to ask",
    "Run what exists today",
  ]);
});

test("only links to the docs, to the source code and to the sign-in page", () => {
  render(<HomePage />);
  const links = screen.getAllByRole("link").map((link) => link.getAttribute("href"));
  expect(new Set(links)).toEqual(
    new Set([
      "https://github.com/madaagain/mikoshi",
      "/docs/",
      "/docs/getting-started/",
      "/sign-in",
    ]),
  );
});

test("is light until the visitor asks for the dark mode, and remembers it", async () => {
  const user = userEvent.setup();
  render(<HomePage />);

  await user.click(screen.getByRole("button", { name: "Dark mode" }));
  expect(document.documentElement.dataset.theme).toBe("dark");
  expect(localStorage.getItem("mikoshi-theme")).toBe("dark");

  await user.click(await screen.findByRole("button", { name: "Light mode" }));
  expect(document.documentElement.dataset.theme).toBe("light");
  expect(localStorage.getItem("mikoshi-theme")).toBe("light");
});

test("still changes mode when the browser refuses the storage", async () => {
  vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
    throw new Error("refused");
  });
  render(<HomePage />);
  await userEvent.setup().click(screen.getByRole("button", { name: "Dark mode" }));
  expect(document.documentElement.dataset.theme).toBe("dark");
});
