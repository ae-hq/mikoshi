import { DropdownMenu } from "radix-ui";
import type { ComponentProps } from "react";

export type MenuChoicesProps = Omit<
  ComponentProps<typeof DropdownMenu.RadioGroup>,
  "defaultValue" | "value"
> & {
  /** The choice made. Change it in `onValueChange`. */
  value: string;
};

/** Holds the MenuChoice of one question. Only one of them is chosen at a time. */
export function MenuChoices(props: MenuChoicesProps) {
  return <DropdownMenu.RadioGroup {...props} />;
}
