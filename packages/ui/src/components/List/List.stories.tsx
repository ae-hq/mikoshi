import type { Meta, StoryObj } from "@storybook/react-vite";

import { Avatar } from "../Avatar/Avatar";
import { Badge } from "../Badge/Badge";
import { Button } from "../Button/Button";
import { TextLink } from "../TextLink/TextLink";
import { List } from "./List";
import { ListItem } from "./ListItem";

const meta = {
  component: List,
  subcomponents: { ListItem },
  args: {
    children: (
      <>
        <ListItem
          media={<Avatar name="Ada Lovelace" />}
          title="Ada Lovelace"
          details="Reading, since this morning"
          actions={
            <Button variant="secondary" size="sm">
              Remove
            </Button>
          }
        />
        <ListItem
          media={<Avatar name="Alan Turing" />}
          title="Alan Turing"
          details="Away"
          actions={
            <Button variant="secondary" size="sm">
              Remove
            </Button>
          }
        />
      </>
    ),
  },
} satisfies Meta<typeof List>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Links: Story = {
  args: {
    children: (
      <>
        <ListItem
          title={<TextLink href="#first">The first chapter</TextLink>}
          details="Yesterday"
          actions={
            <Badge variant="success" dot>
              Done
            </Badge>
          }
        />
        <ListItem title={<TextLink href="#second">The second chapter</TextLink>} />
      </>
    ),
  },
};
export const LongNames: Story = {
  args: {
    children: (
      <ListItem
        media={<Avatar name="Ada" />}
        title={"a-name-without-any-space-".repeat(8)}
        details={"and-details-that-never-end-".repeat(8)}
        actions={
          <Button variant="secondary" size="sm">
            Remove
          </Button>
        }
      />
    ),
  },
};
