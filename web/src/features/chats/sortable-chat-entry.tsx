import { useSortable } from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import type { ReactNode } from "react";

import { cn } from "~/lib/utils";

export function SortableChatEntry({
  botId,
  disabled,
  children,
}: {
  botId: string;
  disabled: boolean;
  children: ReactNode;
}) {
  const sortable = useSortable({ id: botId, disabled });
  return (
    <li
      ref={sortable.setNodeRef}
      style={{
        transform: CSS.Translate.toString(sortable.transform),
        transition: sortable.transition,
      }}
      className={cn("relative list-none", sortable.isDragging && "opacity-40")}
      {...sortable.listeners}
    >
      <ul role="presentation" className="flex flex-col gap-0.5">
        {children}
      </ul>
    </li>
  );
}
