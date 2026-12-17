import type { Bot, Task } from "~/api/types";
import { ComposerForm } from "~/features/chat/composer-form";
import { DraftThreadHeader } from "~/features/tasks/draft-thread-header";
import { draftPlaceholder, useDraftComposer } from "~/features/tasks/use-draft-composer";

export function DraftThreadColumn({
  bot,
  task,
  onClose,
}: {
  bot: Bot;
  task: Task | null;
  onClose: () => void;
}) {
  const draft = useDraftComposer(bot, task);

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col bg-background" data-chat-column>
      <DraftThreadHeader bot={bot} task={task} onClose={onClose} />
      <div className="flex min-h-0 flex-1 flex-col items-center justify-center gap-2 px-6 text-center">
        <p className="text-sm text-muted-foreground">
          {task === null
            ? "Say what this task is. The thread starts with your first message."
            : "Send a message to start working on this task here."}
        </p>
        {draft.error ? (
          <p role="alert" className="text-xs text-destructive-foreground">
            {draft.error}
          </p>
        ) : null}
      </div>
      <div className="w-full px-3 pb-3">
        <ComposerForm input={draft.input} sessionId={null} placeholder={draftPlaceholder} />
      </div>
    </div>
  );
}
