import { useState } from "react";

import { describeError, updateGroup } from "~/api/client";
import type { Bot, Group, UpdateGroupRequest } from "~/api/types";
import {
  canLeaveGroup,
  canRemoveBot,
  canRemovePerson,
  groupPeople,
  hasRoomForBots,
  isGroupMaker,
  peopleWithout,
} from "~/features/groups/group-permissions";
import { type Recipient, botRecipient, personRecipient } from "~/features/groups/recipients";
import { otherMembers } from "~/features/members/member-names";
import { botOwnerLabel } from "~/features/members/own-bots";
import { useOwnBots } from "~/features/members/use-own-bots";
import { upsertGroup } from "~/state/groups-store";
import { useMyId } from "~/state/me-store";
import { useMembersStore } from "~/state/members-store";

export function useGroupMembership(group: Group) {
  const myId = useMyId();
  const ownBots = useOwnBots();
  const members = useMembersStore((state) => state.members);
  const [error, setError] = useState<string | null>(null);
  const maker = isGroupMaker(group, myId);
  const botCandidates = hasRoomForBots(group)
    ? ownBots.filter((bot) => !bot.hidden && !group.botIds.includes(bot.id))
    : [];
  const peopleCandidates = maker
    ? otherMembers(members, myId).filter((member) => !group.peopleIds.includes(member.id))
    : [];
  const candidates: Recipient[] = [
    ...botCandidates.map(botRecipient),
    ...peopleCandidates.map(personRecipient),
  ];

  async function save(request: UpdateGroupRequest) {
    setError(null);
    try {
      upsertGroup(await updateGroup(group.id, request));
    } catch (cause) {
      setError(describeError(cause, "Could not change the members."));
    }
  }

  function add(recipient: Recipient) {
    if (recipient.kind === "bot") void save({ botIds: [...group.botIds, recipient.id] });
    else void save({ peopleIds: [...group.peopleIds, recipient.id] });
  }

  return {
    people: groupPeople(group, members, myId),
    candidates,
    canAddPeople: peopleCandidates.length > 0,
    error,
    canAdd: candidates.length > 0,
    canLeave: canLeaveGroup(group, myId),
    ownerLabel: (bot: Bot) => botOwnerLabel(bot, members, myId),
    canRemoveBot: (bot: Bot) => canRemoveBot(group, bot, myId),
    canRemovePerson: (personId: string) => canRemovePerson(group, personId, myId),
    add,
    removeBot: (botId: string) => void save({ botIds: group.botIds.filter((id) => id !== botId) }),
    removePerson: (personId: string) => void save({ peopleIds: peopleWithout(group, personId) }),
  };
}
