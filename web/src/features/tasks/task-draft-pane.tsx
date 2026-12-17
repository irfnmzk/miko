import type { Bot } from "~/api/types";
import { TaskDraft } from "~/features/tasks/task-draft";
import { SidePane } from "~/features/threads/side-pane";
import { useCloseThreadPane } from "~/features/threads/use-close-thread-pane";

export function TaskDraftPane({ bot, draft }: { bot: Bot; draft: string }) {
  const close = useCloseThreadPane(bot.id);

  return (
    <SidePane label="New thread">
      <TaskDraft bot={bot} draft={draft} onClose={close} />
    </SidePane>
  );
}
