import type { ToolCall } from "~/api/types";
import { DiffText } from "~/features/chat/diff-text";
import { StructuredValue } from "~/features/chat/structured-value";
import { toolCallHasDetails, toolCallInputDetail } from "~/features/chat/tool-call-detail";
import { monoClassName } from "~/features/chat/work-log-classes";
import { WorkLogDetails } from "~/features/chat/work-log-details";
import { cn } from "~/lib/utils";
import { openDiffAtPath } from "~/state/diff-panel-store";

export function ToolCallDetails({
  sessionId,
  toolCall,
}: {
  sessionId: string;
  toolCall: ToolCall;
}) {
  if (!toolCallHasDetails(toolCall)) return null;
  const input = toolCallInputDetail(toolCall);
  const showLocations = toolCall.diffs.length === 0 && toolCall.locations.length > 0;
  return (
    <WorkLogDetails kind={toolCall.diffs.length > 0 ? "compact-panel" : "panel"}>
      <div className="space-y-2 text-xs">
        {showLocations ? (
          <ul className={cn("space-y-1 text-foreground", monoClassName)}>
            {toolCall.locations.map((location) => (
              <li key={location}>{location}</li>
            ))}
          </ul>
        ) : null}
        {input ? <StructuredValue value={input} /> : null}
        {toolCall.diffs.map((diff) => (
          <DiffText
            key={diff.path}
            diff={diff}
            onOpenDiff={() => openDiffAtPath(sessionId, diff.path)}
          />
        ))}
        <StructuredValue value={toolCall.output} />
      </div>
    </WorkLogDetails>
  );
}
