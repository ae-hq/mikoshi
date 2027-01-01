import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";

import { Field } from "./Field";

afterEach(cleanup);

/** The texts that a screen reader adds after the name of the input. */
function descriptions() {
  const ids = screen.getByRole("textbox", { name: "Name" }).getAttribute("aria-describedby");
  return ids?.split(" ").map((id) => document.getElementById(id)?.textContent) ?? [];
}

test("links the help and the error to the input", () => {
  const { rerender } = render(<Field label="Name" help="Everyone sees it." />);
  const input = screen.getByRole("textbox", { name: "Name" });
  expect(descriptions()).toEqual(["Everyone sees it."]);
  expect(input.getAttribute("aria-invalid")).toBeNull();

  rerender(<Field label="Name" help="Everyone sees it." error="Already taken." />);
  expect(descriptions()).toEqual(["Everyone sees it.", "Already taken."]);
  expect(input.getAttribute("aria-invalid")).toBe("true");
  expect(screen.getByText("Already taken.").closest("[aria-live='polite']")).not.toBeNull();

  rerender(<Field label="Name" error="" />);
  expect(descriptions()).toEqual([]);
  expect(input.getAttribute("aria-invalid")).toBeNull();
});
