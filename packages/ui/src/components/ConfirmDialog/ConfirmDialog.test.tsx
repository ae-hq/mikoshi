import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useRef, useState } from "react";
import { afterEach, expect, test, vi } from "vitest";

import { Button } from "../Button/Button";
import { ConfirmDialog } from "./ConfirmDialog";

afterEach(cleanup);

function setup(onConfirm: () => Promise<void>) {
  render(
    <ConfirmDialog
      trigger={<Button>Delete</Button>}
      title="Delete the notebook?"
      description="You cannot undo this."
      confirmLabel="Delete it"
      confirmingLabel="Deleting"
      cancelLabel="Cancel"
      failedLabel="Could not delete it"
      onConfirm={onConfirm}
    />,
  );
  return userEvent.setup();
}

const button = (name: string) => screen.getByRole("button", { name });
const question = () => screen.queryByRole("alertdialog", { name: "Delete the notebook?" });

test.each(["{Enter}", "{Escape}"])("starts on Cancel, and %s does nothing else", async (key) => {
  const onConfirm = vi.fn(() => Promise.resolve());
  const user = setup(onConfirm);

  await user.tab();
  await user.keyboard("{Enter}");
  expect(question()).not.toBeNull();
  expect(document.activeElement).toBe(button("Cancel"));

  await user.keyboard(key);
  expect(question()).toBeNull();
  expect(onConfirm).not.toHaveBeenCalled();
  expect(document.activeElement).toBe(button("Delete"));
});

test("stays open and runs once until the action ends, then gives the focus back", async () => {
  let finish: () => void = () => undefined;
  const onConfirm = vi.fn(
    () =>
      new Promise<void>((resolve) => {
        finish = resolve;
      }),
  );
  const user = setup(onConfirm);

  await user.tab();
  await user.keyboard("{Enter}{Tab}{Enter}{Enter}{Escape}");
  expect(onConfirm).toHaveBeenCalledOnce();
  expect(question()).not.toBeNull();
  expect(screen.getByRole("status").textContent).toBe("Deleting");

  finish();
  await waitFor(() => {
    expect(document.activeElement).toBe(button("Delete"));
  });
  expect(question()).toBeNull();
});

test("gives the focus to the given element when the action removes its own button", async () => {
  function Page() {
    const titleRef = useRef<HTMLHeadingElement>(null);
    const [present, setPresent] = useState(true);
    return (
      <>
        <h1 ref={titleRef} tabIndex={-1}>
          Notebooks
        </h1>
        {present && (
          <ConfirmDialog
            trigger={<Button>Delete</Button>}
            title="Delete the notebook?"
            description="You cannot undo this."
            confirmLabel="Delete it"
            confirmingLabel="Deleting"
            cancelLabel="Cancel"
            failedLabel="Could not delete it"
            focusAfterRemoval={titleRef}
            onConfirm={() => {
              setPresent(false);
              return Promise.resolve();
            }}
          />
        )}
      </>
    );
  }
  render(<Page />);
  await userEvent.click(button("Delete"));
  await userEvent.click(button("Delete it"));

  await waitFor(() => {
    expect(document.activeElement).toBe(screen.getByRole("heading", { name: "Notebooks" }));
  });
});

test.each(["double click", "key held down"])("does not repeat a failure on a %s", async (by) => {
  const onConfirm = vi.fn(() => Promise.reject(new Error("offline")));
  const user = setup(onConfirm);
  await user.click(button("Delete"));

  if (by === "double click") {
    await user.dblClick(button("Delete it"));
  } else {
    await user.keyboard("{Tab}{Enter>5/}");
  }
  expect(onConfirm).toHaveBeenCalledOnce();
});

test("says that the action failed, and lets people try again", async () => {
  const onConfirm = vi.fn(() => Promise.resolve()).mockRejectedValueOnce(new Error("refused"));
  const user = setup(onConfirm);

  await user.click(button("Delete"));
  await user.click(button("Delete it"));
  expect(screen.getByRole("alert").textContent).toBe("Could not delete it");

  await user.click(button("Delete it"));
  expect(onConfirm).toHaveBeenCalledTimes(2);
  expect(question()).toBeNull();

  await user.click(button("Delete"));
  expect(screen.queryByRole("alert")).toBeNull();
});
