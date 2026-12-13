import type { Item } from "~/api/types";
import { Spinner } from "~/components/ui/spinner";
import { workEntryLabel } from "~/features/chat/tool-call-status";
import { workEntryIconName } from "~/features/chat/work-entry-icon-name";
import { WorkEntryIconView } from "~/features/chat/work-entry-icon-view";
import { WorkLogRow } from "~/features/chat/work-log-row";
import { observeVisibleAnimation } from "~/lib/visible-animation";

export function LiveWorkRow({
  entry,
  expanded,
  onToggle,
}: {
  entry: Item;
  expanded: boolean;
  onToggle: () => void;
}) {
  return (
    <button
      type="button"
      className="group/live-work flex min-h-6 w-full max-w-full cursor-pointer items-center rounded-md text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring/70"
      aria-expanded={expanded}
      onClick={onToggle}
    >
      <div
        ref={observeVisibleAnimation}
        className="relative min-h-6 w-fit max-w-full min-w-0 overflow-hidden rounded-md text-sm leading-relaxed"
      >
        <WorkLogRow
          icon={<WorkEntryIconView name={workEntryIconName(entry)} />}
          label={
            <span className="live-tool-shine block truncate">{workEntryLabel(entry, true)}</span>
          }
          trailing={<Spinner size="xs" className="shrink-0 text-icon-muted" />}
        />
      </div>
    </button>
  );
}
