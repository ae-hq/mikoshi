import type { ReactNode } from "react";

type SectionProps = {
  title: string;
  description: string;
  children: ReactNode;
};

/** A part of the page: a title, a short text, and what illustrates it. */
export function Section({ title, description, children }: SectionProps) {
  return (
    <section className="mx-auto flex w-full max-w-2xl flex-col gap-8 px-4 py-12 sm:px-8 sm:py-16">
      <div className="flex flex-col gap-4">
        <h2 className="text-title font-medium text-balance">{title}</h2>
        <p className="text-lg text-pretty">{description}</p>
      </div>
      {children}
    </section>
  );
}
