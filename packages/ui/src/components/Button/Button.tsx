import type { ComponentProps } from "react";

import { cn } from "../../lib/cn";
import { type ButtonVariants, buttonVariants } from "./buttonVariants";

export type ButtonProps = ComponentProps<"button"> & ButtonVariants;

export function Button({ className, variant, size, type = "button", ...props }: ButtonProps) {
  return (
    <button type={type} className={cn(buttonVariants({ variant, size }), className)} {...props} />
  );
}
