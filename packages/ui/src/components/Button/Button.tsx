import { type ComponentProps, type KeyboardEvent, useId } from "react";

import { cn } from "../../lib/cn";
import { Icon } from "../Icon/Icon";
import { type ButtonVariants, buttonVariants } from "./buttonVariants";

type ButtonLoading =
  | { loading?: undefined; loadingLabel?: undefined }
  | {
      /** True while the action runs. The button keeps its size and ignores clicks. */
      loading: boolean;
      /** Says what is happening, for screen reader users. */
      loadingLabel: string;
    };

export type ButtonProps = ComponentProps<"button"> & ButtonVariants & ButtonLoading;

export function Button({
  className,
  variant,
  size,
  type = "button",
  loading = false,
  loadingLabel,
  children,
  ...props
}: ButtonProps) {
  const labelId = useId();

  // A key held down presses once. Otherwise a menu or a dialog that gives the focus
  // back to this button would open again.
  const onKeyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
    if (event.repeat && (event.key === "Enter" || event.key === " ")) {
      if (event.key === "Enter") event.preventDefault();
      return;
    }
    props.onKeyDown?.(event);
  };

  // The button is not disabled while it loads, because it would lose the focus.
  // Canceling the click also stops the form from being sent again. Menus open
  // before the click, so what they listen to is removed.
  const busyProps: ComponentProps<"button"> = {
    "aria-busy": true,
    "aria-disabled": true,
    // The hidden label still names the button, unless it already has another name.
    "aria-labelledby":
      props["aria-labelledby"] ?? (props["aria-label"] === undefined ? labelId : undefined),
    onPointerDown: undefined,
    onMouseDown: undefined,
    onKeyDown: undefined,
    onClick: (event) => {
      event.preventDefault();
      event.stopPropagation();
    },
  };

  return (
    <>
      {loadingLabel !== undefined && (
        <span role="status" className="sr-only">
          {loading && loadingLabel}
        </span>
      )}
      <button
        type={type}
        className={cn(buttonVariants({ variant, size }), className)}
        {...props}
        onKeyDown={onKeyDown}
        {...(loading && busyProps)}
      >
        {/* The label keeps its place while it is hidden, so the button keeps its size. */}
        <span id={labelId} className={cn("contents", loading && "invisible")}>
          {children}
        </span>
        {loading && (
          <Icon
            name="loading"
            size="sm"
            className="absolute animate-spin motion-reduce:animate-none"
          />
        )}
      </button>
    </>
  );
}
