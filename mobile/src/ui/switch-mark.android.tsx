import { Host, Switch } from "@expo/ui/jetpack-compose";
import { View } from "react-native";

import { useTokenColor } from "@/ui/use-token-color";

export function SwitchMark(props: { on: boolean; disabled?: boolean }) {
  const track = useTokenColor("bg-primary");
  const thumb = useTokenColor("text-primary-foreground");
  return (
    <View
      pointerEvents="none"
      importantForAccessibility="no-hide-descendants"
      style={{ width: 52, height: 32, opacity: props.disabled ? 0.64 : 1 }}
    >
      <Host ignoreSafeAreaKeyboardInsets style={{ flex: 1 }}>
        <Switch
          value={props.on}
          enabled={!props.disabled}
          colors={{
            checkedTrackColor: track,
            checkedThumbColor: thumb,
            checkedBorderColor: track,
            disabledCheckedTrackColor: track,
            disabledCheckedThumbColor: thumb,
            disabledCheckedBorderColor: track,
          }}
        />
      </Host>
    </View>
  );
}
