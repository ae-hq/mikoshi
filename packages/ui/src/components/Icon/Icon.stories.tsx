import type { Meta, StoryObj } from "@storybook/react-vite";

import { Icon, type IconProps } from "./Icon";
import { icons } from "./icons";

const meta = {
  component: Icon,
  args: { name: "check" },
} satisfies Meta<typeof Icon>;

export default meta;

type Story = StoryObj<typeof meta>;

const names = Object.keys(icons) as IconProps["name"][];

export const Default: Story = {};
export const Small: Story = { args: { size: "sm" } };
export const Large: Story = { args: { size: "lg" } };
export const All: Story = {
  render: () => (
    <ul className="flex flex-wrap gap-6">
      {names.map((name) => (
        <li key={name} className="flex items-center gap-2">
          <Icon name={name} />
          {name}
        </li>
      ))}
    </ul>
  ),
};
