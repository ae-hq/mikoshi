import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";

import { HomePage } from "./HomePage";

test("names the project in the page heading", () => {
  render(<HomePage />);
  expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("Mikoshi");
});
