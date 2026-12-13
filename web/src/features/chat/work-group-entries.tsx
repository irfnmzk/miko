import type { Item } from "~/api/types";
import { WorkEntryRow } from "~/features/chat/work-entry-row";
import { WorkLogList } from "~/features/chat/work-log-list";

export function WorkGroupEntries({
  entries,
  activeEntryIds,
}: {
  entries: Item[];
  activeEntryIds: string[];
}) {
  return (
    <WorkLogList>
      <section aria-label="Tool calls">
        {entries.map((entry) => (
          <div key={entry.id} className="min-h-7">
            <WorkEntryRow entry={entry} active={activeEntryIds.includes(entry.id)} />
          </div>
        ))}
      </section>
    </WorkLogList>
  );
}
