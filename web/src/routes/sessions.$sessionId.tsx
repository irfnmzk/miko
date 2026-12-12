import { createFileRoute } from "@tanstack/react-router";

import { ChatView } from "~/features/chat/chat-view";

export const Route = createFileRoute("/sessions/$sessionId")({
  component: SessionRoute,
});

function SessionRoute() {
  const { sessionId } = Route.useParams();
  return <ChatView sessionId={sessionId} />;
}
