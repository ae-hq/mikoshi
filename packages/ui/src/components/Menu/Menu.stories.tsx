import type { Meta, StoryObj } from "@storybook/react-vite";

import { Button } from "../Button/Button";
import { Icon } from "../Icon/Icon";
import { Menu } from "./Menu";
import { MenuChoice } from "./MenuChoice";
import { MenuChoices } from "./MenuChoices";
import { MenuContent } from "./MenuContent";
import { MenuItem } from "./MenuItem";
import { MenuTrigger } from "./MenuTrigger";

const LONG_NAME = "The people who look after the payments and everything around them";

const meta = {
  component: Menu,
  subcomponents: { MenuTrigger, MenuContent, MenuItem, MenuChoices, MenuChoice },
  args: {
    children: (
      <>
        <MenuTrigger>
          <Button variant="secondary">
            Ada
            <Icon name="chevron-down" size="sm" />
          </Button>
        </MenuTrigger>
        <MenuContent>
          <MenuItem>Settings</MenuItem>
          <MenuItem disabled>Invite</MenuItem>
          <MenuItem>Sign out</MenuItem>
        </MenuContent>
      </>
    ),
  },
} satisfies Meta<typeof Menu>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Closed: Story = {};
export const Open: Story = { args: { defaultOpen: true } };
/** A name of any length. The button cuts it, and the menu shows it whole. */
export const Choices: Story = {
  args: {
    defaultOpen: true,
    children: (
      <>
        <MenuTrigger>
          <Button variant="secondary" className="max-w-48">
            <span className="truncate">{LONG_NAME}</span>
            <Icon name="chevron-down" size="sm" />
          </Button>
        </MenuTrigger>
        <MenuContent>
          <MenuChoices value="payments" aria-label="Team">
            <MenuChoice value="platform">Platform</MenuChoice>
            <MenuChoice value="payments">{LONG_NAME}</MenuChoice>
            <MenuChoice value="design">Design</MenuChoice>
          </MenuChoices>
        </MenuContent>
      </>
    ),
  },
};
