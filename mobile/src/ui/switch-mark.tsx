import { Switch, View } from "react-native";

import { useTokenColor } from "@/ui/use-token-color";

export function SwitchMark(props: { on: boolean; disabled?: boolean }) {
  const track = useTokenColor("bg-primary");
  return (
    <View pointerEvents="none" importantForAccessibility="no-hide-descendants">
      <Switch value={props.on} disabled={props.disabled} trackColor={{ true: track }} />
    </View>
  );
}
