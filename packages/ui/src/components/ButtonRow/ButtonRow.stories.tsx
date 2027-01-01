import type { Meta, StoryObj } from "@storybook/react-vite";

import { Button } from "../Button/Button";
import { ButtonRow } from "./ButtonRow";

const meta = {
  component: ButtonRow,
  args: {
    children: (
      <>
        <Button>Invite someone</Button>
        <Button variant="secondary">Cancel</Button>
      </>
    ),
  },
} satisfies Meta<typeof ButtonRow>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Narrow: Story = { args: { className: "w-40" } };
