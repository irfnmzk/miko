import type { TimelineRow } from "~/features/chat/timeline-rows";
import { View } from "react-native";
import Animated, { FadeIn } from "react-native-reanimated";

import { AssistantRow } from "@/chat/assistant-row";
import type { ChatRow, FoldGroupRow } from "@/chat/chat-rows";
import { CardRow } from "@/chat/card-row";
import {
  ErrorRow,
  FoldRow,
  NoticeRow,
  PlanRow,
  TextBubbleRow,
  TimeRow,
  WorkingForRow,
  WorkingRow,
} from "@/chat/small-rows";
import { TakeoverRow } from "@/chat/takeover-row";
import { ThreadEventRow } from "@/chat/thread-event-row";
import { UserRow } from "@/chat/user-row";
import { WorkRow } from "@/chat/work-row";

function FoldGroup(props: { row: FoldGroupRow; botName: string; onToggle: (id: string) => void }) {
  const { row } = props;
  return (
    <View className="gap-3">
      <FoldRow durationMs={row.fold.durationMs} expanded onToggle={() => props.onToggle(row.id)} />
      <Animated.View entering={FadeIn.duration(140)}>
        <View className="gap-3">
          {row.rows.map((inner) => (
            <TimelineRowView
              key={inner.id}
              row={inner}
              botName={props.botName}
              onToggle={props.onToggle}
            />
          ))}
        </View>
      </Animated.View>
    </View>
  );
}

export function RowView(props: { row: ChatRow; botName: string; onToggle: (id: string) => void }) {
  if (props.row.kind === "fold-group") {
    return <FoldGroup row={props.row} botName={props.botName} onToggle={props.onToggle} />;
  }
  return <TimelineRowView row={props.row} botName={props.botName} onToggle={props.onToggle} />;
}

function TimelineRowView(props: {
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
      return <WorkingForRow startedAt={row.startedAt} />;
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
