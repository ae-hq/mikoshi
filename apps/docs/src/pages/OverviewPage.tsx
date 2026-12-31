import { Overview } from "../components/Overview";
import { PageColumns } from "../components/PageColumns";
import { PageGroup } from "../components/PageGroup";
import { groups } from "../content";

export function OverviewPage() {
  return (
    <PageColumns>
      <Overview />
      {groups.map((group) => (
        <PageGroup key={group.title} {...group} />
      ))}
    </PageColumns>
  );
}
