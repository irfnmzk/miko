import { useParams } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { botIsUnread } from "~/features/bots/bot-unread";
import {
  allTags,
  buildChatList,
  chatEntries,
  isFiltering,
  tagsInUse,
} from "~/features/chats/chat-list";
import { groupIsBusy, membersOf } from "~/features/groups/group-members";
import { groupPreview } from "~/features/groups/group-preview";
import { rememberNewBots, useBotSeenStore } from "~/state/bot-seen-store";
import { useBotsStore } from "~/state/bots-store";
import { useGroupsStore } from "~/state/groups-store";
import { useSectionsStore } from "~/state/sections-store";
import { useSidebarSectionsStore } from "~/state/sidebar-sections-store";

export function useSidebarChats() {
  const bots = useBotsStore((state) => state.bots);
  const botsLoaded = useBotsStore((state) => state.botsLoaded);
  const groups = useGroupsStore((state) => state.groups);
  const sections = useSectionsStore((state) => state.sections);
  const collapsed = useSidebarSectionsStore((state) => state.collapsed);
  const seen = useBotSeenStore((state) => state.seen);
  const params = useParams({ strict: false });
  const activeBotId = params.botId ?? null;
  const activeGroupId = params.groupId ?? null;
  const [query, setQuery] = useState("");
  const [tag, setTag] = useState(allTags);
  const filter = { query, tag };

  useEffect(() => {
    if (botsLoaded) rememberNewBots(bots);
  }, [bots, botsLoaded]);

  return {
    list: buildChatList(chatEntries(bots, groups), sections, bots, filter),
    tags: tagsInUse(bots),
    loaded: botsLoaded,
    filtering: isFiltering(filter),
    hiddenCount: bots.filter((bot) => bot.hidden).length,
    query,
    setQuery,
    tag,
    setTag,
    isOpen: (sectionId: string) => isFiltering(filter) || !collapsed.includes(sectionId),
    isBotActive: (botId: string) => botId === activeBotId,
    isBotUnread: (botId: string) => {
      const bot = bots.find((candidate) => candidate.id === botId);
      return bot !== undefined && botIsUnread(bot, seen, activeBotId);
    },
    groupRow: (groupId: string) => {
      const group = groups.find((candidate) => candidate.id === groupId);
      if (group === undefined) return null;
      return {
        group,
        members: membersOf(group, bots),
        busy: groupIsBusy(group, bots),
        preview: groupPreview(group, bots),
        isActive: group.id === activeGroupId,
      };
    },
  };
}

export type SidebarChats = ReturnType<typeof useSidebarChats>;
