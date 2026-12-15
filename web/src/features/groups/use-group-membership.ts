import { useState } from "react";

import { describeError, updateGroup } from "~/api/client";
import type { Bot, Group } from "~/api/types";
import { maximumGroupMembers, minimumGroupMembers } from "~/features/groups/member-selection";
import { useBotsStore } from "~/state/bots-store";
import { upsertGroup } from "~/state/groups-store";

export function useGroupMembership(group: Group) {
  const bots = useBotsStore((state) => state.bots);
  const [error, setError] = useState<string | null>(null);
  const candidates: Bot[] = bots.filter((bot) => !bot.hidden && !group.botIds.includes(bot.id));

  async function save(botIds: string[]) {
    setError(null);
    try {
      upsertGroup(await updateGroup(group.id, { botIds }));
    } catch (cause) {
      setError(describeError(cause, "Could not change the members."));
    }
  }

  return {
    candidates,
    error,
    canRemove: group.botIds.length > minimumGroupMembers,
    canAdd: group.botIds.length < maximumGroupMembers && candidates.length > 0,
    add: (botId: string) => void save([...group.botIds, botId]),
    remove: (botId: string) => void save(group.botIds.filter((id) => id !== botId)),
  };
}
