import type { Meta, StoryObj } from "@storybook/react-vite";

import { Button } from "../Button/Button";
import { Alert } from "./Alert";

const meta = {
  component: Alert,
  args: { variant: "info", title: "A new version is ready" },
} satisfies Meta<typeof Alert>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Info: Story = { args: { children: "It starts the next time you open the page." } };
export const Success: Story = { args: { variant: "success", title: "The laptop is connected" } };
export const Pending: Story = { args: { variant: "pending", title: "Waiting for the laptop" } };
export const Danger: Story = {
  args: {
    variant: "danger",
    title: "The laptop did not answer",
    children: "Check that it is on, then try again.",
    action: (
      <Button variant="secondary" size="sm">
        Try again
      </Button>
    ),
  },
};
