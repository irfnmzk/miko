import { useCallback, useState } from "react";
import { ScrollView, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import type { Task } from "~/api/types";
import { useNow } from "~/lib/use-now";

import { tabBarClearance } from "@/home/home-tabs";
import { taskFilterGroups, taskFilterLabel, type TaskFilter } from "@/tasks/task-filter";
import { TaskFilterControl } from "@/tasks/task-filter-control";
import type { TaskListEntry } from "@/tasks/task-list-rows";
import { TaskCompletionNotice } from "@/tasks/task-completion-notice";
import { TaskRow } from "@/tasks/task-row";
import { useAllTasks } from "@/tasks/use-all-tasks";
import { useOpenTask } from "@/tasks/use-open-task";
import { useTaskCompletion } from "@/tasks/use-task-completion";
import { EmptyState } from "@/ui/empty-state";
import { ErrorLine } from "@/ui/error-line";
import { ListSection } from "@/ui/list-section";
import { Spinner } from "@/ui/spinner";

interface CompletedTask {
  server: string;
  task: Task;
}

export function TasksPane() {
  const insets = useSafeAreaInsets();
  const tasks = useAllTasks();
  const openTask = useOpenTask();
  const completion = useTaskCompletion();
  const [filter, setFilter] = useState<TaskFilter>("open");
  const [completedTask, setCompletedTask] = useState<CompletedTask | null>(null);
  const now = useNow(60_000);
  const empty = tasks.open.length === 0 && tasks.settled.length === 0;
  const groups = taskFilterGroups({ open: tasks.open, settled: tasks.settled }, filter);
  const dismissCompletion = useCallback(() => setCompletedTask(null), []);

  async function markDone(server: string, task: Task) {
    if (await completion.markDone(server, task)) setCompletedTask({ server, task });
  }

  async function markNotDone(server: string, task: Task) {
    if (await completion.markNotDone(server, task)) dismissCompletion();
  }

  function rows(entries: TaskListEntry[]) {
    return entries.map((entry) => (
      <TaskRow
        key={entry.key}
        task={entry.task}
        bot={entry.bot}
        place={entry.place}
        now={now}
        onPress={() => openTask(entry.server, entry.task)}
        onMarkDone={(task) => void markDone(entry.server, task)}
        onMarkNotDone={(task) => void markNotDone(entry.server, task)}
        actionBusy={completion.isBusy(entry.server, entry.task)}
      />
    ));
  }

  if (empty && tasks.loading) {
    return (
      <View className="flex-1 items-center justify-center">
        <Spinner />
      </View>
    );
  }

  return (
    <ScrollView
      contentContainerClassName="gap-6 px-4 pt-6"
      contentContainerStyle={{ paddingBottom: tabBarClearance(insets.bottom) }}
    >
      <TaskFilterControl value={filter} onChange={setFilter} />
      <ErrorLine message={tasks.error || completion.error} />
      {completedTask ? (
        <TaskCompletionNotice
          task={completedTask.task}
          busy={completion.isBusy(completedTask.server, completedTask.task)}
          error={completion.error}
          onUndo={() => void markNotDone(completedTask.server, completedTask.task)}
          onDismiss={dismissCompletion}
        />
      ) : null}
      {empty ? (
        <EmptyState
          title="No tasks yet"
          detail="Ask a bot for something bigger and it keeps track of it here."
        />
      ) : null}
      {!empty && groups.length === 0 ? (
        <EmptyState
          title={`No ${taskFilterLabel(filter)} tasks`}
          detail="Choose another filter to see different tasks."
        />
      ) : null}
      {groups.map((group) => (
        <ListSection key={group.title} title={group.title}>
          {rows(group.entries)}
        </ListSection>
      ))}
    </ScrollView>
  );
}
