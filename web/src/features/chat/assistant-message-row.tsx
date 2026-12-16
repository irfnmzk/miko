import { useMemo } from "react";

import type { Item } from "~/api/types";
import { botBubbleClassName, botBubbleTextClassName } from "~/features/chat/bot-bubble-classes";
import { BotMessageFiles } from "~/features/chat/bot-message-files";
import { hasMessageFiles } from "~/features/chat/message-file-kind";
import { MessageSpeaker } from "~/features/chat/message-speaker";
import { RoutineLabel } from "~/features/chat/routine-label";
import { WatcherLabel } from "~/features/chat/watcher-label";
import { ChatMarkdown } from "~/features/markdown/chat-markdown";
import { isShownAgainLater, type PageView } from "~/features/pages/collect-pages";
import { PageCard } from "~/features/pages/page-card";
import { splitPageDirectives } from "~/features/pages/page-directives";
import { cn } from "~/lib/utils";
import { useMentionTargets } from "~/features/groups/use-mention-targets";
import { useBot } from "~/state/bots-store";

export function AssistantMessageRow({
  item,
  streaming,
  pages,
}: {
  item: Item;
  streaming: boolean;
  pages: PageView;
}) {
  const parts = useMemo(() => splitPageDirectives(item.text), [item.text]);
  const speaker = useBot(item.botId ?? "");
  const pageSessionId = speaker?.sessionId ?? item.sessionId;
  const mentionTargets = useMentionTargets(item.sessionId);

  return (
    <div className="relative flex min-w-0 flex-col items-start gap-1">
      <h3 className="sr-only select-none">Assistant</h3>
      {item.botId ? <MessageSpeaker botId={item.botId} /> : null}
      {item.routine ? <RoutineLabel name={item.routine} /> : null}
      {item.watcher ? <WatcherLabel name={item.watcher} /> : null}
      {parts.map((part) =>
        part.kind === "markdown" ? (
          <div
            key={`markdown:${part.line}`}
            className={botBubbleClassName}
            data-assistant-message-bubble=""
          >
            <div
              dir="auto"
              className={cn("chat-markdown", botBubbleTextClassName)}
              data-streaming={streaming ? "" : undefined}
            >
              <ChatMarkdown text={part.text} mentions={mentionTargets} />
            </div>
          </div>
        ) : (
          <div key={`page:${part.line}`} className="w-full min-w-0">
            <PageCard
              sessionId={pageSessionId}
              page={part.page}
              version={pages.version}
              collapsed={isShownAgainLater(pages, part.page.file, item.id)}
            />
          </div>
        ),
      )}
      {hasMessageFiles(item) ? <BotMessageFiles item={item} /> : null}
    </div>
  );
}
