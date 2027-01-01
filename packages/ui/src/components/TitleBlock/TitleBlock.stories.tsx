import type { Meta, StoryObj } from "@storybook/react-vite";

import { AgentFigure } from "../AgentFigure/AgentFigure";
import { Button } from "../Button/Button";
import { TitleBlock } from "./TitleBlock";

const meta = {
  component: TitleBlock,
  args: { lines: ["Ask their", "agent, not", "them"] },
} satisfies Meta<typeof TitleBlock>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Alone: Story = {};
export const Full: Story = {
  args: {
    note: "A note in the notch.",
    figure: <AgentFigure agent="claude" facing="left" />,
    children: (
      <div className="flex flex-col items-start gap-4">
        <p>A short text, next to the last line.</p>
        <Button>Main action</Button>
      </div>
    ),
  },
};
