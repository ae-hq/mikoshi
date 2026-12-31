import type { ComponentProps } from "react";

/** A table that scrolls on its own when the screen is too narrow. */
export function TableBlock({ children }: ComponentProps<"table">) {
  return (
    <div className="overflow-x-auto">
      <table>{children}</table>
    </div>
  );
}
