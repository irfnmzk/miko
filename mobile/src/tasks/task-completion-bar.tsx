import { useCallback, useState } from "react";
import { View } from "react-native";

import { taskStateLabel } from "~/features/tasks/task-state";
import type { Task } from "~/api/types";

import { TaskCompletionNotice } from "@/tasks/task-completion-notice";
import { taskCompletionAction } from "@/tasks/task-completion-actions";
import { TaskCompletionButton } from "@/tasks/task-completion-button";
import { useTaskCompletion } from "@/tasks/use-task-completion";
import { AppText } from "@/ui/app-text";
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

  return (
    <View className="gap-2 border-t border-border bg-sheet px-4 py-2">
      <ErrorLine message={completion.error} />
      <View className="flex-row items-center justify-between gap-3">
        <AppText className="shrink text-sm text-muted-foreground">
          {action === "not-done" ? "Done" : taskStateLabel(task)}
        </AppText>
        <TaskCompletionButton
          task={task}
          action={action}
          busy={completion.isBusy(props.server, task)}
          onMarkDone={(known) => void markDone(known)}
          onMarkNotDone={(known) => void markNotDone(known)}
        />
      </View>
    </View>
  );
}
