import { useEffect } from "react";
import { View } from "react-native";
import Animated, {
  ReduceMotion,
  cancelAnimation,
  useAnimatedStyle,
  useSharedValue,
  withRepeat,
  withTiming,
} from "react-native-reanimated";
import Svg, { Circle, Path, Rect } from "react-native-svg";

import type { RowBadge } from "~/features/bots/row-badge";

import { useTokenColor } from "@/ui/use-token-color";

const toneClasses = {
  needs: "text-status-needs",
  ready: "text-status-ready",
  working: "text-status-working",
  blocked: "text-status-blocked",
  done: "text-status-done",
  todo: "text-status-done",
};

function BadgeGlyph(props: { badge: RowBadge["badge"]; ink: string }) {
  const stroke = {
    stroke: props.ink,
    strokeWidth: 12,
    fill: "none",
    strokeLinecap: "round",
  } as const;
  switch (props.badge) {
    case "arc":
      return <Path d="M50 30 a20 20 0 1 1 -20 20" {...stroke} />;
    case "alert":
      return (
        <>
          <Rect x={44} y={24} width={12} height={34} rx={6} fill={props.ink} />
          <Circle cx={50} cy={72} r={7} fill={props.ink} />
        </>
      );
    default:
      return (
        <>
          <Circle cx={29} cy={50} r={8} fill={props.ink} />
          <Circle cx={50} cy={50} r={8} fill={props.ink} />
          <Circle cx={71} cy={50} r={8} fill={props.ink} />
        </>
      );
  }
}

export function BotRowBadge(props: { badge: RowBadge }) {
  const color = useTokenColor(toneClasses[props.badge.tone]);
  const cutout = useTokenColor("bg-background");
  const ink = useTokenColor("text-status-glyph");
  const rotation = useSharedValue(0);
  const style = useAnimatedStyle(() => ({
    transform: [{ rotate: `${rotation.get()}deg` }],
  }));

  useEffect(() => {
    if (props.badge.badge === "arc") {
      rotation.set(
        withRepeat(withTiming(360, { duration: 1800, reduceMotion: ReduceMotion.System }), -1),
      );
    } else {
      rotation.set(0);
    }
    return () => cancelAnimation(rotation);
  }, [props.badge.badge, rotation]);

  return (
    <Animated.View
      accessible
      accessibilityLabel={props.badge.label}
      style={[{ position: "absolute", right: -4, bottom: -4, width: 16, height: 16 }, style]}
    >
      <View pointerEvents="none" style={{ flex: 1 }}>
        <Svg width={16} height={16} viewBox="-6 -6 112 112" accessible={false}>
          <Circle cx={50} cy={50} r={46} fill={color} stroke={cutout} strokeWidth={12} />
          <BadgeGlyph badge={props.badge.badge} ink={ink} />
        </Svg>
      </View>
    </Animated.View>
  );
}
