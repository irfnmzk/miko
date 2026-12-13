import { useEffect } from "react";

import type { Bot } from "~/api/types";
import { botChatSession } from "~/features/bots/bot-chat-session";
import { useSessionChat } from "~/features/chat/use-session-chat";
import { markBotSeen } from "~/state/bot-seen-store";
import { useSessionsStore } from "~/state/sessions-store";

export function useBotChat(bot: Bot) {
  const chat = useSessionChat(bot.sessionId);
  const known = useSessionsStore((state) => state.botSessions[bot.sessionId]);

  useEffect(() => {
    markBotSeen(bot);
    return () => markBotSeen(bot);
  }, [bot]);

  return { ...chat, session: botChatSession(bot, known) };
}
