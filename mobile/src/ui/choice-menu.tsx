import { Alert, Pressable } from "react-native";

import type { ChoiceMenuProps } from "@/ui/choice-menu-props";
import { ChoiceMenuRow } from "@/ui/choice-menu-row";

export function ChoiceMenu(props: ChoiceMenuProps) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={`${props.label}, ${props.value}`}
      onPress={() =>
        Alert.alert(props.label, undefined, [
          ...props.choices.map((choice) => ({
            text: choice.selected ? `✓ ${choice.label}` : choice.label,
            onPress: () => props.onChoose(choice.id),
          })),
          { text: "Cancel", style: "cancel" as const },
        ])
      }
    >
      <ChoiceMenuRow label={props.label} value={props.value} isLast={props.isLast} />
    </Pressable>
  );
}
