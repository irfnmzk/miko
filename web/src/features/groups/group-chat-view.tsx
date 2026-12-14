import { GroupChat } from "~/features/groups/group-chat";
import { GroupMissingState } from "~/features/groups/group-missing-state";
import { useGroup, useGroupsStore } from "~/state/groups-store";

export function GroupChatView({ groupId }: { groupId: string }) {
  const group = useGroup(groupId);
  const groupsLoaded = useGroupsStore((state) => state.groupsLoaded);
  if (group !== null) return <GroupChat group={group} />;
  return <GroupMissingState loading={!groupsLoaded} />;
}
