import { useEffectEvent, useState } from "react";
import { View } from "react-native";
import { Gesture, GestureDetector } from "react-native-gesture-handler";

import type { Bot } from "~/api/types";

import type { MoveAction } from "@/bots/bot-order";
import { BotRow } from "@/bots/bot-row";

const holdMilliseconds = 300;

interface DraggableBotRowProps {
  bot: Bot;
  recent: boolean;
  moves: MoveAction[];
  onPress: () => void;
  onMoveAction: (action: string) => void;
  onDragStart: () => void;
  onDragMove: (translationY: number) => void;
  onDragEnd: (translationY: number, cancelled: boolean) => void;
}

export function DraggableBotRow(props: DraggableBotRowProps) {
  const onStart = useEffectEvent(() => props.onDragStart());
  const onMove = useEffectEvent((translationY: number) => props.onDragMove(translationY));
  const onEnd = useEffectEvent((translationY: number, cancelled: boolean) =>
    props.onDragEnd(translationY, cancelled),
  );
  const [gesture] = useState(() =>
    Gesture.Pan()
      .activateAfterLongPress(holdMilliseconds)
      .shouldCancelWhenOutside(false)
      .runOnJS(true)
      .onStart(() => onStart())
      .onUpdate((event) => onMove(event.translationY))
      .onFinalize((event, success) => onEnd(event.translationY, !success)),
  );
  return (
    <GestureDetector gesture={gesture}>
      <View collapsable={false} className="flex-1">
        <BotRow
          bot={props.bot}
          recent={props.recent}
          onPress={props.onPress}
          moves={props.moves}
          onMoveAction={props.onMoveAction}
        />
      </View>
    </GestureDetector>
  );
}
