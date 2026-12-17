import { Navigate } from "@tanstack/react-router";

import { BotChat } from "~/features/bots/bot-chat";
import { BotMissingState } from "~/features/bots/bot-missing-state";
import { TaskDraftView } from "~/features/tasks/task-draft-view";
import { useSideBySideThreads } from "~/features/threads/use-side-by-side-threads";
import { useBot, useBotsStore } from "~/state/bots-store";

export function BotChatView({
  botId,
  threadId,
  draft,
}: {
  botId: string;
  threadId: string | null;
  draft: string | null;
}) {
  const bot = useBot(botId);
  const botsLoaded = useBotsStore((state) => state.botsLoaded);
  const sideBySide = useSideBySideThreads();

  if (threadId !== null && !sideBySide) {
    return (
      <Navigate
        to="/bots/$botId/threads/$threadId"
        params={{ botId, threadId }}
        search={{ from: "main" }}
        replace
      />
    );
  }
  if (bot !== null && draft !== null && !sideBySide)
    return <TaskDraftView bot={bot} draft={draft} />;
  if (bot !== null) return <BotChat bot={bot} threadId={threadId} draft={draft} />;
  return <BotMissingState loading={!botsLoaded} />;
}
