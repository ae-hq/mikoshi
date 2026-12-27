import type { Meta, StoryObj } from "@storybook/react-vite";

import { Button } from "../Button/Button";
import { ErrorState } from "./ErrorState";

const meta = {
  component: ErrorState,
  args: { title: "Could not load the items", description: "Check your connection." },
} satisfies Meta<typeof ErrorState>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const WithAction: Story = { args: { action: <Button size="sm">Try again</Button> } };
