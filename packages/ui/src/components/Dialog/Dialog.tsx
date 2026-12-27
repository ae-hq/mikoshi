import { Dialog as DialogPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

export type DialogProps = ComponentProps<typeof DialogPrimitive.Root>;

export function Dialog(props: DialogProps) {
  return <DialogPrimitive.Root {...props} />;
}
