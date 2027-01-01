import { DropdownMenu } from "radix-ui";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";
import { menuItemStyles } from "./menuItemStyles";

export type MenuItemProps = ComponentProps<typeof DropdownMenu.Item>;

/** An action. Listen to `onSelect`, which also works with the keyboard. */
export function MenuItem({ className, ...props }: MenuItemProps) {
  return <DropdownMenu.Item className={cn(menuItemStyles, className)} {...props} />;
}
