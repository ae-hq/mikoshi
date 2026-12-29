import type { ReactNode } from "react";

type CoverProps = {
  children: ReactNode;
};

export function Cover({ children }: CoverProps) {
  return (
    <div className="flex min-w-0 grow flex-col gap-6 p-4 sm:min-h-dvh sm:pl-5">{children}</div>
  );
}
