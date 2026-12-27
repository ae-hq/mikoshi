import { ButtonLink, EmptyState, Orbs, Spotlight } from "@mikoshi/ui";

export function HomePage() {
  return (
    <Spotlight>
      <EmptyState
        titleAs="h1"
        size="lg"
        media={<Orbs size="lg" />}
        title="Mikoshi"
        description="Something users can see changed. There is nothing to use here yet."
        action={
          <>
            <ButtonLink href="https://github.com/madaagain/mikoshi">View on GitHub</ButtonLink>
            <ButtonLink variant="secondary" href="https://madaagain.github.io/mikoshi/next/">
              Read the docs
            </ButtonLink>
          </>
        }
      />
    </Spotlight>
  );
}
