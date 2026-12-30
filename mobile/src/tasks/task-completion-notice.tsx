import { useEffect } from "react";
import { View } from "react-native";

import type { Task } from "~/api/types";

import { completionUndoAccessibilityLabel } from "@/tasks/task-completion-actions";
import { AppText } from "@/ui/app-text";
import { Button } from "@/ui/button";

export function TaskCompletionNotice(props: {
  task: Task;
  busy: boolean;
  error: string;
  onUndo: () => void;
  onDismiss: () => void;
}) {
  useEffect(() => {
    const timeout = setTimeout(props.onDismiss, 6_000);
    return () => clearTimeout(timeout);
  }, [props.onDismiss]);

  return (
    <View
      accessibilityLiveRegion="polite"
      className="flex-row items-center justify-between gap-3 rounded-sheet bg-accent px-4 py-2"
    >
      <AppText accessibilityRole="alert" className="shrink text-sm text-foreground">
        {props.error || `Task marked as finished: ${props.task.title}`}
      </AppText>
      <Button
        label="Undo"
        accessibilityLabel={completionUndoAccessibilityLabel(props.task)}
        tone="text"
        busy={props.busy}
        onPress={props.onUndo}
      />
    </View>
  );
}
