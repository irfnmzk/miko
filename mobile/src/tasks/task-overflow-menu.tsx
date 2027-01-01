import { Check, EllipsisVertical, MessageCircle, RotateCcw } from "lucide-react-native";

import type { Task } from "~/api/types";

import { taskOverflowActions } from "@/tasks/task-overflow-actions";
import { MenuButton } from "@/ui/menu-button";
import type { MenuAction } from "@/ui/menu-button-props";

const menuActions: Record<ReturnType<typeof taskOverflowActions>[number], MenuAction> = {
  "open-thread": { id: "open-thread", title: "Open thread", icon: MessageCircle },
  "mark-done": { id: "mark-done", title: "Mark as finished", icon: Check },
  reopen: { id: "reopen", title: "Reopen task", icon: RotateCcw },
};

export function TaskOverflowMenu(props: {
  task: Task;
  busy: boolean;
  onOpenThread: (task: Task) => void;
  onMarkDone: (task: Task) => void;
  onMarkNotDone: (task: Task) => void;
}) {
  const actions = taskOverflowActions(props.task).map((id, index) => {
    const action = menuActions[id];
    return {
      id: action.id,
      title: action.title,
      icon: action.icon,
      separatorBefore: index > 0 && id !== "open-thread",
    };
  });
  const label = `More actions for ${props.task.title}`;

  function select(id: string): void {
    if (id === "open-thread") props.onOpenThread(props.task);
    if (id === "mark-done") props.onMarkDone(props.task);
    if (id === "reopen") props.onMarkNotDone(props.task);
  }

  return (
    <MenuButton
      icon={EllipsisVertical}
      label={label}
      actions={actions}
      disabled={actions.length === 0}
      busy={props.busy}
      size={48}
      onSelect={select}
    />
  );
}
