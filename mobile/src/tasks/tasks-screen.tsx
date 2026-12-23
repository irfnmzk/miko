import { type RouteProp, useNavigation, useRoute } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { useMemo } from "react";
import { ScrollView, View } from "react-native";

import type { Task } from "~/api/types";
import { openTasks, settledTasks } from "~/features/tasks/task-state";

import type { Routes } from "@/navigation/routes";
import { useNow } from "~/lib/use-now";
import { useLive } from "@/live/use-live";
import { TaskRow } from "@/tasks/task-row";
import { useOpenTask } from "@/tasks/use-open-task";
import { useTasks } from "@/tasks/use-tasks";
import { EmptyState } from "@/ui/empty-state";
import { ErrorLine } from "@/ui/error-line";
import { ListSection } from "@/ui/list-section";
import { AppText } from "@/ui/app-text";
import { ScreenFrame } from "@/ui/screen-frame";
import { ServerProvider } from "@/workspaces/server-context";
import { Spinner } from "@/ui/spinner";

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
  const bot = useLive((live) => live.bots.find((known) => known.id === params.botId));
  const now = useNow(60_000);
  const open = useMemo(() => openTasks(tasks.tasks), [tasks.tasks]);
  const settled = useMemo(() => settledTasks(tasks.tasks), [tasks.tasks]);

  function rows(list: Task[]) {
    return list.map((task) => (
      <TaskRow
        key={task.id}
        task={task}
        bot={bot}
        place=""
        now={now}
        onPress={() => openTask(params.server, task)}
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
      <ErrorLine message={tasks.error} />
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
