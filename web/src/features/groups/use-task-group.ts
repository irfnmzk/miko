import type { Task } from "~/api/types";
import { membersOf } from "~/features/groups/group-members";
import { useBotsStore } from "~/state/bots-store";
import { useGroup } from "~/state/groups-store";

export function useTaskGroup(task: Task) {
  const group = useGroup(task.groupId);
  const bots = useBotsStore((state) => state.bots);
  if (task.groupId === "") return null;
  return {
    name: group?.name ?? task.groupName,
    members: group === null ? [] : membersOf(group, bots),
  };
}
