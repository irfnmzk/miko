import type { BotOrderRequest } from "~/api/types";
import type { ChatList } from "~/features/chats/chat-list";
import {
  type ChatGroup,
  chatGroups,
  otherGroupId,
  pinnedGroupId,
  sectionGroupId,
} from "~/features/chats/chat-order";

export interface GroupPlace {
  groupId: string;
  index: number;
}

export interface MoveAction {
  name: string;
  label: string;
}

const moveUp = "move-up";
const moveDown = "move-down";

function botIdsOf(group: ChatGroup): string[] {
  return group.entries.map((entry) => entry.bot.id);
}

function placeOf(list: ChatList, botId: string): GroupPlace | null {
  for (const group of chatGroups(list)) {
    const index = botIdsOf(group).indexOf(botId);
    if (index !== -1) return { groupId: group.id, index };
  }
  return null;
}

export function orderAtPlace(
  list: ChatList,
  botId: string,
  place: GroupPlace,
): BotOrderRequest | null {
  const current = placeOf(list, botId);
  const target = chatGroups(list).find((group) => group.id === place.groupId);
  if (current === null || target === undefined) return null;
  if (current.groupId === place.groupId && current.index === place.index) return null;
  const botIds = botIdsOf(target).filter((id) => id !== botId);
  botIds.splice(place.index, 0, botId);
  return { pinned: target.pinned, sectionId: target.sectionId, botIds };
}

function groupLabels(list: ChatList): MoveAction[] {
  return [
    { name: pinnedGroupId, label: "Pinned" },
    ...list.sections.map(({ section }) => ({
      name: sectionGroupId(section.id),
      label: section.name,
    })),
    { name: otherGroupId, label: "Other" },
  ];
}

export function moveActions(list: ChatList, botId: string): MoveAction[] {
  const place = placeOf(list, botId);
  const group = chatGroups(list).find((candidate) => candidate.id === place?.groupId);
  if (place === null || group === undefined) return [];
  const steps: MoveAction[] = [];
  if (place.index > 0) steps.push({ name: moveUp, label: "Move up" });
  if (place.index < group.entries.length - 1) steps.push({ name: moveDown, label: "Move down" });
  const groups = groupLabels(list)
    .filter(({ name }) => name !== group.id)
    .map(({ name, label }) => ({ name, label: `Move to ${label}` }));
  return [...steps, ...groups];
}

export function orderAfterAction(
  list: ChatList,
  botId: string,
  action: string,
): BotOrderRequest | null {
  const place = placeOf(list, botId);
  if (place === null) return null;
  if (action === moveUp) return orderAtPlace(list, botId, { ...place, index: place.index - 1 });
  if (action === moveDown) return orderAtPlace(list, botId, { ...place, index: place.index + 1 });
  const target = chatGroups(list).find((group) => group.id === action);
  if (target === undefined) return null;
  return orderAtPlace(list, botId, { groupId: target.id, index: target.entries.length });
}
