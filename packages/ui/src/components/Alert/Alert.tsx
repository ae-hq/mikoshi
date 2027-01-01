import { cva, type VariantProps } from "class-variance-authority";
import type { ReactNode } from "react";

import { cn } from "../../lib/cn";
import { Icon } from "../Icon/Icon";

const alertVariants = cva("flex items-start gap-3 rounded-xl p-4 text-sm text-foreground", {
  variants: {
    variant: {
      info: "bg-tint",
      success: "bg-success-soft",
      pending: "bg-pending-soft",
      danger: "bg-danger-soft",
    },
  },
});

const looks = {
  info: { icon: "info", color: "text-foreground" },
  success: { icon: "circle-check", color: "text-success-text" },
  pending: { icon: "clock", color: "text-pending-text" },
  danger: { icon: "alert", color: "text-danger-text" },
} as const;

export type AlertProps = Required<VariantProps<typeof alertVariants>> & {
  /** Says what happened in words. The icon and the color are not read aloud. */
  title: string;
  /** More details, or what to do next. */
  children?: ReactNode;
  /** Usually a Button. Under the pointer, a TextLink is too pale on these colors. */
  action?: ReactNode;
  className?: string;
};

/**
 * A message inside a page. Screen readers announce it when it changes, so keep the
 * same Alert on the page when a wait becomes a success.
 */
export function Alert({ variant, title, children, action, className }: AlertProps) {
  const { icon, color } = looks[variant ?? "info"];
  return (
    <div
      role={variant === "danger" ? "alert" : "status"}
      className={cn(alertVariants({ variant }), className)}
    >
      <Icon name={icon} className={color} />
      <div className="flex min-w-0 grow flex-col gap-1 wrap-anywhere">
        <p className="font-medium">{title}</p>
        <div className="empty:hidden">{children}</div>
        <div className="flex flex-wrap gap-2 pt-2 empty:hidden">{action}</div>
      </div>
    </div>
  );
}
