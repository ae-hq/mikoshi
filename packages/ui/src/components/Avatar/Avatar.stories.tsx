import type { Meta, StoryObj } from "@storybook/react-vite";

import { Avatar } from "./Avatar";

const PICTURE = `data:image/svg+xml,${encodeURIComponent(
  '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 2 1"><path fill="olive" d="M0 0h2v1H0z"/><circle cx="1" cy=".5" r=".3" fill="white"/></svg>',
)}`;

const meta = {
  component: Avatar,
  args: { name: "Ada Lovelace" },
} satisfies Meta<typeof Avatar>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Initials: Story = {};
export const Picture: Story = { args: { src: PICTURE } };
export const BrokenPicture: Story = { args: { src: "data:image/png;base64,AAAA" } };
export const Small: Story = { args: { size: "sm" } };
