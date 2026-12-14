import { useMemo } from "react";

import type { Item } from "~/api/types";
import { MessageFilePaths } from "~/features/chat/message-file-paths";
import { MessageSpeaker } from "~/features/chat/message-speaker";
import { RoutineLabel } from "~/features/chat/routine-label";
import { ChatMarkdown } from "~/features/markdown/chat-markdown";
import { PageCard } from "~/features/pages/page-card";
import { splitPageDirectives } from "~/features/pages/page-directives";
import { useBot } from "~/state/bots-store";

export function AssistantMessageRow({
  item,
  streaming,
  pageVersion,
}: {
  item: Item;
  streaming: boolean;
  pageVersion: string;
}) {
  const parts = useMemo(() => splitPageDirectives(item.text), [item.text]);
  const speaker = useBot(item.botId ?? "");
  const pageSessionId = speaker?.sessionId ?? item.sessionId;

  return (
    <div className="relative flex min-w-0 flex-col gap-3 px-1 py-0.5">
      <h3 className="sr-only select-none">Assistant</h3>
      {item.botId ? <MessageSpeaker botId={item.botId} /> : null}
      {item.routine ? <RoutineLabel name={item.routine} /> : null}
      {parts.map((part) =>
        part.kind === "markdown" ? (
          <div
            key={`markdown:${part.line}`}
            dir="auto"
            className="chat-markdown w-full min-w-0 text-sm leading-relaxed text-foreground/[calc(90%+var(--appearance-contrast-boost)/10)] [overflow-wrap:anywhere] [word-break:break-word]"
            data-streaming={streaming ? "" : undefined}
          >
            <ChatMarkdown text={part.text} />
          </div>
        ) : (
          <PageCard
            key={`page:${part.line}`}
            sessionId={pageSessionId}
            page={part.page}
            version={pageVersion}
          />
        ),
      )}
      {item.files && item.files.length > 0 ? <MessageFilePaths paths={item.files} /> : null}
    </div>
  );
}
