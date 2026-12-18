import { ArrowLeftIcon } from "lucide-react";

import type { Bot, Task } from "~/api/types";
import { Button } from "~/components/ui/button";
import { ThreadPaneMenu } from "~/features/threads/thread-pane-menu";
import { ThreadPaneNotes } from "~/features/threads/thread-pane-notes";
import { ThreadPaneSubtitle } from "~/features/threads/thread-pane-subtitle";
import { useNotesToggle } from "~/features/threads/use-notes-toggle";

export function ThreadPaneHeader({
  bot,
  task,
  onClose,
}: {
  bot: Bot;
  task: Task;
  onClose: () => void;
}) {
  const notes = useNotesToggle(task.notes);

  return (
    <header
      data-chat-header
      className="flex shrink-0 flex-col gap-1 border-b border-border bg-background pt-[var(--workspace-controls-top)] pr-3 pb-3 pl-4"
    >
      <div className="flex min-h-[calc(var(--workspace-topbar-height)-var(--workspace-controls-top))] items-center gap-2">
        <Button
          size="icon-sm"
          variant="ghost"
          aria-label="Close task"
          title="Close task"
          className="-ml-2 shrink-0 [-webkit-app-region:no-drag]"
          onClick={onClose}
        >
          <ArrowLeftIcon />
        </Button>
        <h2 className="min-w-0 flex-1 truncate text-heading text-foreground" dir="auto">
          {task.title}
        </h2>
        <ThreadPaneMenu bot={bot} task={task} />
      </div>
      <ThreadPaneSubtitle
        bot={bot}
        task={task}
        notesOpen={notes.open}
        onToggleNotes={notes.toggle}
      />
      {notes.open ? <ThreadPaneNotes notes={task.notes} /> : null}
    </header>
  );
}
