import { AgentHead } from "@mikoshi/ui";

/** The head of a rabbit and the name of the product. */
export function Logo() {
  return (
    <span className="flex items-center text-lg sm:text-xl">
      {/* The room that its ears need in other moods stays empty here. */}
      <AgentHead className="-mx-2" />
      Mikoshi
    </span>
  );
}
