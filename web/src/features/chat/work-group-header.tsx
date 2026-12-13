import { WorkEntryChevron } from "~/features/chat/work-entry-chevron";
import { WorkEntryIconView } from "~/features/chat/work-entry-icon-view";
import { WorkLogButton } from "~/features/chat/work-log-button";
import type { WorkSummary } from "~/features/chat/work-summary";

export function WorkGroupHeader({
  summary,
  expanded,
  onToggle,
}: {
  summary: WorkSummary;
  expanded: boolean;
  onToggle: () => void;
}) {
  return (
    <WorkLogButton
      aria-label={summary.hasFailure ? `${summary.summary}, tool call failed` : summary.summary}
      aria-expanded={expanded}
      onClick={onToggle}
      icon={<WorkEntryIconView name={summary.iconName} />}
      label={<span className="block truncate">{summary.summary}</span>}
      trailing={<WorkEntryChevron expanded={expanded} wrapLabel={false} />}
    />
  );
}
