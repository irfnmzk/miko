import type { ToolCall } from "~/api/types";
import { DiffText } from "~/features/chat/diff-text";
import { StructuredValue } from "~/features/chat/structured-value";
import { ToolCallFileLink } from "~/features/chat/tool-call-file-link";
import { useSessionFolder } from "~/features/chat/use-session-folder";
import { toolCallHasDetails, toolCallInputDetail } from "~/features/chat/tool-call-detail";
import { monoClassName } from "~/features/chat/work-log-classes";
import { WorkLogDetails } from "~/features/chat/work-log-details";
import { sessionRelativePath } from "~/features/diff/diff-file-path";
import { cn } from "~/lib/utils";
import { openDiffAtPath } from "~/state/diff-panel-store";
import { openFileInPanel } from "~/state/right-panel-store";

export function ToolCallDetails({
  sessionId,
  toolCall,
}: {
  sessionId: string;
  toolCall: ToolCall;
}) {
  const sessionFolder = useSessionFolder(sessionId);
  if (!toolCallHasDetails(toolCall)) return null;
  const hasPanels = sessionFolder.length > 0;
  const openFile = (relativePath: string) => openFileInPanel(sessionId, relativePath);
  const fileLink = (path: string) => (
    <ToolCallFileLink
      path={path}
      relativePath={hasPanels ? sessionRelativePath(path, sessionFolder) : null}
      onOpen={openFile}
    />
  );
  const input = toolCallInputDetail(toolCall);
  const showLocations = toolCall.diffs.length === 0 && toolCall.locations.length > 0;
  return (
    <WorkLogDetails kind={toolCall.diffs.length > 0 ? "compact-panel" : "panel"}>
      <div className="space-y-2 text-xs">
        {showLocations ? (
          <ul className={cn("space-y-1 text-foreground", monoClassName)}>
            {toolCall.locations.map((location) => (
              <li key={location}>{fileLink(location)}</li>
            ))}
          </ul>
        ) : null}
        {input ? <StructuredValue value={input} /> : null}
        {toolCall.diffs.map((diff) => (
          <DiffText
            key={diff.path}
            diff={diff}
            fileLink={fileLink(diff.path)}
            onOpenDiff={hasPanels ? () => openDiffAtPath(sessionId, diff.path) : undefined}
          />
        ))}
        <StructuredValue value={toolCall.output} />
      </div>
    </WorkLogDetails>
  );
}
