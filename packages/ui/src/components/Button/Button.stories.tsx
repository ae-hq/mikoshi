import type { Meta, StoryObj } from "@storybook/react-vite";

import { Button } from "./Button";
import { ButtonLink } from "./ButtonLink";

const meta = {
  component: Button,
  subcomponents: { ButtonLink },
  args: { children: "Button" },
} satisfies Meta<typeof Button>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Primary: Story = {};
export const Brand: Story = { args: { variant: "brand" } };
export const Secondary: Story = { args: { variant: "secondary" } };
export const Soft: Story = { args: { variant: "soft" } };
export const Ghost: Story = { args: { variant: "ghost" } };
export const Danger: Story = { args: { variant: "danger" } };
export const Small: Story = { args: { size: "sm" } };
export const Large: Story = { args: { size: "lg" } };
export const Disabled: Story = { args: { disabled: true } };
export const Link: Story = {
  render: () => <ButtonLink href="https://example.com">Link</ButtonLink>,
};
