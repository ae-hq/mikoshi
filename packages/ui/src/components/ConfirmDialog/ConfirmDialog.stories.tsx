import type { Meta, StoryObj } from "@storybook/react-vite";

import { Button } from "../Button/Button";
import { ConfirmDialog } from "./ConfirmDialog";

const wait = () => new Promise<void>((resolve) => setTimeout(resolve, 1500));

const meta = {
  component: ConfirmDialog,
  args: {
    trigger: <Button variant="secondary">Delete</Button>,
    title: "Delete the blue notebook?",
    description: "Its pages are lost for everyone. You cannot undo this.",
    confirmLabel: "Delete",
    confirmingLabel: "Deleting",
    cancelLabel: "Cancel",
    failedLabel: "Could not delete it. Try again.",
    onConfirm: wait,
  },
} satisfies Meta<typeof ConfirmDialog>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Failing: Story = {
  args: {
    onConfirm: async () => {
      await wait();
      throw new Error("refused");
    },
  },
};
export const LongName: Story = {
  args: { title: `Delete ${"a-notebook-with-a-very-long-name-".repeat(4)}?` },
};
