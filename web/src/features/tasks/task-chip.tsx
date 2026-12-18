import { MessagesSquareIcon } from "lucide-react";
import type { ReactNode } from "react";

import { useTaskChip } from "~/features/tasks/use-task-chip";

export function TaskChip({ taskId, children }: { taskId: string; children: ReactNode }) {
  const { open } = useTaskChip(taskId);
  if (open === null) return <>{children}</>;
  return (
    <button
      type="button"
      onClick={open}
      className="inline cursor-pointer rounded-sm p-0 text-info-foreground outline-none focus-visible:ring-2 focus-visible:ring-ring [&:hover>span]:decoration-info-foreground"
    >
      <MessagesSquareIcon aria-hidden className="me-1 inline-block size-[0.95em] align-[-0.1em]" />
      <span className="underline decoration-info-foreground/40 underline-offset-2">{children}</span>
    </button>
  );
}
