import { BotChat } from "~/features/bots/bot-chat";
import { BotMissingState } from "~/features/bots/bot-missing-state";
import { useBot, useBotsStore } from "~/state/bots-store";

export function BotChatView({ botId }: { botId: string }) {
  const bot = useBot(botId);
  const botsLoaded = useBotsStore((state) => state.botsLoaded);
  if (bot !== null) return <BotChat bot={bot} />;
  return <BotMissingState loading={!botsLoaded} />;
}
