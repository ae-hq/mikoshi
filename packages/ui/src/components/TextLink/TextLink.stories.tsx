import type { Meta, StoryObj } from "@storybook/react-vite";

import { TextLink } from "./TextLink";

const meta = {
  component: TextLink,
  args: { href: "https://example.com", children: "the design system" },
  render: (args) => (
    <p>
      Read about <TextLink {...args} /> first.
    </p>
  ),
} satisfies Meta<typeof TextLink>;

export default meta;

export const Default: StoryObj<typeof meta> = {};
