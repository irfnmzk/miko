import { GroupChat, type OpenGroupThread } from "~/features/groups/group-chat";
import { GroupMissingState } from "~/features/groups/group-missing-state";
import { useGroup, useGroupsStore } from "~/state/groups-store";

export function GroupChatView({
  groupId,
  openThread,
}: {
  groupId: string;
  openThread: OpenGroupThread | null;
}) {
  const group = useGroup(groupId);
  const groupsLoaded = useGroupsStore((state) => state.groupsLoaded);
  if (group !== null) return <GroupChat group={group} openThread={openThread} />;
  return <GroupMissingState loading={!groupsLoaded} />;
}
