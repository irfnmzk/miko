import { AssistantMessageRow } from "~/features/chat/assistant-message-row";
import type { TimelineRow } from "~/features/chat/timeline-rows";
import { TurnErrorRow } from "~/features/chat/turn-error-row";
import { TurnFoldRow } from "~/features/chat/turn-fold-row";
import { UserMessageRow } from "~/features/chat/user-message-row";
import { WorkingRow } from "~/features/chat/working-row";

export function TimelineRowContent({ row }: { row: TimelineRow }) {
  switch (row.kind) {
    case "user":
      return <UserMessageRow text={row.message.text} />;
    case "turn-fold":
      return <TurnFoldRow durationMs={row.durationMs} />;
    case "assistant":
      return <AssistantMessageRow text={row.message.text} streaming={false} />;
    case "working":
      return <WorkingRow startedAt={row.startedAt} />;
    case "streaming":
      return <AssistantMessageRow text={row.text} streaming />;
  }
  return <TurnErrorRow error={row.error} />;
}
