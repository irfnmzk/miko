import type { TimelineRow } from "~/features/chat/timeline-rows";

import { AssistantRow } from "@/chat/assistant-row";
import { CardRow } from "@/chat/card-row";
import {
  ErrorRow,
  FoldRow,
  NoticeRow,
  PlanRow,
  TextBubbleRow,
  TimeRow,
  WorkingRow,
} from "@/chat/small-rows";
import { TakeoverRow } from "@/chat/takeover-row";
import { ThreadEventRow } from "@/chat/thread-event-row";
import { UserRow } from "@/chat/user-row";
import { WorkRow } from "@/chat/work-row";

export function RowView(props: {
  row: TimelineRow;
  botName: string;
  onToggle: (id: string) => void;
}) {
  const row = props.row;
  switch (row.kind) {
    case "user":
      return <UserRow item={row.item} />;
    case "assistant":
      return <AssistantRow item={row.item} taskLines={row.taskLines} />;
    case "work":
      return <WorkRow row={row} onToggle={() => props.onToggle(row.id)} />;
    case "turn-fold":
      return (
        <FoldRow
          durationMs={row.durationMs}
          expanded={row.expanded}
          onToggle={() => props.onToggle(row.id)}
        />
      );
    case "working":
      return <WorkingRow label="Working…" />;
    case "replying":
      return <WorkingRow label={[`${row.activity}…`, row.step].filter(Boolean).join(" · ")} />;
    case "plan":
      return <PlanRow plan={row.item.plan ?? []} />;
    case "notice":
      return <NoticeRow text={row.item.text} />;
    case "takeover":
      return <TakeoverRow item={row.item} botName={props.botName} />;
    case "card":
      return <CardRow item={row.item} />;
    case "thread":
      return row.item.thread ? <ThreadEventRow item={row.item} thread={row.item.thread} /> : null;
    case "handoff":
    case "bot-message":
      return <TextBubbleRow text={row.item.text} />;
    case "time":
      return <TimeRow date={row.date} />;
  }
  return <ErrorRow text={row.error} />;
}
