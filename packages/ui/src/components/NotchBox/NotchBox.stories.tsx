import type { Meta, StoryObj } from "@storybook/react-vite";

import { NotchBox } from "./NotchBox";

const meta = {
  component: NotchBox,
  args: {
    className: "max-w-lg",
    topLeft: "Ada, 14:02",
    children: "Why does the payment job retry 7 times?",
  },
} satisfies Meta<typeof NotchBox>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Outline: Story = { args: { bottomRight: "payments/retry.go, line 42" } };
export const Solid: Story = { args: { variant: "solid" } };
export const EveryCorner: Story = {
  args: { topRight: "Top right", bottomLeft: "Bottom left", bottomRight: "Bottom right" },
};
