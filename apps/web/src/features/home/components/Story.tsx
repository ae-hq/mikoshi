import { AgentRelay, NotchBox } from "@mikoshi/ui";

export function Story() {
  return (
    <article className="mx-auto grid w-full max-w-5xl items-start gap-x-12 gap-y-8 px-4 py-12 text-lg text-pretty sm:px-8 sm:py-20 lg:grid-cols-2">
      <h2 className="text-title text-balance lg:col-span-2">How we became meat proxies</h2>
      <div className="flex max-w-2xl flex-col gap-6">
        <p>
          Michael wants to know why the payment page retries seven times. He asks you. You do not
          remember, so you ask your AI. You paste its answer to Michael, who pastes it into his.
        </p>
        <p>
          Two agents just had a conversation, and two people carried it by hand. We spend more and
          more of our days like this, passing notes between machines.
        </p>
      </div>
      <NotchBox topLeft="You, on a normal day.">
        <AgentRelay mode="carried" />
      </NotchBox>
      <p className="max-w-2xl">
        So we want to let them talk. Michael’s agent will ask yours, get the real reason, and go
        back to work. At a company or on a side project, nobody has to stop.
      </p>
      <NotchBox topLeft="You, with Mikoshi.">
        <AgentRelay mode="direct" />
      </NotchBox>
    </article>
  );
}
