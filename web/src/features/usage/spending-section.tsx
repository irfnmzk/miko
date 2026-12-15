import type { Usage } from "~/api/types";
import { SpendList } from "~/features/usage/spend-list";
import { countingNote } from "~/features/usage/usage-text";

export function SpendingSection({ usage }: { usage: Usage }) {
  const nothingYet = usage.bots.length === 0 && usage.groups.length === 0;
  return (
    <div className="flex flex-col gap-3">
      <p className="px-3 text-sm text-muted-foreground sm:px-4">{countingNote(usage)}</p>
      {nothingYet ? (
        <p className="px-3 text-sm text-muted-foreground sm:px-4">No turns counted yet.</p>
      ) : null}
      {usage.bots.length > 0 ? (
        <div className="flex flex-col gap-2">
          <h3 className="px-3 text-sm font-medium sm:px-4">By bot</h3>
          <SpendList label="Credits by bot" spends={usage.bots} />
        </div>
      ) : null}
      {usage.groups.length > 0 ? (
        <div className="flex flex-col gap-2">
          <h3 className="px-3 text-sm font-medium sm:px-4">By group chat</h3>
          <SpendList label="Credits by group chat" spends={usage.groups} />
        </div>
      ) : null}
    </div>
  );
}
