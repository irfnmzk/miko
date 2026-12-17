import { createFileRoute } from "@tanstack/react-router";

import { BotChatView } from "~/features/bots/bot-chat-view";
import { botChatSearch } from "~/features/threads/thread-search";

export const Route = createFileRoute("/bots/$botId")({
  validateSearch: botChatSearch,
  component: BotRoute,
});

function BotRoute() {
  const { botId } = Route.useParams();
  const { thread, draft } = Route.useSearch();
  return <BotChatView key={botId} botId={botId} threadId={thread ?? null} draft={draft ?? null} />;
}
