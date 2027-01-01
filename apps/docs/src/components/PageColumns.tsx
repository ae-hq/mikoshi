import type { ReactNode } from "react";

type PageColumnsProps = {
  children: ReactNode;
  /** Shown on the right of a wide screen. */
  side?: ReactNode;
};

export function PageColumns({ children, side }: PageColumnsProps) {
  return (
    <div className="flex justify-between gap-12 py-10">
      <main className="flex w-full max-w-2xl min-w-0 flex-col gap-12">{children}</main>
      {side !== undefined && (
        <aside className="sticky top-30 hidden h-fit w-56 shrink-0 xl:block">{side}</aside>
      )}
    </div>
  );
}
