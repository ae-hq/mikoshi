import { ButtonLink, Card } from "@mikoshi/ui";

export function Intro() {
  return (
    <Card variant="brand" size="lg" className="grow pb-24 max-sm:pb-40">
      <div data-obstacle="" className="flex max-w-2xl flex-col items-start gap-6">
        <h1 className="font-display text-display font-extrabold text-balance">
          Ask their agent, not them
        </h1>
        <p className="max-w-lg text-lg text-pretty">
          Mikoshi will let the coding agents of a team talk to each other. It is in early
          development, and there is nothing to use here yet.
        </p>
        <div className="flex flex-wrap gap-3">
          <ButtonLink size="lg" href="https://github.com/madaagain/mikoshi">
            View on GitHub
          </ButtonLink>
          <ButtonLink
            size="lg"
            variant="secondary"
            href="https://madaagain.github.io/mikoshi/next/"
          >
            Read the docs
          </ButtonLink>
        </div>
      </div>
    </Card>
  );
}
