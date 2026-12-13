import { LiveWorkRow } from "~/features/chat/live-work-row";
import type { WorkTimelineRow } from "~/features/chat/timeline-rows";
import { WorkEntryRow } from "~/features/chat/work-entry-row";
import { WorkGroupEntries } from "~/features/chat/work-group-entries";
import { WorkGroupHeader } from "~/features/chat/work-group-header";
import { summarizeWork } from "~/features/chat/work-summary";

export function WorkGroupRow({ row, onToggle }: { row: WorkTimelineRow; onToggle: () => void }) {
  const liveEntry = row.entries.findLast((entry) => row.activeEntryIds.includes(entry.id));
  const singleEntry = row.entries.length === 1 ? row.entries[0] : undefined;

  if (liveEntry === undefined && singleEntry !== undefined) {
    return <WorkEntryRow entry={singleEntry} active={false} />;
  }

  return (
    <div>
      {liveEntry ? (
        <LiveWorkRow entry={liveEntry} expanded={row.expanded} onToggle={onToggle} />
      ) : (
        <WorkGroupHeader
          summary={summarizeWork(row.entries)}
          expanded={row.expanded}
          onToggle={onToggle}
        />
      )}
      {row.expanded ? (
        <WorkGroupEntries entries={row.entries} activeEntryIds={row.activeEntryIds} />
      ) : null}
    </div>
  );
}
