import { ToggleGroup } from "~/components/ui/toggle-group";
import { ToggleGroupItem } from "~/components/ui/toggle-group-item";
import { type TaskFilter, taskFilters } from "~/features/tasks/task-list";

export function TaskFilterToggle({
  value,
  onChange,
}: {
  value: TaskFilter;
  onChange: (value: TaskFilter) => void;
}) {
  return (
    <ToggleGroup
      aria-label="Show tasks"
      value={[value]}
      onValueChange={(values) => {
        const next = taskFilters.find((filter) => filter.value === values[0]);
        if (next !== undefined) onChange(next.value);
      }}
    >
      {taskFilters.map((filter) => (
        <ToggleGroupItem key={filter.value} value={filter.value} size="sm">
          {filter.label}
        </ToggleGroupItem>
      ))}
    </ToggleGroup>
  );
}
