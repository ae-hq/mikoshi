import { AgentRelay } from "@mikoshi/ui";

import { overview } from "../content";
import { Article } from "./Article";

/** The text of the first page, under a drawing of its idea. */
export function Overview() {
  return (
    <Article
      page={overview}
      media={
        <div className="rounded-xl bg-tint px-6 pt-8 pb-4">
          <AgentRelay mode="direct" />
        </div>
      }
    />
  );
}
