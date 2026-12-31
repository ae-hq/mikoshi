import type { Meta, StoryObj } from "@storybook/react-vite";

import { AgentRelay } from "./AgentRelay";

const meta = {
  component: AgentRelay,
  args: { mode: "carried", className: "max-w-2xl" },
} satisfies Meta<typeof AgentRelay>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Carried: Story = {};
export const Direct: Story = { args: { mode: "direct" } };
