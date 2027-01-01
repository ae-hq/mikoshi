import { REPOSITORY } from "@mikoshi/site";
import { ButtonLink, ButtonRow, CopyBlock } from "@mikoshi/ui";

import { Section } from "./Section";

const RUN_FROM_SOURCE = `git clone ${REPOSITORY}.git && cd mikoshi && make install && make dev`;

export function Setup() {
  return (
    <Section
      title="Run what exists today"
      description="There is no release to install yet. Until then, this command runs Mikoshi from its source code. The docs say what you need first."
    >
      <div className="flex flex-col gap-6">
        <CopyBlock
          text={RUN_FROM_SOURCE}
          copyLabel="Copy"
          copiedLabel="Copied"
          failedLabel="Could not copy"
        />
        <ButtonRow>
          <ButtonLink href="/docs/getting-started/">Read the docs</ButtonLink>
          <ButtonLink variant="secondary" href={REPOSITORY}>
            View the source
          </ButtonLink>
        </ButtonRow>
      </div>
    </Section>
  );
}
