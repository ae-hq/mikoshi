import type { ReactNode } from "react";

import { cn } from "../../lib/cn";

export type TitleBlockProps = {
  /** The title, cut where it reads well. Two or three lines of about ten letters. */
  lines: readonly string[];
  /** A few words in the notch of the first line, which cuts the letters a little. */
  note?: ReactNode;
  /** Who stands at the end of the first line, when the second one is longer. Decorative. */
  figure?: ReactNode;
  /** What fills the room next to the last line, which has to be short. */
  children?: ReactNode;
  className?: string;
};

/**
 * The title of a page, very large, in stepped black blocks. Its size follows the width of the block.
 * Only these titles can be cut by a notch, never a message or a button.
 */
export function TitleBlock({ lines, note, figure, children, className }: TitleBlockProps) {
  return (
    <div className={cn("@container w-full max-w-4xl", className)}>
      <div className="relative isolate grid gap-6">
        <h1 className="text-display whitespace-nowrap @2xl:col-start-1 @2xl:row-start-1">
          {lines.map((line, index) => (
            <span
              key={line}
              className={cn(
                "relative block w-fit solid px-step",
                index % 2 === 0 && "ml-step",
                index === 0 && "pt-step",
                index === lines.length - 1 && "pb-step",
              )}
            >
              {/* Above the next block, which would hide the end of a g. */}
              <span className="relative z-raised">{line} </span>
              {index === 0 && (
                <span
                  aria-hidden="true"
                  className="absolute bottom-0 left-full hidden solid @2xl:block"
                >
                  {figure}
                </span>
              )}
              {index === lines.length - 1 && (
                <span
                  aria-hidden="true"
                  className="absolute -right-px -bottom-px z-raised h-3/10 w-1/4 bg-foreground"
                />
              )}
            </span>
          ))}
        </h1>
        {note !== undefined && (
          <p className="top-0 left-4/12 z-raised -order-1 bg-canvas text-sm @2xl:absolute @2xl:px-3 @2xl:pb-3">
            {note}
          </p>
        )}
        {children !== undefined && (
          <div className="@2xl:col-start-1 @2xl:row-start-1 @2xl:w-5/12 @2xl:self-end @2xl:justify-self-end">
            {children}
          </div>
        )}
      </div>
    </div>
  );
}
