import { Pressable, View } from "react-native";

import type { Bot, Task } from "~/api/types";
import { TaskNeedsYou, TaskReview } from "~/api/types";
import { statusLookOf } from "~/features/tasks/status-look";
import { taskDetailLine } from "~/features/tasks/task-groups";
import { taskStateLabel } from "~/features/tasks/task-state";
import { shortAgo } from "~/lib/short-ago";

import { BotAvatar } from "@/bots/bot-avatar";
import { taskCompletionAction } from "@/tasks/task-completion-actions";
import { TaskOverflowMenu } from "@/tasks/task-overflow-menu";
import { TaskCompletionButton } from "@/tasks/task-completion-button";
import { StatusSlime } from "@/tasks/status-slime";
import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { useTokenColor } from "@/ui/use-token-color";

const stateTextClasses: Record<string, string> = {
  [TaskNeedsYou]: "text-status-needs",
  [TaskReview]: "text-status-ready",
};

export function TaskRow(props: {
  task: Task;
  bot: Bot | undefined;
  place: string;
  now: number;
  onPress: () => void;
  onMarkDone: (task: Task) => void;
  onMarkNotDone: (task: Task) => void;
  onOpenThread?: (task: Task) => void;
  showOverflowActions?: boolean;
  actionBusy: boolean;
}) {
  const { task } = props;
  const ripple = useTokenColor("bg-accent");
  const state = taskStateLabel(task);
  const detail = taskDetailLine(task);
  const line = [props.place, detail].filter(Boolean).join(" · ");
  const action = taskCompletionAction(task);
  return (
    <View className="flex-row items-center gap-1 px-2 py-1">
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={[task.title, state, line].filter(Boolean).join(", ")}
        onPress={props.onPress}
        android_ripple={{ color: ripple }}
        className="min-h-18 min-w-0 flex-1 flex-row items-center gap-3 px-2 py-2"
      >
        {props.bot ? <BotAvatar bot={props.bot} size={36} /> : null}
        <View className="min-w-0 flex-1 gap-1">
          <View className="flex-row items-baseline gap-2">
            <AppText numberOfLines={1} className="min-w-0 flex-1 text-heading">
              {task.title}
            </AppText>
            <AppText className="text-xs text-muted-foreground">
              {shortAgo(task.updatedAt, props.now)}
            </AppText>
          </View>
          <View className="flex-row items-center gap-1.5">
            <StatusSlime look={statusLookOf(task)} width={20} cutoutClass="bg-grouped-card" />
            <AppText numberOfLines={1} className="shrink text-sm text-muted-foreground">
              <AppText
                className={cn("text-sm", stateTextClasses[task.state] ?? "text-muted-foreground")}
              >
                {state}
              </AppText>
              {line ? ` · ${line}` : ""}
            </AppText>
          </View>
        </View>
      </Pressable>
      {props.showOverflowActions ? (
        <TaskOverflowMenu
          task={task}
          busy={props.actionBusy}
          onOpenThread={props.onOpenThread ?? props.onPress}
          onMarkDone={props.onMarkDone}
          onMarkNotDone={props.onMarkNotDone}
        />
      ) : action === null ? null : (
        <TaskCompletionButton
          task={task}
          action={action}
          busy={props.actionBusy}
          onMarkDone={props.onMarkDone}
          onMarkNotDone={props.onMarkNotDone}
        />
      )}
    </View>
  );
}
