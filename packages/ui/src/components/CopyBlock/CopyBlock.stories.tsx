import type { Meta, StoryObj } from "@storybook/react-vite";

import { CopyBlock } from "./CopyBlock";

const meta = {
  component: CopyBlock,
  args: {
    text: "make install",
    copyLabel: "Copy",
    copiedLabel: "Copied",
    failedLabel: "Could not copy",
  },
} satisfies Meta<typeof CopyBlock>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Long: Story = {
  args: {
    text: "git clone https://example.com/a-team/a-project-with-a-long-name.git && cd a-project-with-a-long-name && make install && make dev",
  },
};
