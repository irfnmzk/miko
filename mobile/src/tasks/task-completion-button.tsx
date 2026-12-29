import type { Task } from "~/api/types";

import type { TaskCompletionAction } from "@/tasks/task-completion-actions";
import { Button } from "@/ui/button";

export function TaskCompletionButton(props: {
  task: Task;
  action: TaskCompletionAction;
  busy: boolean;
  onMarkDone: (task: Task) => void;
  onMarkNotDone: (task: Task) => void;
}) {
  const markingDone = props.action === "done";
  const label = markingDone ? "Mark as finished" : "Reopen task";
  const accessibilityLabel = `${label}: ${props.task.title}`;
  return (
    <Button
      label={label}
      accessibilityLabel={accessibilityLabel}
      tone="primary"
      busy={props.busy}
      onPress={() => {
        if (markingDone) props.onMarkDone(props.task);
        else props.onMarkNotDone(props.task);
      }}
    />
  );
}
