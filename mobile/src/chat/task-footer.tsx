import { Pressable, View } from "react-native";

import type { ThreadMention } from "~/api/types";
import { TaskBlocked } from "~/api/types";
import { statusLookOf } from "~/features/tasks/status-look";
import { taskLineState } from "~/features/tasks/task-line-state";

import { useLive } from "@/live/use-live";
import { findTaskOfThread } from "@/tasks/find-task";
import { StatusSlime } from "@/tasks/status-slime";
import { stateTextClass } from "@/tasks/task-state-text";
import { useBotTasksLoaded } from "@/tasks/use-bot-tasks";
import { useOpenTask } from "@/tasks/use-open-task";
import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { useServer } from "@/workspaces/server-context";

function firstLine(text: string): string {
  return (
    text
      .split("\n")
      .find((line) => line.trim() !== "")
      ?.trim() ?? ""
  );
}

export function TaskFooter(props: { thread: ThreadMention }) {
  useBotTasksLoaded(props.thread.botId);
  const task = useLive((live) => findTaskOfThread(live.tasksByBot, props.thread.id));
  const open = useOpenTask();
  const server = useServer();
  if (task === null) return null;
  const state = taskLineState(task, undefined);
  const detail = firstLine(task.state === TaskBlocked ? task.notes : task.summary);
  return (
    <View className="-mt-1 max-w-[85%] flex-row items-start gap-1.5 pl-4">
      <View className="h-3 w-2.5 rounded-bl-md border-b border-l border-border" />
      <Pressable
        accessibilityRole="link"
        accessibilityLabel={[task.title, state.label, detail].filter(Boolean).join(", ")}
        onPress={() => open(server, task)}
        className="min-w-0 shrink flex-row items-center gap-1.5 pt-1"
      >
        <StatusSlime look={statusLookOf(task)} width={19} cutoutClass="bg-sheet" />
        <AppText numberOfLines={1} className="shrink text-xs text-muted-foreground">
          <AppText className={cn("text-xs", stateTextClass(task))}>{state.label}</AppText>
          {detail ? ` · ${detail}` : ""}
        </AppText>
      </Pressable>
    </View>
  );
}
