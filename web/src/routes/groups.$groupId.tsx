import { createFileRoute } from "@tanstack/react-router";

import { GroupChatView } from "~/features/groups/group-chat-view";
import { groupChatSearch } from "~/features/threads/thread-search";

export const Route = createFileRoute("/groups/$groupId")({
  validateSearch: groupChatSearch,
  component: GroupRoute,
});

function GroupRoute() {
  const { groupId } = Route.useParams();
  const { bot, thread } = Route.useSearch();
  const openThread =
    bot === undefined || thread === undefined ? null : { botId: bot, threadId: thread };
  return <GroupChatView key={groupId} groupId={groupId} openThread={openThread} />;
}
