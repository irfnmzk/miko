import type { ReactNode } from "react";

import { useTaskChip } from "~/features/tasks/use-task-chip";

export function TaskChip({ taskId, children }: { taskId: string; children: ReactNode }) {
  const { open } = useTaskChip(taskId);
  if (open === null) return <>{children}</>;
  return (
    <button
      type="button"
      onClick={open}
      className="inline cursor-pointer rounded-sm p-0 text-info-foreground underline decoration-info-foreground/40 underline-offset-2 outline-none hover:decoration-info-foreground focus-visible:ring-2 focus-visible:ring-ring"
    >
      {children}
    </button>
  );
}
