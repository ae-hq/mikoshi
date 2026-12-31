import { AgentFigure, ButtonLink, EmptyState } from "@mikoshi/ui";

import { linkTo } from "../content";

export function NotFound() {
  return (
    <EmptyState
      size="lg"
      titleAs="h1"
      title="No agent here"
      description="This page does not exist, or not in this version of the docs."
      media={<AgentFigure agent="codex" motion="run" size="lg" />}
      action={<ButtonLink href={linkTo("")}>Back to the docs</ButtonLink>}
    />
  );
}
