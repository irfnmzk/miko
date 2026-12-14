import { createFileRoute } from "@tanstack/react-router";

import { GroupChatView } from "~/features/groups/group-chat-view";

export const Route = createFileRoute("/groups/$groupId")({
  component: GroupRoute,
});

function GroupRoute() {
  const { groupId } = Route.useParams();
  return <GroupChatView key={groupId} groupId={groupId} />;
}
