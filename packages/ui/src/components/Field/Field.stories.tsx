import type { Meta, StoryObj } from "@storybook/react-vite";

import { Field } from "./Field";

const meta = {
  component: Field,
  args: { label: "Name", placeholder: "Ada Lovelace" },
} satisfies Meta<typeof Field>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const WithHelp: Story = { args: { help: "Other people see this name." } };
export const WithError: Story = {
  args: {
    help: "Other people see this name.",
    error: "This name is taken. Choose another one.",
    defaultValue: "ada",
  },
};
export const Disabled: Story = { args: { disabled: true } };
