import type { Usage } from "~/api/types";
import { SpendList } from "~/features/providers/spend-list";

export function SpendingSection({ usage }: { usage: Usage }) {
  const nothingYet =
    usage.bots.length === 0 && usage.groups.length === 0 && usage.people.length === 0;
  return (
    <div className="flex flex-col gap-3">
      {nothingYet ? <p className="text-sm text-muted-foreground">No turns counted yet.</p> : null}
      {usage.people.length > 0 ? (
        <div className="flex flex-col gap-2">
          <h3 className="text-sm font-medium">People</h3>
          <SpendList label="Credits by person" spends={usage.people} />
        </div>
      ) : null}
      {usage.bots.length > 0 ? (
        <div className="flex flex-col gap-2">
          <h3 className="text-sm font-medium">By bot</h3>
          <SpendList label="Credits by bot" spends={usage.bots} />
        </div>
      ) : null}
      {usage.groups.length > 0 ? (
        <div className="flex flex-col gap-2">
          <h3 className="text-sm font-medium">By group chat</h3>
          <SpendList label="Credits by group chat" spends={usage.groups} />
        </div>
      ) : null}
    </div>
  );
}
