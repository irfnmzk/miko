import { useMemo } from "react";
import { View } from "react-native";

import type { Item } from "~/api/types";
import { splitPageDirectives } from "~/features/pages/page-directives";

import { MarkdownText } from "@/chat/markdown-text";
import { MessageFileList } from "@/chat/message-file-list";
import { TaskFooter } from "@/chat/task-footer";
import { useLive } from "@/live/use-live";
import { PageCard } from "@/pages/page-card";

function usePageSessionId(item: Item): string {
  const speakerSession = useLive(
    (live) => live.bots.find((bot) => bot.id === item.botId)?.sessionId,
  );
  return speakerSession ?? item.sessionId;
}

export function AssistantRow(props: { item: Item; taskLines?: Item[] }) {
  const parts = useMemo(() => splitPageDirectives(props.item.text), [props.item.text]);
  const pageSessionId = usePageSessionId(props.item);
  const hasFiles = (props.item.attachments?.length ?? 0) + (props.item.files?.length ?? 0) > 0;
  if (parts.length === 0 && !hasFiles && props.taskLines === undefined) return null;
  return (
    <View className="items-start gap-1">
      {parts.map((part) =>
        part.kind === "markdown" ? (
          <View
            key={`markdown:${part.line}`}
            className="max-w-[92%] rounded-2xl border border-border bg-bot-message-surface px-3.5 py-2"
          >
            <MarkdownText text={part.text} />
          </View>
        ) : (
          <PageCard
            key={`page:${part.line}`}
            sessionId={pageSessionId}
            page={part.page}
            version={props.item.updatedAt}
          />
        ),
      )}
      {hasFiles ? <MessageFileList item={props.item} align="start" /> : null}
      {props.taskLines?.map((line) =>
        line.thread ? <TaskFooter key={line.id} thread={line.thread} /> : null,
      )}
    </View>
  );
}
