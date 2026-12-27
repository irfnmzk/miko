import { Pressable, View } from "react-native";

import type { Bot, Task } from "~/api/types";
import { TaskNeedsYou, TaskReview } from "~/api/types";
import { statusLookOf } from "~/features/tasks/status-look";
import { taskDetailLine } from "~/features/tasks/task-groups";
import { taskStateLabel } from "~/features/tasks/task-state";
import { shortAgo } from "~/lib/short-ago";

import { BotAvatar } from "@/bots/bot-avatar";
import { taskCompletionAction } from "@/tasks/task-completion-actions";
import { StatusSlime } from "@/tasks/status-slime";
import { AppText } from "@/ui/app-text";
import { Button } from "@/ui/button";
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
  actionBusy: boolean;
}) {
  const { task } = props;
  const ripple = useTokenColor("bg-accent");
  const state = taskStateLabel(task);
  const detail = taskDetailLine(task);
  const line = [props.place, detail].filter(Boolean).join(" · ");
  const action = taskCompletionAction(task);
  const actionLabel = action === "not-done" ? "Mark as not done" : "Mark as done";
  const accessibilityAction =
    action === "not-done" ? `Mark ${task.title} as not done` : `Mark ${task.title} as done`;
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
      {action === null ? null : (
        <Button
          label={actionLabel}
          accessibilityLabel={accessibilityAction}
          tone={action === "done" ? "secondary" : "text"}
          busy={props.actionBusy}
          onPress={() => {
            if (action === "not-done") props.onMarkNotDone(task);
            else props.onMarkDone(task);
          }}
        />
      )}
    </View>
  );
}
