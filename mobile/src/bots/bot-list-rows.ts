import type { Bot } from "~/api/types";
import {
  buildChatList,
  type ChatEntry,
  chatEntries,
  type ChatList,
  needsOtherHeading,
} from "~/features/chats/chat-list";
import { otherGroupId, pinnedGroupId, sectionGroupId } from "~/features/chats/chat-order";

import type { LiveWorkspace } from "@/live/live-store";
import type { Workspace } from "@/workspaces/workspaces-store";

interface RowPlace {
  key: string;
  server: string;
  groupId: string | null;
}

export type BotListRow = RowPlace &
  (
    | { kind: "workspace"; name: string; status: string }
    | { kind: "heading"; label: string }
    | { kind: "empty" }
    | { kind: "bot"; bot: Bot }
  );

interface BotGroup {
  key: string;
  groupId: string | null;
  label: string;
  bots: readonly Bot[];
  shownEmpty: boolean;
}

const noFilter = { query: "", tag: "" };

export function workspaceStatus(live: LiveWorkspace | undefined): string {
  if (live === undefined) return "Connecting…";
  if (live.error) return live.error;
  return live.connected ? "" : "Reconnecting…";
}

export function ownChatList(live: LiveWorkspace): ChatList {
  const own = live.bots.filter((bot) => bot.ownerId === live.myId);
  return buildChatList(chatEntries(own), live.sections, own, noFilter);
}

function botRows(server: string, groupId: string | null, bots: readonly Bot[]): BotListRow[] {
  return bots.map((bot) => ({ kind: "bot", key: `${server}-${bot.id}`, server, groupId, bot }));
}

function groupRows(server: string, group: BotGroup): BotListRow[] {
  const { groupId, label } = group;
  if (group.bots.length === 0 && !group.shownEmpty) return [];
  const key = `${server}-${group.key}`;
  const heading: BotListRow = { kind: "heading", key, server, groupId, label };
  if (group.bots.length > 0) return [heading, ...botRows(server, groupId, group.bots)];
  return [heading, { kind: "empty", key: `${key}-empty`, server, groupId }];
}

function entryBots(entries: readonly ChatEntry[]): Bot[] {
  return entries.map((entry) => entry.bot);
}

function sharedBots(live: LiveWorkspace): Bot[] {
  return live.bots
    .filter((bot) => bot.ownerId !== live.myId && !bot.hidden)
    .toSorted((left, right) => Date.parse(right.createdAt) - Date.parse(left.createdAt));
}

function ownRows(server: string, list: ChatList, dragging: boolean): BotListRow[] {
  const pinned: BotGroup = {
    key: "pinned",
    groupId: pinnedGroupId,
    label: "Pinned",
    bots: entryBots(list.pinned),
    shownEmpty: false,
  };
  const sections = list.sections.map((part): BotGroup => ({
    key: `section-${part.section.id}`,
    groupId: sectionGroupId(part.section.id),
    label: part.section.name,
    bots: entryBots(part.entries),
    shownEmpty: true,
  }));
  const headed = [pinned, ...sections].flatMap((group) => groupRows(server, group));
  const other = entryBots(list.other);
  if (!needsOtherHeading(list)) return [...headed, ...botRows(server, otherGroupId, other)];
  const otherGroup: BotGroup = {
    key: "other",
    groupId: otherGroupId,
    label: "Other",
    bots: other,
    shownEmpty: dragging,
  };
  return [...headed, ...groupRows(server, otherGroup)];
}

function workspaceBotRows(server: string, live: LiveWorkspace, dragging: boolean): BotListRow[] {
  const shared: BotGroup = {
    key: "shared",
    groupId: null,
    label: "Shared with you",
    bots: sharedBots(live),
    shownEmpty: false,
  };
  return [...ownRows(server, ownChatList(live), dragging), ...groupRows(server, shared)];
}

export function botListRows(
  workspaces: Workspace[],
  byServer: Record<string, LiveWorkspace>,
  draggingServer: string | null = null,
): BotListRow[] {
  return workspaces.flatMap(({ server, name }): BotListRow[] => {
    const live = byServer[server];
    const header: BotListRow = {
      kind: "workspace",
      key: `workspace-${server}`,
      server,
      groupId: null,
      name,
      status: workspaceStatus(live),
    };
    if (live === undefined) return [header];
    return [header, ...workspaceBotRows(server, live, server === draggingServer)];
  });
}
