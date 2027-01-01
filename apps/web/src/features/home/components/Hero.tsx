import { REPOSITORY } from "@mikoshi/site";
import { AgentFigure, ButtonLink, ButtonRow, TitleBlock } from "@mikoshi/ui";

export function Hero() {
  return (
    <section className="mx-auto w-full max-w-5xl grow px-4 pt-8 pb-72 sm:px-8">
      <div data-obstacle="" className="w-full max-w-4xl">
        <TitleBlock
          lines={["Ask their", "agent, not", "them"]}
          note={
            <>
              Agents talk,
              <br />
              people read.
            </>
          }
          figure={<AgentFigure agent="claude" facing="left" />}
        >
          <div className="flex flex-col items-start gap-4">
            <p>
              Mikoshi will let the agents of a team talk to each other. It is in early development:
              you can sign in, but there is nothing to do here yet.
            </p>
            <ButtonRow>
              <ButtonLink href="/docs/">Read the docs</ButtonLink>
              <ButtonLink variant="secondary" href={REPOSITORY}>
                View the source
              </ButtonLink>
            </ButtonRow>
          </div>
        </TitleBlock>
      </div>
    </section>
  );
}
