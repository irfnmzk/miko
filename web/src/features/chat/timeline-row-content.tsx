import { AssistantMessageRow } from "~/features/chat/assistant-message-row";
import { TakeoverCard } from "~/features/computer/takeover-card";
import { CardItem } from "~/features/cards/card-item";
import { BotMessageRow } from "~/features/chat/bot-message-row";
import { HandoffRow } from "~/features/chat/handoff-row";
import { NoticeRow } from "~/features/chat/notice-row";
import { OriginRow } from "~/features/chat/origin-row";
import { PlanRow } from "~/features/chat/plan-row";
import { ReplyingRow } from "~/features/chat/replying-row";
import type { TimelineRow } from "~/features/chat/timeline-rows";
import { TurnErrorRow } from "~/features/chat/turn-error-row";
import { TurnFoldRow } from "~/features/chat/turn-fold-row";
import { ThreadEventRow } from "~/features/chat/thread-event-row";
import { TimeRow } from "~/features/chat/time-row";
import { UserMessageRow } from "~/features/chat/user-message-row";
import { WorkGroupRow } from "~/features/chat/work-group-row";
import { WorkingRow } from "~/features/chat/working-row";
import type { PageView } from "~/features/pages/collect-pages";

export function TimelineRowContent({
  row,
  pages,
  onToggle,
}: {
  row: TimelineRow;
  pages: PageView;
  onToggle: (id: string) => void;
}) {
  switch (row.kind) {
    case "user":
      return (
        <UserMessageRow
          sessionId={row.item.sessionId}
          memberId={row.item.memberId}
          text={row.item.text}
          attachments={row.item.attachments ?? []}
          steered={row.item.steered === true}
          sentAt={row.item.createdAt}
        />
      );
    case "turn-fold":
      return (
        <TurnFoldRow
          durationMs={row.durationMs}
          expanded={row.expanded}
          onToggle={() => onToggle(row.id)}
        />
      );
    case "working":
      return <WorkingRow startedAt={row.startedAt} />;
    case "replying":
      return <ReplyingRow activity={row.activity} step={row.step} place={row.place} />;
    case "assistant":
      return <AssistantMessageRow item={row.item} taskLines={row.taskLines} pages={pages} />;
    case "work":
      return <WorkGroupRow row={row} onToggle={() => onToggle(row.id)} />;
    case "plan":
      return <PlanRow plan={row.item.plan ?? []} />;
    case "notice":
      return <NoticeRow text={row.item.text} />;
    case "takeover":
      return <TakeoverCard item={row.item} />;
    case "origin":
      return <OriginRow item={row.item} />;
    case "handoff":
      return <HandoffRow item={row.item} />;
    case "bot-message":
      return <BotMessageRow item={row.item} />;
    case "card":
      return <CardItem card={row.item} />;
    case "time":
      return <TimeRow date={row.date} />;
    case "thread":
      return row.item.thread ? <ThreadEventRow item={row.item} thread={row.item.thread} /> : null;
  }
  return <TurnErrorRow error={row.error} />;
}
