import type { ReactNode } from "react";
import Animated, { ReduceMotion, useAnimatedStyle, withTiming } from "react-native-reanimated";

const gapTiming = { duration: 160, reduceMotion: ReduceMotion.System };

interface ShiftingRowProps {
  height: number;
  offset: number;
  dragging: boolean;
  lifted: boolean;
  children: ReactNode;
}

export function ShiftingRow(props: ShiftingRowProps) {
  const { height, offset, dragging, lifted } = props;
  const style = useAnimatedStyle(() => ({
    transform: [{ translateY: dragging ? withTiming(offset, gapTiming) : offset }],
    opacity: lifted ? 0 : 1,
  }));
  return <Animated.View style={[{ height }, style]}>{props.children}</Animated.View>;
}
