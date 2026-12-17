import { Navigate } from "@tanstack/react-router";

import { BotMissingState } from "~/features/bots/bot-missing-state";
import { ThreadChat } from "~/features/threads/thread-chat";
import { useSideBySideThreads } from "~/features/threads/use-side-by-side-threads";
import { useThreadTask } from "~/features/threads/use-thread-task";
import { useBot, useBotsStore } from "~/state/bots-store";

export function ThreadChatView({
  botId,
  threadId,
  fullPage,
}: {
  botId: string;
  threadId: string;
  fullPage: boolean;
}) {
  const bot = useBot(botId);
  const botsLoaded = useBotsStore((state) => state.botsLoaded);
  const found = useThreadTask(botId, threadId);
  const sideBySide = useSideBySideThreads();

  if (sideBySide && !fullPage) {
    return <Navigate to="/bots/$botId" params={{ botId }} search={{ thread: threadId }} replace />;
  }
  if (bot !== null && found.task !== null && found.thread !== null) {
    return <ThreadChat bot={bot} task={found.task} thread={found.thread} />;
  }
  return <BotMissingState loading={!botsLoaded || (bot !== null && !found.loaded)} />;
}
