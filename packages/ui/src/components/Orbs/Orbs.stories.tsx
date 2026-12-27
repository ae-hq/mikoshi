import type { Meta, StoryObj } from "@storybook/react-vite";

import { Orbs } from "./Orbs";

const meta = { component: Orbs } satisfies Meta<typeof Orbs>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Small: Story = { args: { size: "sm" } };
export const Large: Story = { args: { size: "lg" } };
export const Orbit: Story = { args: { motion: "orbit" } };
