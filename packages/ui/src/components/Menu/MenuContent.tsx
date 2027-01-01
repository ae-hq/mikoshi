import { DropdownMenu } from "radix-ui";
import type { ComponentProps, KeyboardEvent } from "react";

import { cn } from "../../lib/cn";

// Radix places the menu with numbers of pixels, so these cannot be tokens.
const GAP_WITH_BUTTON = 4;
const GAP_WITH_SCREEN = 8;

export type MenuContentProps = Omit<
  ComponentProps<typeof DropdownMenu.Content>,
  "onKeyDownCapture"
>;

/** The key held down to open the menu must not choose its first item. */
function ignoreExtraPresses(event: KeyboardEvent<HTMLElement>) {
  const closing = event.currentTarget.dataset.state === "closed";
  if ((event.key === "Enter" || event.key === " ") && (event.repeat || closing)) {
    event.preventDefault();
    event.stopPropagation();
  }
}

/**
 * Takes the name of its button for screen readers. It ignores the pointer and the
 * keyboard while it closes, so an action does not run twice.
 */
export function MenuContent({ className, ...props }: MenuContentProps) {
  return (
    <DropdownMenu.Portal>
      <DropdownMenu.Content
        align="start"
        sideOffset={GAP_WITH_BUTTON}
        collisionPadding={GAP_WITH_SCREEN}
        className={cn(
          "z-menu max-h-(--radix-dropdown-menu-content-available-height) max-w-72 min-w-44 origin-(--radix-dropdown-menu-content-transform-origin) overflow-y-auto rounded-xl border-line border-border bg-surface p-1.5 text-foreground shadow-overlay outline-none motion-safe:animate-pop-in closed:pointer-events-none! motion-safe:closed:animate-pop-out",
          className,
        )}
        {...props}
        onKeyDownCapture={ignoreExtraPresses}
      />
    </DropdownMenu.Portal>
  );
}
