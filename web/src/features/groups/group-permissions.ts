import type { Bot, Group, Member } from "~/api/types";
import { hasValidParticipants, maximumGroupBots } from "~/features/groups/member-selection";
import { memberName } from "~/features/members/member-names";

export function isGroupMaker(group: Group, myId: string): boolean {
  return group.ownerId === myId;
}

export function canRemoveBot(group: Group, bot: Bot, myId: string): boolean {
  const allowed = bot.ownerId === myId || isGroupMaker(group, myId);
  return allowed && hasValidParticipants(group.botIds.length - 1, group.peopleIds.length);
}

export function canRemovePerson(group: Group, personId: string, myId: string): boolean {
  return isGroupMaker(group, myId) && personId !== myId;
}

export function canLeaveGroup(group: Group, myId: string): boolean {
  return !isGroupMaker(group, myId) && group.peopleIds.includes(myId);
}

export function hasRoomForBots(group: Group): boolean {
  return group.botIds.length < maximumGroupBots;
}

export function peopleWithout(group: Group, personId: string): string[] {
  return group.peopleIds.filter((id) => id !== personId);
}

export interface GroupPerson {
  id: string;
  name: string;
  you: boolean;
  maker: boolean;
}

export function groupPeople(group: Group, members: readonly Member[], myId: string): GroupPerson[] {
  return group.peopleIds.map((id) => ({
    id,
    name: memberName(members, id),
    you: id === myId,
    maker: id === group.ownerId,
  }));
}

export function personNote(person: GroupPerson): string {
  const notes: string[] = [];
  if (person.you) notes.push("You");
  if (person.maker) notes.push("Made the group");
  return notes.join(" · ");
}
