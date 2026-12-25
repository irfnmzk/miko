import { View } from "react-native";
import Animated, { type SharedValue, useAnimatedStyle } from "react-native-reanimated";

import type { Bot } from "~/api/types";

import { BotRow } from "@/bots/bot-row";

export function BotDragPreview(props: { bot: Bot; height: number; top: SharedValue<number> }) {
  const { height, top } = props;
  const style = useAnimatedStyle(() => ({ transform: [{ translateY: top.get() }] }));
  return (
    <Animated.View
      pointerEvents="none"
      importantForAccessibility="no-hide-descendants"
      style={[{ position: "absolute", top: 0, left: 0, right: 0, height }, style]}
    >
      <View className="flex-1 justify-center rounded-2xl border border-border bg-grouped-card">
        <BotRow bot={props.bot} />
      </View>
    </Animated.View>
  );
}
