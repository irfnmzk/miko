import { createFileRoute } from "@tanstack/react-router";

import { threadSearch } from "~/features/threads/thread-search";
import { ThreadChatView } from "~/features/threads/thread-chat-view";

export const Route = createFileRoute("/bots/$botId_/threads/$threadId")({
  validateSearch: threadSearch,
  component: ThreadRoute,
});

function ThreadRoute() {
  const { botId, threadId } = Route.useParams();
  const { full } = Route.useSearch();
  return (
    <ThreadChatView key={threadId} botId={botId} threadId={threadId} fullPage={full === true} />
  );
}
