import { Navigate } from "@tanstack/react-router";

import type { Bot } from "~/api/types";
import { DraftThreadColumn } from "~/features/tasks/draft-thread-column";
import { useTaskDraft } from "~/features/tasks/use-task-draft";
import { ThreadPaneMissing } from "~/features/threads/thread-pane-missing";

export function TaskDraft({
  bot,
  draft,
  onClose,
}: {
  bot: Bot;
  draft: string;
  onClose: () => void;
}) {
  const found = useTaskDraft(bot.id, draft);

  if (found.task?.thread) {
    return (
      <Navigate
        to="/bots/$botId"
        params={{ botId: bot.id }}
        search={{ thread: found.task.thread.id }}
        replace
      />
    );
  }
  if (!found.isNew && found.task === null) {
    return <ThreadPaneMissing loading={!found.loaded} onClose={onClose} />;
  }
  return <DraftThreadColumn key={draft} bot={bot} task={found.task} onClose={onClose} />;
}
