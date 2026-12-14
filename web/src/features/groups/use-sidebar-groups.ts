import { useParams } from "@tanstack/react-router";

import { groupIsBusy, matchesQuery, membersOf } from "~/features/groups/group-members";
import { groupPreview } from "~/features/groups/group-preview";
import { useBotsStore } from "~/state/bots-store";
import { useGroupsStore } from "~/state/groups-store";

export function useSidebarGroups(query: string) {
  const groups = useGroupsStore((state) => state.groups);
  const bots = useBotsStore((state) => state.bots);
  const params = useParams({ strict: false });
  const activeGroupId = params.groupId ?? null;

  return groups
    .filter((group) => matchesQuery(group, query))
    .map((group) => ({
      group,
      members: membersOf(group, bots),
      busy: groupIsBusy(group, bots),
      preview: groupPreview(group, bots),
      isActive: group.id === activeGroupId,
    }));
}
