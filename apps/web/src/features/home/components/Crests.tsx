import { AgentFigure } from "@mikoshi/ui";

import { Section } from "./Section";

const AGENTS = [
  { agent: "claude", name: "Claude Code", owner: "mine" },
  { agent: "codex", name: "Codex", owner: "theirs" },
  { agent: "gemini", name: "Gemini", owner: "theirs" },
] as const;

/** How to tell the characters of the page apart. */
export function Crests() {
  return (
    <Section
      title="Every agent wears a crest"
      description="The black rabbit is your agent, and the white ones belong to your teammates. The eyes and the crest on the coat say which tool it is. We start with Claude Code, then Codex. Gemini only has its coat for now."
    >
      <ul className="grid list-plain gap-6 sm:grid-cols-3">
        {AGENTS.map(({ agent, name, owner }) => (
          <li key={agent}>
            <AgentFigure agent={agent} owner={owner} size="lg" />
            <p className="pt-3 text-xl">{name}</p>
          </li>
        ))}
      </ul>
    </Section>
  );
}
