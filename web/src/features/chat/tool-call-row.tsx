import type { Item } from "~/api/types";
import { Spinner } from "~/components/ui/spinner";
import { ToolCallDetails } from "~/features/chat/tool-call-details";
import { toolCallHasDetails } from "~/features/chat/tool-call-detail";
import { toolCallFailed, toolCallLabel } from "~/features/chat/tool-call-status";
import { useSessionFolder } from "~/features/chat/use-session-folder";
import { useDisclosure } from "~/features/chat/use-disclosure";
import { WorkEntryChevron } from "~/features/chat/work-entry-chevron";
import { workEntryIconName } from "~/features/chat/work-entry-icon-name";
import { WorkEntryIconView } from "~/features/chat/work-entry-icon-view";
import { WorkLogRow } from "~/features/chat/work-log-row";
import { RunInTerminalButton } from "~/features/terminal/run-in-terminal-button";
import { runnableCommand } from "~/features/terminal/runnable-command";
import { observeVisibleAnimation } from "~/lib/visible-animation";
import { cn } from "~/lib/utils";

export function ToolCallRow({ entry, active }: { entry: Item; active: boolean }) {
  const toolCall = entry.toolCall;
  const label = toolCallLabel(toolCall);
  const failed = toolCallFailed(toolCall);
  const canExpand = toolCall !== undefined && toolCallHasDetails(toolCall);
  const accessibleLabel = failed ? `${label}, tool call failed` : label;
  const disclosure = useDisclosure(canExpand, accessibleLabel);
  const wrapLabel = disclosure.expanded;
  const hasTerminal = useSessionFolder(entry.sessionId).length > 0;
  const command = hasTerminal ? runnableCommand(toolCall) : null;

  return (
    <WorkLogRow
      data-work-entry-id={entry.id}
      onClick={disclosure.toggle}
      toggle={disclosure.toggleProps}
      wrapLabel={wrapLabel}
      icon={<WorkEntryIconView name={workEntryIconName(entry)} failed={failed} />}
      label={
        <div className="min-w-0 flex-1 overflow-hidden">
          <p className="flex w-full min-w-0 items-baseline gap-1.5 text-sm leading-relaxed">
            <span
              ref={active ? observeVisibleAnimation : undefined}
              className={cn(
                "min-w-0 flex-1 text-secondary-label",
                wrapLabel ? "whitespace-pre-wrap wrap-anywhere select-text!" : "truncate",
                active && "live-tool-shine",
              )}
            >
              {label}
            </span>
          </p>
        </div>
      }
      trailing={
        <>
          {active ? <Spinner size="xs" className="shrink-0 text-icon-muted" /> : null}
          {command ? <RunInTerminalButton sessionId={entry.sessionId} command={command} /> : null}
          {canExpand ? (
            <WorkEntryChevron expanded={disclosure.expanded} wrapLabel={wrapLabel} />
          ) : null}
        </>
      }
    >
      {disclosure.expanded && toolCall ? (
        <ToolCallDetails sessionId={entry.sessionId} toolCall={toolCall} />
      ) : null}
    </WorkLogRow>
  );
}
