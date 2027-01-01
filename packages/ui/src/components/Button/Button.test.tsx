import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { DropdownMenu } from "radix-ui";
import { useState } from "react";
import { afterEach, expect, test, vi } from "vitest";

import { Button } from "./Button";

afterEach(cleanup);

test("calls onClick when pressed with the keyboard", async () => {
  const onClick = vi.fn();
  render(<Button onClick={onClick}>Save</Button>);

  await userEvent.tab();
  await userEvent.keyboard("{Enter}");

  expect(document.activeElement).toBe(screen.getByRole("button", { name: "Save" }));
  expect(onClick).toHaveBeenCalledOnce();
});

test("presses once when the key is held down", async () => {
  const onClick = vi.fn();
  render(<Button onClick={onClick}>Save</Button>);

  await userEvent.tab();
  await userEvent.keyboard("{Enter>5/}");
  expect(onClick).toHaveBeenCalledOnce();
});

test("ignores a second click while it loads, and keeps its name and the focus", async () => {
  const onClick = vi.fn();
  const onSubmit = vi.fn((event: SubmitEvent) => {
    event.preventDefault();
  });
  function Form() {
    const [loading, setLoading] = useState(false);
    return (
      <Button
        type="submit"
        loading={loading}
        loadingLabel="Saving"
        onClick={() => {
          onClick();
          setLoading(true);
        }}
      >
        Save
      </Button>
    );
  }
  const form = document.body.appendChild(document.createElement("form"));
  form.addEventListener("submit", onSubmit);
  render(<Form />, { container: form });
  const button = screen.getByRole("button", { name: "Save" });
  expect(screen.getByRole("status").textContent).toBe("");

  await userEvent.dblClick(button);
  await userEvent.keyboard("{Enter}");

  expect(onClick).toHaveBeenCalledOnce();
  expect(onSubmit).toHaveBeenCalledOnce();
  expect(document.activeElement).toBe(button);
  expect(screen.getByRole("button", { name: "Save" }).getAttribute("aria-busy")).toBe("true");
  expect(screen.getByRole("status").textContent).toBe("Saving");
});

// Radix opens a menu on pointerdown, before the click that a loading button cancels.
test.each(["pointer", "keyboard"])(
  "does not open its menu with the %s while it loads",
  async (by) => {
    render(
      <DropdownMenu.Root>
        <DropdownMenu.Trigger asChild>
          <Button loading loadingLabel="Removing">
            Actions
          </Button>
        </DropdownMenu.Trigger>
        <DropdownMenu.Portal>
          <DropdownMenu.Content>
            <DropdownMenu.Item>Remove</DropdownMenu.Item>
          </DropdownMenu.Content>
        </DropdownMenu.Portal>
      </DropdownMenu.Root>,
    );

    if (by === "pointer") {
      await userEvent.click(screen.getByRole("button", { name: "Actions" }));
    } else {
      await userEvent.tab();
      await userEvent.keyboard("{Enter}");
    }

    expect(screen.queryByRole("menu")).toBeNull();
  },
);
