import type { Meta, StoryObj } from "@storybook/react-vite";

import { AgentHead } from "./AgentHead";

const meta = {
  component: AgentHead,
  args: { agent: "claude", size: "lg" },
} satisfies Meta<typeof AgentHead>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const SomeoneElse: Story = { args: { owner: "theirs" } };
export const Moods: Story = {
  render: (args) => (
    <ul className="flex flex-wrap gap-4 text-center">
      {(["ready", "listening", "answered", "waiting", "asleep", "failed"] as const).map((mood) => (
        <li key={mood}>
          <AgentHead {...args} mood={mood} />
          {mood}
        </li>
      ))}
    </ul>
  ),
};
