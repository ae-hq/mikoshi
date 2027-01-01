import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";

import { Button } from "../Button/Button";
import { Menu } from "./Menu";
import { MenuChoice } from "./MenuChoice";
import { MenuChoices } from "./MenuChoices";
import { MenuContent } from "./MenuContent";
import { MenuItem } from "./MenuItem";
import { MenuTrigger } from "./MenuTrigger";

afterEach(cleanup);

const focused = () => document.activeElement?.textContent;

test("opens, moves, chooses and closes with the keyboard", async () => {
  const user = userEvent.setup();
  const onSelect = vi.fn();
  render(
    <Menu>
      <MenuTrigger>
        <Button>Ada</Button>
      </MenuTrigger>
      <MenuContent>
        <MenuItem>Settings</MenuItem>
        <MenuItem disabled>Invite</MenuItem>
        <MenuItem onSelect={onSelect}>Sign out</MenuItem>
      </MenuContent>
    </Menu>,
  );

  await user.tab();
  await user.keyboard("{Enter}");
  expect(screen.getByRole("menu", { name: "Ada" })).toBeDefined();
  expect(focused()).toBe("Settings");

  await user.keyboard("{ArrowDown}");
  expect(focused()).toBe("Sign out");
  await user.keyboard("{Enter}");
  expect(onSelect).toHaveBeenCalledOnce();
  expect(screen.queryByRole("menu")).toBeNull();
  expect(document.activeElement).toBe(screen.getByRole("button", { name: "Ada" }));

  await user.keyboard("{Enter}{Escape}");
  expect(screen.queryByRole("menu")).toBeNull();
  expect(onSelect).toHaveBeenCalledOnce();
  expect(document.activeElement).toBe(screen.getByRole("button", { name: "Ada" }));
});

test("does not choose an item with the key that opened the menu, still held down", async () => {
  const user = userEvent.setup();
  const onSelect = vi.fn();
  render(
    <Menu>
      <MenuTrigger>
        <Button>Ada</Button>
      </MenuTrigger>
      <MenuContent>
        <MenuItem onSelect={onSelect}>Sign out</MenuItem>
      </MenuContent>
    </Menu>,
  );

  await user.tab();
  await user.keyboard("{Enter>5/}");
  expect(screen.getByRole("menu")).toBeDefined();
  expect(onSelect).not.toHaveBeenCalled();
});

test("says which choice is made, and changes it with the keyboard", async () => {
  const user = userEvent.setup();
  const onValueChange = vi.fn();
  render(
    <Menu defaultOpen>
      <MenuTrigger>
        <Button>Team</Button>
      </MenuTrigger>
      <MenuContent>
        <MenuChoices value="design" onValueChange={onValueChange}>
          <MenuChoice value="design">Design</MenuChoice>
          <MenuChoice value="platform">Platform</MenuChoice>
        </MenuChoices>
      </MenuContent>
    </Menu>,
  );
  expect(screen.getByRole("menuitemradio", { checked: true }).textContent).toBe("Design");

  await user.keyboard("{ArrowDown}{ArrowDown}{Enter}");
  expect(onValueChange).toHaveBeenCalledExactlyOnceWith("platform");
});
