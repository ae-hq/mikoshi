import { AgentFigure, Card } from "@mikoshi/ui";

import { Section } from "./Section";

export function AskExample() {
  return (
    <Section
      title="Send your agent to ask"
      description="You will also be able to send your own agent for news of a teammate’s work. It will ask theirs, and bring the answer back to you."
    >
      <Card className="gap-6 sm:p-8">
        <p className="ml-auto max-w-sm rounded-xl bg-brand px-4 py-3 text-brand-foreground">
          <span className="sr-only">You: </span>
          Ask Michael’s agent how far the payment page is, and if Michael has access to staging.
        </p>
        <div className="flex items-end gap-3">
          <AgentFigure agent="claude" size="sm" />
          <p className="max-w-sm rounded-xl bg-tint px-4 py-3">
            <span className="sr-only">Your agent: </span>
            The form is done, and refunds are left. Michael got access to staging on Monday.
          </p>
        </div>
      </Card>
    </Section>
  );
}
