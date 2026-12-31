import { Dialog as DialogPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

export type DialogTriggerProps = Omit<ComponentProps<typeof DialogPrimitive.Trigger>, "asChild">;

/** Wraps the Button that opens the dialog. */
export function DialogTrigger(props: DialogTriggerProps) {
  return <DialogPrimitive.Trigger asChild {...props} />;
}
