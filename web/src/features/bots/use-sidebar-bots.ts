import { useParams } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { hiddenBots, sidebarBots } from "~/features/bots/bot-sidebar-list";
import { botIsUnread } from "~/features/bots/bot-unread";
import { useOwnBots } from "~/features/members/use-own-bots";
import { rememberNewBots, useBotSeenStore } from "~/state/bot-seen-store";
import { useBotsStore } from "~/state/bots-store";

export function useActiveBotId(): string | null {
  const params = useParams({ strict: false });
  return params.botId ?? null;
}

export function useSidebarBots() {
  const bots = useOwnBots();
  const botsLoaded = useBotsStore((state) => state.botsLoaded);
  const seen = useBotSeenStore((state) => state.seen);
  const activeBotId = useActiveBotId();
  const [query, setQuery] = useState("");

  useEffect(() => {
    if (botsLoaded) rememberNewBots(bots);
  }, [bots, botsLoaded]);

  return {
    visible: sidebarBots(bots, query),
    hidden: hiddenBots(bots, query),
    hiddenCount: bots.filter((bot) => bot.hidden).length,
    botsLoaded,
    activeBotId,
    isUnread: (botId: string) => {
      const bot = bots.find((candidate) => candidate.id === botId);
      return bot !== undefined && botIsUnread(bot, seen, activeBotId);
    },
    query,
    setQuery,
  };
}
