import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";

import { CopyBlock } from "./CopyBlock";

const block = (
  <CopyBlock
    text="make install"
    copyLabel="Copy"
    copiedLabel="Copied"
    failedLabel="Could not copy"
  />
);

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

test("copies the text and announces it", async () => {
  const user = userEvent.setup();
  render(block);
  await user.click(screen.getByRole("button", { name: "Copy" }));
  expect(await navigator.clipboard.readText()).toBe("make install");
  expect(screen.getByRole("status").textContent).toBe("Copied");
});

test("does not show a refused copy as a success", async () => {
  const user = userEvent.setup();
  vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(new Error("refused"));
  render(block);
  await user.click(screen.getByRole("button", { name: "Copy" }));
  expect(screen.getByRole("status").textContent).toBe("Could not copy");
  expect(screen.queryByText("Copied")).toBeNull();
});
