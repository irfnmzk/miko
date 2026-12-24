import { useDroppable } from "@dnd-kit/core";
import type { ReactNode } from "react";

import { cn } from "~/lib/utils";

export function ChatGroupDrop({ groupId, children }: { groupId: string; children: ReactNode }) {
  const drop = useDroppable({ id: groupId });
  return (
    <div
      ref={drop.setNodeRef}
      className={cn("flex flex-col gap-0.5 rounded-lg", drop.isOver && "bg-sidebar-row-hover")}
    >
      {children}
    </div>
  );
}
