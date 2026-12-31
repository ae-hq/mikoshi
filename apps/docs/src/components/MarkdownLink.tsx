import { TextLink } from "@mikoshi/ui";
import type { ComponentProps } from "react";

export function MarkdownLink({ href = "", ...props }: ComponentProps<"a">) {
  return <TextLink href={href} {...props} />;
}
