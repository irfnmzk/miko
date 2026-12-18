import type { Task } from "~/api/types";
import { ThreadPaneNotes } from "~/features/threads/thread-pane-notes";
import { ThreadPaneSubtitle } from "~/features/threads/thread-pane-subtitle";
import { useNotesToggle } from "~/features/threads/use-notes-toggle";

export function DraftTaskSubtitle({ task }: { task: Task }) {
  const notes = useNotesToggle(task.notes);

  return (
    <>
      <ThreadPaneSubtitle task={task} notesOpen={notes.open} onToggleNotes={notes.toggle} />
      {notes.open ? <ThreadPaneNotes notes={task.notes} /> : null}
    </>
  );
}
