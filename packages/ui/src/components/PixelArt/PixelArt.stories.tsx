import type { Meta, StoryObj } from "@storybook/react-vite";

import { ANSWER, QUESTION } from "../../figure/festival";
import { PixelArt } from "./PixelArt";

const meta = {
  component: PixelArt,
  args: { frames: [ANSWER], columns: 12, rows: 12, className: "size-24" },
} satisfies Meta<typeof PixelArt>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Answer: Story = {};
export const Question: Story = { args: { frames: [QUESTION] } };
