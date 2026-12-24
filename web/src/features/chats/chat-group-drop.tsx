import { useDroppable } from "@dnd-kit/core";
import type { ReactNode } from "react";

export function ChatGroupDrop({ groupId, children }: { groupId: string; children: ReactNode }) {
  const drop = useDroppable({ id: groupId });
  return (
    <div ref={drop.setNodeRef} className="flex flex-col gap-0.5 rounded-lg">
      {children}
    </div>
  );
}
