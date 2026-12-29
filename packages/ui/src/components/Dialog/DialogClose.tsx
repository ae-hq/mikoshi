import { Dialog as DialogPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

export type DialogCloseProps = ComponentProps<typeof DialogPrimitive.Close>;

export function DialogClose(props: DialogCloseProps) {
  return <DialogPrimitive.Close {...props} />;
}
