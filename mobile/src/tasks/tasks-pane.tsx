import { ScrollView, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { tabBarClearance } from "@/home/home-tabs";
import { useNow } from "~/lib/use-now";
import type { TaskListEntry } from "@/tasks/task-list-rows";
import { TaskRow } from "@/tasks/task-row";
import { useAllTasks } from "@/tasks/use-all-tasks";
import { useOpenTask } from "@/tasks/use-open-task";
import { EmptyState } from "@/ui/empty-state";
import { ErrorLine } from "@/ui/error-line";
import { ListSection } from "@/ui/list-section";
import { Spinner } from "@/ui/spinner";

export function TasksPane() {
  const insets = useSafeAreaInsets();
  const tasks = useAllTasks();
  const openTask = useOpenTask();
  const now = useNow(60_000);
  const empty = tasks.open.length === 0 && tasks.settled.length === 0;

  function rows(entries: TaskListEntry[]) {
    return entries.map((entry) => (
      <TaskRow
        key={entry.key}
        task={entry.task}
        bot={entry.bot}
        place={entry.place}
        now={now}
        onPress={() => openTask(entry.server, entry.task)}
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
      <ErrorLine message={tasks.error} />
      {empty ? (
        <EmptyState
          title="No tasks yet"
          detail="Ask a bot for something bigger and it keeps track of it here."
        />
      ) : null}
      {tasks.open.length > 0 ? <ListSection title="Open">{rows(tasks.open)}</ListSection> : null}
      {tasks.settled.length > 0 ? (
        <ListSection title="Done">{rows(tasks.settled)}</ListSection>
      ) : null}
    </ScrollView>
  );
}
