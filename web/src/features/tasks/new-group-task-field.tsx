import { PlusIcon } from "lucide-react";

import { useNewGroupTask } from "~/features/tasks/use-new-group-task";

export function NewGroupTaskField({ groupId }: { groupId: string }) {
  const task = useNewGroupTask(groupId);

  return (
    <form
      className="flex flex-col gap-1"
      onSubmit={(event) => {
        event.preventDefault();
        void task.add();
      }}
    >
      <label className="flex items-center gap-2 rounded-md border border-border px-2 py-1.5 focus-within:ring-2 focus-within:ring-ring">
        <PlusIcon aria-hidden className="size-3.5 shrink-0 text-muted-foreground" />
        <input
          value={task.title}
          onChange={(event) => task.setTitle(event.target.value)}
          disabled={task.busy}
          placeholder="Add a task for this group"
          aria-label="New group task"
          className="min-w-0 flex-1 bg-transparent text-sm text-foreground outline-none placeholder:text-muted-foreground"
        />
      </label>
      {task.error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {task.error}
        </p>
      ) : null}
    </form>
  );
}
