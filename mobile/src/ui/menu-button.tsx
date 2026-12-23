import { Alert } from "react-native";

import { IconButton } from "@/ui/icon-button";
import type { MenuButtonProps } from "@/ui/menu-button-props";

export function MenuButton(props: MenuButtonProps) {
  return (
    <IconButton
      icon={props.icon}
      label={props.label}
      small
      disabled={props.disabled}
      onPress={() =>
        Alert.alert(props.label, undefined, [
          ...props.actions.map((action) => ({
            text: action.title,
            onPress: () => props.onSelect(action.id),
          })),
          { text: "Cancel", style: "cancel" as const },
        ])
      }
    />
  );
}
