import { useParams } from "@tanstack/react-router";
import { useEffect, useMemo, useState } from "react";

import { botIsUnread } from "~/features/bots/bot-unread";
import { sidebarBots } from "~/features/bots/bot-sidebar-list";
import {
  allTags,
  buildChatList,
  chatEntries,
  isFiltering,
  tagsInUse,
} from "~/features/chats/chat-list";
import { groupIsBusy, membersOf } from "~/features/groups/group-members";
import { groupPreview } from "~/features/groups/group-preview";
import { useOwnBots } from "~/features/members/use-own-bots";
import { rememberNewBots, useBotSeenStore } from "~/state/bot-seen-store";
import { useBotsStore } from "~/state/bots-store";
import { useGroupsStore } from "~/state/groups-store";
import { useMyId } from "~/state/me-store";
import { useMembersStore } from "~/state/members-store";
import { useSectionsStore } from "~/state/sections-store";
import { useSidebarSectionsStore } from "~/state/sidebar-sections-store";

export function useSidebarChats() {
  const bots = useBotsStore((state) => state.bots);
  const myId = useMyId();
  const members = useMembersStore((state) => state.members);
  const ownBots = useOwnBots();
  const sharedBots = useMemo(
    () => bots.filter((bot) => bot.ownerId !== myId && bot.shared),
    [bots, myId],
  );
  const botsLoaded = useBotsStore((state) => state.botsLoaded);
  const groups = useGroupsStore((state) => state.groups);
  const sections = useSectionsStore((state) => state.sections);
  const collapsed = useSidebarSectionsStore((state) => state.collapsed);
  const seen = useBotSeenStore((state) => state.seen);
  const params = useParams({ strict: false });
  const activeBotId = params.botId ?? null;
  const inThread = params.threadId !== undefined;
  const activeGroupId = params.groupId ?? null;
  const [query, setQuery] = useState("");
  const [tag, setTag] = useState(allTags);
  const filter = { query, tag };

  useEffect(() => {
    if (botsLoaded) rememberNewBots(ownBots);
  }, [ownBots, botsLoaded]);

  return {
    list: buildChatList(chatEntries(ownBots, groups), sections, bots, filter),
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
    groupRow: (groupId: string) => {
      const group = groups.find((candidate) => candidate.id === groupId);
      if (group === undefined) return null;
      return {
        group,
        members: membersOf(group, bots),
        busy: groupIsBusy(group, bots),
        preview: groupPreview(group, bots, { myId, members }),
        isActive: group.id === activeGroupId,
      };
    },
  };
}

export type SidebarChats = ReturnType<typeof useSidebarChats>;
