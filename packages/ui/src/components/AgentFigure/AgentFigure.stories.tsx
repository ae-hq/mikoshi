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
export const Running: Story = { args: { motion: "run" } };
export const Small: Story = { args: { size: "sm" } };
