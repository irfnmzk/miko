import { useParams } from "@tanstack/react-router";

import { activeThreads } from "~/features/threads/thread-status";
import { useBotThreads } from "~/features/threads/use-bot-threads";

export function useSidebarThreads(botId: string) {
  const threads = useBotThreads(botId);
  const params = useParams({ strict: false });
  return { threads: activeThreads(threads), activeThreadId: params.threadId ?? null };
}
