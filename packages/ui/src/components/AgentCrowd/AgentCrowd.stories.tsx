import type { Meta, StoryObj } from "@storybook/react-vite";

import { Card } from "../Card/Card";
import { CardTitle } from "../Card/CardTitle";
import { AgentCrowd } from "./AgentCrowd";

const meta = {
  component: AgentCrowd,
  parameters: { layout: "fullscreen" },
  args: {
    className: "grid min-h-dvh place-items-center bg-brand-soft p-8",
    children: (
      <Card data-obstacle>
        <CardTitle>They go around this card</CardTitle>
      </Card>
    ),
  },
} satisfies Meta<typeof AgentCrowd>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {};
