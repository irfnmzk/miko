import { XIcon } from "lucide-react";

import type { Bot, Task } from "~/api/types";
import { Button } from "~/components/ui/button";
import { ThreadPaneNotes } from "~/features/threads/thread-pane-notes";
import { ThreadPaneSubtitle } from "~/features/threads/thread-pane-subtitle";

export function DraftThreadHeader({
  bot,
  task,
  onClose,
}: {
  bot: Bot;
  task: Task | null;
  onClose: () => void;
}) {
  return (
    <header
      data-chat-header
      className="flex shrink-0 flex-col gap-1 border-b border-border bg-background pt-[var(--workspace-controls-top)] pr-3 pb-3 pl-4"
    >
      <div className="flex min-h-[calc(var(--workspace-topbar-height)-var(--workspace-controls-top))] items-center gap-2">
        <h2 className="min-w-0 flex-1 truncate text-heading text-foreground" dir="auto">
          {task?.title ?? "New task"}
        </h2>
        <Button
          size="icon-sm"
          variant="ghost"
          aria-label="Close"
          title="Close"
          className="shrink-0 [-webkit-app-region:no-drag]"
          onClick={onClose}
        >
          <XIcon />
        </Button>
      </div>
      {task === null ? (
        <p className="text-xs text-muted-foreground">{`A new task for ${bot.name}`}</p>
      ) : (
        <>
          <ThreadPaneSubtitle bot={bot} task={task} />
          <ThreadPaneNotes notes={task.notes} />
        </>
      )}
    </header>
  );
}
