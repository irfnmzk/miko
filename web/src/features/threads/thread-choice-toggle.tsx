import { ToggleGroup } from "~/components/ui/toggle-group";
import { ToggleGroupItem } from "~/components/ui/toggle-group-item";

export interface ThreadChoice {
  value: number;
  label: string;
}

export function ThreadChoiceToggle({
  label,
  choices,
  value,
  onChange,
}: {
  label: string;
  choices: ThreadChoice[];
  value: number;
  onChange: (value: number) => void;
}) {
  return (
    <ToggleGroup
      aria-label={label}
      value={[String(value)]}
      onValueChange={(values) => {
        const next = choices.find((choice) => String(choice.value) === values[0]);
        if (next !== undefined) onChange(next.value);
      }}
    >
      {choices.map((choice) => (
        <ToggleGroupItem key={choice.value} value={String(choice.value)} size="sm">
          {choice.label}
        </ToggleGroupItem>
      ))}
    </ToggleGroup>
  );
}
