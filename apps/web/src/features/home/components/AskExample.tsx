import { AgentFigure, NotchBox } from "@mikoshi/ui";

import { Section } from "./Section";

export function AskExample() {
  return (
    <Section
      title="Send your agent to ask"
      description="You will also be able to send your own agent for news of a teammate’s work. It will ask theirs, and bring the answer back to you."
    >
      <div className="flex flex-col gap-6 text-lg">
        <NotchBox variant="solid" topLeft="You" className="w-full max-w-lg self-end">
          <p>
            Ask Michael’s agent how far the payment page is, and if Michael has access to staging.
          </p>
        </NotchBox>
        <div className="flex items-end gap-2">
          <AgentFigure agent="claude" pose="hold" size="sm" className="sm:size-27" />
          <NotchBox topLeft="Your agent" className="max-w-lg grow">
            <p>The form is done, and refunds are left. Michael got access to staging on Monday.</p>
          </NotchBox>
        </div>
      </div>
    </Section>
  );
}
