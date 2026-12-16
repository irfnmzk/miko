import { BotMissingState } from "~/features/bots/bot-missing-state";
import { ThreadChat } from "~/features/threads/thread-chat";
import { useBotThreads } from "~/features/threads/use-bot-threads";
import { useBot, useBotsStore } from "~/state/bots-store";

export function ThreadChatView({ botId, threadId }: { botId: string; threadId: string }) {
  const bot = useBot(botId);
  const botsLoaded = useBotsStore((state) => state.botsLoaded);
  const thread = useBotThreads(botId).find((each) => each.id === threadId) ?? null;
  if (bot !== null && thread !== null) return <ThreadChat bot={bot} thread={thread} />;
  return <BotMissingState loading={!botsLoaded || (bot !== null && thread === null)} />;
}
