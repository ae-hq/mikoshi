import { Dialog as DialogPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

export type DialogTriggerProps = ComponentProps<typeof DialogPrimitive.Trigger>;

export function DialogTrigger(props: DialogTriggerProps) {
  return <DialogPrimitive.Trigger {...props} />;
}
