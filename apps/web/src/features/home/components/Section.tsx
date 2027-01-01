import type { ReactNode } from "react";

type SectionProps = {
  title: string;
  description: string;
  children: ReactNode;
};

/** A part of the page: a title, a short text, and what illustrates it. */
export function Section({ title, description, children }: SectionProps) {
  return (
    <section className="mx-auto flex w-full max-w-5xl flex-col gap-10 px-4 py-12 sm:px-8 sm:py-20">
      <div className="grid gap-5 lg:grid-cols-2 lg:gap-12">
        <h2 className="text-title text-balance">{title}</h2>
        <p className="max-w-lg text-lg text-pretty">{description}</p>
      </div>
      {children}
    </section>
  );
}
