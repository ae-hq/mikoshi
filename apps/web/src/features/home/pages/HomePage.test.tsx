import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";

import { HomePage } from "./HomePage";

test("says what the project is for in the page heading", () => {
  render(<HomePage />);
  expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("Ask their agent, not them");
});
