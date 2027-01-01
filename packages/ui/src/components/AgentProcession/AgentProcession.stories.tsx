import type { Meta, StoryObj } from "@storybook/react-vite";

import { AgentProcession } from "./AgentProcession";

const meta = {
  component: AgentProcession,
  args: { className: "max-w-2xl" },
} satisfies Meta<typeof AgentProcession>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const OnASolidBlock: Story = {
  decorators: [
    (Story) => (
      <div className="solid p-5">
        <Story />
      </div>
    ),
  ],
};
