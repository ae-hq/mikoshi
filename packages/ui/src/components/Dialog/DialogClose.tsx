import { Dialog as DialogPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

export type DialogCloseProps = Omit<ComponentProps<typeof DialogPrimitive.Close>, "asChild">;

/** Wraps the Button that closes the dialog. */
export function DialogClose(props: DialogCloseProps) {
  return <DialogPrimitive.Close asChild {...props} />;
}
