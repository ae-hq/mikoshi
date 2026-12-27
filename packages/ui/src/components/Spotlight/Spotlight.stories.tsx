import type { Meta, StoryObj } from "@storybook/react-vite";

import { EmptyState } from "../EmptyState/EmptyState";
import { Orbs } from "../Orbs/Orbs";
import { Spotlight } from "./Spotlight";

const meta = {
  component: Spotlight,
  args: { children: <EmptyState media={<Orbs size="lg" />} title="Nothing here yet" /> },
} satisfies Meta<typeof Spotlight>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {};
