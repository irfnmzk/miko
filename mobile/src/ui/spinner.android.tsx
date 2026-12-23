import { Host, LoadingIndicator } from "@expo/ui/jetpack-compose";
import { size } from "@expo/ui/jetpack-compose/modifiers";
import { View } from "react-native";

import { useTokenColor } from "@/ui/use-token-color";

export function Spinner(props: { size?: number; colorClass?: string }) {
  const color = useTokenColor(props.colorClass ?? "text-muted-foreground");
  const diameter = props.size ?? 20;
  return (
    <View
      accessible
      accessibilityRole="progressbar"
      accessibilityState={{ busy: true }}
      className="items-center justify-center"
    >
      <View pointerEvents="none" style={{ width: diameter, height: diameter }}>
        <Host ignoreSafeAreaKeyboardInsets style={{ flex: 1 }}>
          <LoadingIndicator color={color} modifiers={[size(diameter, diameter)]} />
        </Host>
      </View>
    </View>
  );
}
