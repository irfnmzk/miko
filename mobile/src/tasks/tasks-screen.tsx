import { type RouteProp, useNavigation, useRoute } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { useCallback, useMemo, useState } from "react";
import { ScrollView, View } from "react-native";

import type { Task } from "~/api/types";
import { openTasks, settledTasks } from "~/features/tasks/task-state";

import type { Routes } from "@/navigation/routes";
import { useNow } from "~/lib/use-now";
import { useLive } from "@/live/use-live";
import { TaskCompletionNotice } from "@/tasks/task-completion-notice";
import { TaskRow } from "@/tasks/task-row";
import { useOpenTask } from "@/tasks/use-open-task";
import { useTaskCompletion } from "@/tasks/use-task-completion";
import { useTasks } from "@/tasks/use-tasks";
import { EmptyState } from "@/ui/empty-state";
import { ErrorLine } from "@/ui/error-line";
import { ListSection } from "@/ui/list-section";
import { AppText } from "@/ui/app-text";
import { ScreenFrame } from "@/ui/screen-frame";
import { Spinner } from "@/ui/spinner";
import { ServerProvider } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes, "Tasks">;

export function TasksScreen() {
  const navigation = useNavigation<Navigation>();
  const { params } = useRoute<RouteProp<Routes, "Tasks">>();
  return (
    <ServerProvider server={params.server}>
      <ScreenFrame title={`${params.name} · Tasks`} onBack={() => navigation.goBack()}>
        <TasksBody />
      </ScreenFrame>
    </ServerProvider>
  );
}

function TasksBody() {
  const { params } = useRoute<RouteProp<Routes, "Tasks">>();
  const tasks = useTasks(params.botId);
  const openTask = useOpenTask();
  const completion = useTaskCompletion();
  const bot = useLive((live) => live.bots.find((known) => known.id === params.botId));
  const [completedTask, setCompletedTask] = useState<Task | null>(null);
  const now = useNow(60_000);
  const open = useMemo(() => openTasks(tasks.tasks), [tasks.tasks]);
  const settled = useMemo(() => settledTasks(tasks.tasks), [tasks.tasks]);
  const dismissCompletion = useCallback(() => setCompletedTask(null), []);

  async function markDone(task: Task) {
    if (await completion.markDone(params.server, task)) setCompletedTask(task);
  }

  async function markNotDone(task: Task) {
    if (await completion.markNotDone(params.server, task)) dismissCompletion();
  }

  function rows(list: Task[]) {
    return list.map((task) => (
      <TaskRow
        key={task.id}
        task={task}
        bot={bot}
        place=""
        now={now}
        onPress={() => openTask(params.server, task)}
        onMarkDone={(known) => void markDone(known)}
        onMarkNotDone={(known) => void markNotDone(known)}
        actionBusy={completion.isBusy(params.server, task)}
      />
    ));
  }

  if (!tasks.loaded && tasks.error === "") {
    return (
      <View className="flex-1 items-center justify-center">
        <Spinner />
      </View>
    );
  }

  return (
    <ScrollView className="flex-1" contentContainerClassName="gap-6 px-4 pt-6 pb-10">
      <ErrorLine message={tasks.error || completion.error} />
      {completedTask ? (
        <TaskCompletionNotice
          task={completedTask}
          busy={completion.isBusy(params.server, completedTask)}
          error={completion.error}
          onUndo={() => void markNotDone(completedTask)}
          onDismiss={dismissCompletion}
        />
      ) : null}
      {tasks.tasks.length === 0 ? (
        <EmptyState
          title="No tasks yet"
          detail="Ask the bot for something bigger and it keeps track of it here."
        />
      ) : null}
      {open.length > 0 ? <ListSection title="Open">{rows(open)}</ListSection> : null}
      {settled.length > 0 ? <ListSection title="Done">{rows(settled)}</ListSection> : null}
      {tasks.tasks.length > 0 ? (
        <AppText className="px-4 text-xs text-muted-foreground">
          Tap a task to open its thread.
        </AppText>
      ) : null}
    </ScrollView>
  );
}
