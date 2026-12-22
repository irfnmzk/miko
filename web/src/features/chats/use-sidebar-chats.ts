import { useParams } from "@tanstack/react-router";
import { useEffect, useMemo, useState } from "react";

import { sidebarBots } from "~/features/bots/bot-sidebar-list";
import { botIsUnread } from "~/features/bots/bot-unread";
import {
  allTags,
  buildChatList,
  chatEntries,
  isFiltering,
  tagsInUse,
} from "~/features/chats/chat-list";
import { useOwnBots } from "~/features/members/use-own-bots";
import { rememberNewBots, useBotSeenStore } from "~/state/bot-seen-store";
import { useBotsStore } from "~/state/bots-store";
import { useMyId } from "~/state/me-store";
import { useSectionsStore } from "~/state/sections-store";
import { useSidebarSectionsStore } from "~/state/sidebar-sections-store";

export function useSidebarChats() {
  const bots = useBotsStore((state) => state.bots);
  const myId = useMyId();
  const ownBots = useOwnBots();
  const sharedBots = useMemo(
    () => bots.filter((bot) => bot.ownerId !== myId && bot.shared),
    [bots, myId],
  );
  const botsLoaded = useBotsStore((state) => state.botsLoaded);
  const sections = useSectionsStore((state) => state.sections);
  const collapsed = useSidebarSectionsStore((state) => state.collapsed);
  const seen = useBotSeenStore((state) => state.seen);
  const params = useParams({ strict: false });
  const activeBotId = params.botId ?? null;
  const inThread = params.threadId !== undefined;
  const [query, setQuery] = useState("");
  const [tag, setTag] = useState(allTags);
  const filter = { query, tag };

  useEffect(() => {
    if (botsLoaded) rememberNewBots(ownBots);
  }, [ownBots, botsLoaded]);

  return {
    list: buildChatList(chatEntries(ownBots), sections, bots, filter),
    shared: sidebarBots(sharedBots, query),
    tags: tagsInUse(ownBots),
    loaded: botsLoaded,
    activeBotId,
    filtering: isFiltering(filter),
    hiddenCount: ownBots.filter((bot) => bot.hidden).length,
    query,
    setQuery,
    tag,
    setTag,
    isOpen: (sectionId: string) => isFiltering(filter) || !collapsed.includes(sectionId),
    isBotActive: (botId: string) => botId === activeBotId && !inThread,
    isBotUnread: (botId: string) => {
      const bot = bots.find((candidate) => candidate.id === botId);
      return bot !== undefined && botIsUnread(bot, seen, activeBotId);
    },
  };
}

export type SidebarChats = ReturnType<typeof useSidebarChats>;
