import { CopyBlock } from "@mikoshi/ui";
import type { ComponentProps, ReactElement } from "react";

/** A block of code. Commands get a button to copy them. */
export function CodeBlock({ children }: ComponentProps<"pre">) {
  // Markdown always puts one <code> in <pre>, with the language in its class.
  const { className, children: code } = (children as ReactElement<ComponentProps<"code">>).props;

  if (/^language-(sh|bash)$/.test(className ?? "") && typeof code === "string") {
    return (
      <CopyBlock
        text={code.trimEnd()}
        copyLabel="Copy"
        copiedLabel="Copied"
        failedLabel="Could not copy"
      />
    );
  }
  return (
    <pre className="overflow-x-auto border-line border-foreground p-4 font-mono text-sm">
      {children}
    </pre>
  );
}
