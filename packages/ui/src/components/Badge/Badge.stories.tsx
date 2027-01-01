import type { Meta, StoryObj } from "@storybook/react-vite";

import { Badge } from "./Badge";

const meta = {
  component: Badge,
  args: { children: "Badge" },
} satisfies Meta<typeof Badge>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Outline: Story = {};
export const Solid: Story = { args: { variant: "solid" } };
export const On: Story = { args: { mark: "on" } };
export const Off: Story = { args: { mark: "off" } };
export const Mono: Story = { args: { mono: true } };
