import { DropdownMenu } from "radix-ui";
import type { ComponentProps } from "react";

export type MenuProps = ComponentProps<typeof DropdownMenu.Root>;

/** A list of actions or choices that a button opens. */
export function Menu(props: MenuProps) {
  return <DropdownMenu.Root {...props} />;
}
