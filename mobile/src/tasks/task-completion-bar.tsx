import { useCallback, useState } from "react";
import { View } from "react-native";

import { taskStateLabel } from "~/features/tasks/task-state";
import type { Task } from "~/api/types";

import { TaskCompletionNotice } from "@/tasks/task-completion-notice";
import { taskCompletionAction } from "@/tasks/task-completion-actions";
import { useTaskCompletion } from "@/tasks/use-task-completion";
import { AppText } from "@/ui/app-text";
import { Button } from "@/ui/button";
import { ErrorLine } from "@/ui/error-line";

export function TaskCompletionBar(props: { server: string; task: Task | undefined }) {
  const completion = useTaskCompletion();
  const [completed, setCompleted] = useState(false);
  const dismissCompletion = useCallback(() => setCompleted(false), []);
  const task = props.task;

  if (task === undefined) return null;

  async function markDone(known: Task) {
    if (await completion.markDone(props.server, known)) setCompleted(true);
  }

  async function markNotDone(known: Task) {
    if (await completion.markNotDone(props.server, known)) dismissCompletion();
  }

  const action = taskCompletionAction(task);
  if (action === null) return null;

  if (completed && action === "not-done") {
    return (
      <TaskCompletionNotice
        task={task}
        busy={completion.isBusy(props.server, task)}
        error={completion.error}
        onUndo={() => void markNotDone(task)}
        onDismiss={dismissCompletion}
      />
    );
  }

  const label = action === "not-done" ? "Mark as not done" : "Mark as done";
  const accessibilityLabel =
    action === "not-done" ? `Mark ${task.title} as not done` : `Mark ${task.title} as done`;
  return (
    <View className="gap-2 border-t border-border bg-sheet px-4 py-2">
      <ErrorLine message={completion.error} />
      <View className="flex-row items-center justify-between gap-3">
        <AppText className="shrink text-sm text-muted-foreground">
          {action === "not-done" ? "Done" : taskStateLabel(task)}
        </AppText>
        <Button
          label={label}
          accessibilityLabel={accessibilityLabel}
          tone={action === "done" ? "secondary" : "text"}
          busy={completion.isBusy(props.server, task)}
          onPress={() => {
            if (action === "not-done") void markNotDone(task);
            else void markDone(task);
          }}
        />
      </View>
    </View>
  );
}
