import { DropdownMenu } from "radix-ui";
import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";
import { Icon } from "../Icon/Icon";
import { menuItemStyles } from "./menuItemStyles";

export type MenuChoiceProps = Omit<ComponentProps<typeof DropdownMenu.RadioItem>, "asChild">;

export function MenuChoice({ className, children, ...props }: MenuChoiceProps) {
  return (
    <DropdownMenu.RadioItem className={cn(menuItemStyles, className)} {...props}>
      <span className="min-w-0 grow">{children}</span>
      {/* Keeps its place when it is hidden, so the menu keeps its width. */}
      <span className="size-4 shrink-0">
        <DropdownMenu.ItemIndicator>
          <Icon name="check" size="sm" />
        </DropdownMenu.ItemIndicator>
      </span>
    </DropdownMenu.RadioItem>
  );
}
