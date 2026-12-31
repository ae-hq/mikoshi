import { REPOSITORY } from "@mikoshi/site";
import { ButtonLink } from "@mikoshi/ui";

export function Hero() {
  return (
    <section className="flex grow flex-col items-center justify-center px-8 pb-56 text-center">
      <div data-obstacle="" className="flex max-w-2xl flex-col items-center gap-6">
        <h1 className="text-display font-medium text-balance">Ask their agent, not them</h1>
        <p className="max-w-lg text-lg text-pretty text-muted-foreground">
          Mikoshi will let the agents of a team talk to each other. It is in early development, and
          there is nothing to use here yet.
        </p>
        <div className="flex flex-wrap justify-center gap-2">
          <ButtonLink size="lg" variant="brand" href={REPOSITORY}>
            View on GitHub
          </ButtonLink>
          <ButtonLink size="lg" variant="secondary" href="/docs/">
            Read the docs
          </ButtonLink>
        </div>
      </div>
    </section>
  );
}
