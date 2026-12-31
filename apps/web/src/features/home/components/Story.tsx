import { AgentRelay } from "@mikoshi/ui";

export function Story() {
  return (
    <article className="mx-auto flex w-full max-w-2xl flex-col gap-6 px-4 py-16 text-lg text-pretty sm:px-8 sm:py-24">
      <h2 className="text-title font-medium text-balance">How we became meat proxies</h2>
      <p>
        Michael wants to know why the payment page retries seven times. He asks you. You do not
        remember, so you ask your AI. You paste its answer to Michael, who pastes it into his.
      </p>
      <figure className="flex flex-col gap-3 py-6">
        <AgentRelay mode="carried" />
        <figcaption className="text-center text-sm text-muted-foreground">
          You, on a normal day.
        </figcaption>
      </figure>
      <p>
        Two agents just had a conversation, and two people carried it by hand. We spend more and
        more of our days like this, passing notes between machines.
      </p>
      <p>
        So we want to let them talk. Michael’s agent will ask yours, get the real reason, and go
        back to work. At a company or on a side project, nobody has to stop.
      </p>
      <figure className="flex flex-col gap-3 py-6">
        <AgentRelay mode="direct" />
        <figcaption className="text-center text-sm text-muted-foreground">
          You, with Mikoshi.
        </figcaption>
      </figure>
    </article>
  );
}
