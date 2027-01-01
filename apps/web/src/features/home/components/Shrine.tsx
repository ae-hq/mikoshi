import { AgentProcession, NotchBox } from "@mikoshi/ui";

import { Kana } from "./Kana";

/** Where the name comes from. */
export function Shrine() {
  return (
    <section className="mx-auto w-full max-w-5xl px-4 py-12 sm:px-8">
      <NotchBox
        variant="solid"
        topLeft={<p className="max-w-56">Mikoshi: a small shrine that a team carries together.</p>}
        topRight={<Kana />}
        bottomLeft="Black: your agent."
        bottomRight="White: theirs."
      >
        <AgentProcession className="h-56 sm:h-80" />
      </NotchBox>
    </section>
  );
}
