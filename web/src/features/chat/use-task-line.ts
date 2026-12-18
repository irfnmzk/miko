import type { Item, ThreadMention } from "~/api/types";
import { taskLineState } from "~/features/tasks/task-line-state";
import { useTaskOfThread } from "~/features/tasks/use-task-of-thread";
import { useBot } from "~/state/bots-store";
import { useTaskSeenStore } from "~/state/task-seen-store";

export function useTaskLine(item: Item, thread: ThreadMention) {
  const task = useTaskOfThread(thread.id);
  const bot = useBot(thread.botId);
  const seenAt = useTaskSeenStore((state) => state.seen[thread.id]);
  const inOwnChat = bot !== null && bot.sessionId === item.sessionId;

  return {
    title: task?.title ?? thread.title,
    botName: inOwnChat || bot === null ? null : bot.name,
    state: task === null ? null : taskLineState(task, seenAt),
  };
}
