import type { Meta, StoryObj } from "@storybook/react-vite";

import { AgentFigure } from "./AgentFigure";

const meta = {
  component: AgentFigure,
  args: { agent: "claude", size: "lg" },
} satisfies Meta<typeof AgentFigure>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Claude: Story = {};
export const Codex: Story = { args: { agent: "codex" } };
export const Gemini: Story = { args: { agent: "gemini" } };
export const SomeoneElse: Story = { args: { owner: "theirs" } };
export const Running: Story = { args: { pose: "run" } };
export const Poses: Story = {
  render: (args) => (
    <div className="flex flex-wrap">
      {(["stand", "run", "wave", "cheer", "hold", "sit"] as const).map((pose) => (
        <AgentFigure key={pose} {...args} pose={pose} />
      ))}
    </div>
  ),
};
export const FacingLeft: Story = { args: { agent: "codex", pose: "hold", facing: "left" } };
export const Small: Story = { args: { size: "sm" } };
