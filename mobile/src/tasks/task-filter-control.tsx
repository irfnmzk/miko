import { Check } from "lucide-react-native";
import { Pressable, View } from "react-native";

import { taskFilters, type TaskFilter } from "@/tasks/task-filter";
import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { useTokenColor } from "@/ui/use-token-color";

export function TaskFilterControl(props: {
  value: TaskFilter;
  onChange: (filter: TaskFilter) => void;
}) {
  const ripple = useTokenColor("bg-accent");
  const check = useTokenColor("text-primary");
  return (
    <View className="gap-2">
      <AppText
        accessibilityRole="header"
        className="px-4 text-label font-medium text-muted-foreground"
      >
        Show tasks
      </AppText>
      <View
        accessibilityRole="radiogroup"
        accessibilityLabel="Show tasks"
        className="overflow-hidden rounded-sheet bg-grouped-card"
      >
        {taskFilters.map((filter, index) => {
          const selected = props.value === filter.value;
          return (
            <Pressable
              key={filter.value}
              accessibilityRole="radio"
              accessibilityLabel={filter.label}
              accessibilityState={{ selected }}
              onPress={() => props.onChange(filter.value)}
              android_ripple={{ color: ripple }}
              className={cn(
                "min-h-12 flex-row items-center gap-3 px-4 py-2",
                selected && "bg-accent",
                index < taskFilters.length - 1 && "border-b border-border",
              )}
            >
              <AppText className={cn("flex-1 text-heading", selected && "font-medium")}>
                {filter.label}
              </AppText>
              {selected ? <Check size={20} color={check} accessible={false} /> : null}
            </Pressable>
          );
        })}
      </View>
    </View>
  );
}
