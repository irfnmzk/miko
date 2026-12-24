import type { Bot, BotOrderRequest } from "~/api/types";
import type { ChatEntry, ChatList } from "~/features/chats/chat-list";

export const pinnedGroupId = "group:pinned";
export const otherGroupId = "group:other";

export interface ChatGroup {
  id: string;
  pinned: boolean;
  sectionId: string;
  entries: ChatEntry[];
}

export function sectionGroupId(sectionId: string): string {
  return `group:section:${sectionId}`;
}

export function chatGroups(list: ChatList): ChatGroup[] {
  return [
    { id: pinnedGroupId, pinned: true, sectionId: "", entries: list.pinned },
    ...list.sections.map((part) => ({
      id: sectionGroupId(part.section.id),
      pinned: false,
      sectionId: part.section.id,
      entries: part.entries,
    })),
    { id: otherGroupId, pinned: false, sectionId: "", entries: list.other },
  ];
}

function groupHolding(groups: readonly ChatGroup[], id: string): ChatGroup | undefined {
  return groups.find(
    (group) => group.id === id || group.entries.some((entry) => entry.bot.id === id),
  );
}

function entryIds(group: ChatGroup): string[] {
  return group.entries.map((entry) => entry.bot.id);
}

function insertIndex(ids: readonly string[], overId: string, after: boolean): number {
  const overIndex = ids.indexOf(overId);
  if (overIndex === -1) return ids.length;
  return after ? overIndex + 1 : overIndex;
}

function movesDown(group: ChatGroup, botId: string, overId: string): boolean {
  const ids = entryIds(group);
  const from = ids.indexOf(botId);
  return from !== -1 && from < ids.indexOf(overId);
}

export function orderAfterDrop(
  list: ChatList,
  botId: string,
  overId: string,
): BotOrderRequest | null {
  const groups = chatGroups(list);
  const target = groupHolding(groups, overId);
  if (target === undefined || botId === overId) return null;
  const ids = entryIds(target).filter((id) => id !== botId);
  ids.splice(insertIndex(ids, overId, movesDown(target, botId, overId)), 0, botId);
  return { pinned: target.pinned, sectionId: target.sectionId, botIds: ids };
}

function listWithEntries(list: ChatList, entriesOf: (groupId: string) => ChatEntry[]): ChatList {
  return {
    pinned: entriesOf(pinnedGroupId),
    sections: list.sections.map((part) => ({
      section: part.section,
      entries: entriesOf(sectionGroupId(part.section.id)),
    })),
    other: entriesOf(otherGroupId),
  };
}

export function listAfterMove(
  list: ChatList,
  botId: string,
  overId: string,
  belowOver: boolean,
): ChatList {
  const groups = chatGroups(list);
  const from = groupHolding(groups, botId);
  const to = groupHolding(groups, overId);
  const entry = from?.entries.find((candidate) => candidate.bot.id === botId);
  if (from === undefined || to === undefined || entry === undefined || from.id === to.id) {
    return list;
  }
  const targetEntries = [...to.entries];
  targetEntries.splice(insertIndex(entryIds(to), overId, belowOver), 0, entry);
  return listWithEntries(list, (groupId) => {
    if (groupId === from.id) return from.entries.filter((other) => other.bot.id !== botId);
    if (groupId === to.id) return targetEntries;
    return groups.find((group) => group.id === groupId)?.entries ?? [];
  });
}

export function botInList(list: ChatList, botId: string): Bot | null {
  const group = groupHolding(chatGroups(list), botId);
  return group?.entries.find((entry) => entry.bot.id === botId)?.bot ?? null;
}

function orderOfGroupHolding(list: ChatList, botId: string): BotOrderRequest | null {
  const group = groupHolding(chatGroups(list), botId);
  if (group === undefined) return null;
  return { pinned: group.pinned, sectionId: group.sectionId, botIds: entryIds(group) };
}

function sameOrder(first: BotOrderRequest, second: BotOrderRequest): boolean {
  return (
    first.pinned === second.pinned &&
    first.sectionId === second.sectionId &&
    first.botIds.join() === second.botIds.join()
  );
}

export function orderAfterDrag(
  before: ChatList,
  during: ChatList,
  botId: string,
  overId: string,
): BotOrderRequest | null {
  const holding = groupHolding(chatGroups(during), botId);
  const staysInPlace = overId === botId || overId === holding?.id;
  const order = staysInPlace
    ? orderOfGroupHolding(during, botId)
    : orderAfterDrop(during, botId, overId);
  const original = orderOfGroupHolding(before, botId);
  if (order === null || (original !== null && sameOrder(order, original))) return null;
  return order;
}

export function botsAfterOrder(bots: readonly Bot[], order: BotOrderRequest): Bot[] {
  return bots.map((bot) => {
    const position = order.botIds.indexOf(bot.id);
    if (position === -1) return bot;
    if (order.pinned) return { ...bot, position, pinned: true };
    return { ...bot, position, pinned: false, sectionId: order.sectionId };
  });
}
