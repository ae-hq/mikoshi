import type { Meta, StoryObj } from "@storybook/react-vite";

import { Badge } from "./Badge";

const meta = {
  component: Badge,
  args: { children: "Badge" },
} satisfies Meta<typeof Badge>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Neutral: Story = {};
export const Brand: Story = { args: { variant: "brand" } };
export const Outline: Story = { args: { variant: "outline" } };
export const Success: Story = { args: { variant: "success", dot: true } };
export const Pending: Story = { args: { variant: "pending", dot: true } };
export const Danger: Story = { args: { variant: "danger", dot: true } };
export const Mono: Story = { args: { mono: true } };
