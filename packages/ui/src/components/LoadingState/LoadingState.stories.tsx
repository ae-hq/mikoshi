import type { Meta, StoryObj } from "@storybook/react-vite";

import { LoadingState } from "./LoadingState";

const meta = {
  component: LoadingState,
  args: { label: "Loading items", agent: "claude" },
} satisfies Meta<typeof LoadingState>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Small: Story = { args: { size: "sm" } };
