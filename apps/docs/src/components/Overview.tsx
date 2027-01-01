import { AgentRelay, NotchBox } from "@mikoshi/ui";

import { overview } from "../content";
import { Article } from "./Article";

/** The text of the first page, under a drawing of its idea. */
export function Overview() {
  return (
    <Article
      page={overview}
      media={
        <NotchBox topLeft="Agents talk, people read.">
          <AgentRelay mode="direct" />
        </NotchBox>
      }
    />
  );
}
