import { createFileRoute } from "@tanstack/react-router";

import { ChatView } from "~/features/chat/chat-view";

export const Route = createFileRoute("/build/$sessionId")({
  component: BuildRoute,
});

function BuildRoute() {
  const { sessionId } = Route.useParams();
  return <ChatView sessionId={sessionId} />;
}
