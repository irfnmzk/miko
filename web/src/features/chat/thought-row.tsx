import type { Item } from "~/api/types";
import { thoughtPreview } from "~/features/chat/tool-call-status";
import { useDisclosure } from "~/features/chat/use-disclosure";
import { WorkEntryChevron } from "~/features/chat/work-entry-chevron";
import { WorkEntryIconView } from "~/features/chat/work-entry-icon-view";
import { WorkLogDetails } from "~/features/chat/work-log-details";
import { WorkLogRow } from "~/features/chat/work-log-row";
import { observeVisibleAnimation } from "~/lib/visible-animation";
import { cn } from "~/lib/utils";

export function ThoughtRow({ entry, active }: { entry: Item; active: boolean }) {
  const status = active ? "Thinking" : "Thought";
  const preview = thoughtPreview(entry.text);
  const canExpand = preview.length > 0;
  const disclosure = useDisclosure(canExpand, preview || status);
  const label = disclosure.expanded || !canExpand ? status : preview;

  return (
    <WorkLogRow
      data-work-entry-id={entry.id}
      onClick={disclosure.toggle}
      toggle={disclosure.toggleProps}
      icon={<WorkEntryIconView name="brain" />}
      label={
        <div className="min-w-0 flex-1 overflow-hidden">
          <p className="flex w-full min-w-0 items-baseline gap-1.5 text-sm leading-relaxed">
            <span
              ref={active ? observeVisibleAnimation : undefined}
              className={cn(
                "min-w-0 flex-1 truncate text-secondary-label",
                active && "live-tool-shine",
              )}
            >
              {label}
            </span>
          </p>
        </div>
      }
      trailing={
        canExpand ? <WorkEntryChevron expanded={disclosure.expanded} wrapLabel={false} /> : null
      }
    >
      {disclosure.expanded ? (
        <WorkLogDetails followLive={active}>
          <div className="chat-markdown w-full min-w-0 text-sm leading-relaxed whitespace-pre-wrap text-foreground [overflow-wrap:anywhere]">
            {entry.text}
          </div>
        </WorkLogDetails>
      ) : null}
    </WorkLogRow>
  );
}
