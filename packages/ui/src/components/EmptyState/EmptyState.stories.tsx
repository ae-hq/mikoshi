import type { Meta, StoryObj } from "@storybook/react-vite";

import { Button } from "../Button/Button";
import { AgentFigure } from "../AgentFigure/AgentFigure";
import { EmptyState } from "./EmptyState";

const meta = {
  component: EmptyState,
  args: { title: "No items yet", description: "Items appear here once you create one." },
} satisfies Meta<typeof EmptyState>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Large: Story = {
  args: { size: "lg", media: <AgentFigure agent="claude" size="lg" /> },
};
export const WithAction: Story = { args: { action: <Button size="sm">Create an item</Button> } };
