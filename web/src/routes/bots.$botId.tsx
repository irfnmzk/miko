import { createFileRoute } from "@tanstack/react-router";

import { BotChatView } from "~/features/bots/bot-chat-view";

export const Route = createFileRoute("/bots/$botId")({
  component: BotRoute,
});

function BotRoute() {
  const { botId } = Route.useParams();
  return <BotChatView key={botId} botId={botId} />;
}
