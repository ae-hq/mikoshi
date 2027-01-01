import { DropdownMenu } from "radix-ui";
import type { ComponentProps } from "react";

export type MenuTriggerProps = Omit<ComponentProps<typeof DropdownMenu.Trigger>, "asChild">;

/** Wraps the Button that opens the menu. The focus returns to it when the menu closes. */
export function MenuTrigger(props: MenuTriggerProps) {
  return <DropdownMenu.Trigger asChild {...props} />;
}
