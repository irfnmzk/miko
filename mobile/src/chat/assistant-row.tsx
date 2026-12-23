import { View } from "react-native";

import type { Item } from "~/api/types";

import { MarkdownText } from "@/chat/markdown-text";
import { TaskFooter } from "@/chat/task-footer";

export function AssistantRow(props: { item: Item; taskLines?: Item[] }) {
  const hasText = props.item.text.trim() !== "";
  if (!hasText && props.taskLines === undefined) return null;
  return (
    <View className="items-start gap-1">
      {hasText ? (
        <View className="max-w-[92%] rounded-2xl border border-border bg-bot-message-surface px-3.5 py-2">
          <MarkdownText text={props.item.text} />
        </View>
      ) : null}
      {props.taskLines?.map((line) =>
        line.thread ? <TaskFooter key={line.id} thread={line.thread} /> : null,
      )}
    </View>
  );
}
