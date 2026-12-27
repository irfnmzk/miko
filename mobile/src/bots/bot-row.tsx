import { Pressable, View } from "react-native";

import type { Bot } from "~/api/types";

import { BotRowAvatar } from "@/bots/bot-row-avatar";
import type { MoveAction } from "@/bots/bot-order";
import { botLine } from "@/bots/bot-status";
import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { useTokenColor } from "@/ui/use-token-color";

interface BotRowProps {
  bot: Bot;
  recent?: boolean;
  onPress?: () => void;
  moves?: MoveAction[];
  onMoveAction?: (action: string) => void;
}

export function BotRow(props: BotRowProps) {
  const ripple = useTokenColor("bg-accent");
  const recent = props.recent ?? false;
  const line = botLine(props.bot);
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={[props.bot.name, recent ? "New reply" : "", line]
        .filter(Boolean)
        .join(", ")}
      accessibilityActions={props.moves}
      onAccessibilityAction={({ nativeEvent }) => props.onMoveAction?.(nativeEvent.actionName)}
      onPress={props.onPress}
      android_ripple={{ color: ripple }}
      className="flex-row items-center gap-3 px-4 py-3"
    >
      <BotRowAvatar bot={props.bot} recent={recent} />
      <View className="min-w-0 flex-1 gap-0.5">
        <View className="flex-row items-center gap-2">
          <AppText
            numberOfLines={1}
            className={cn("shrink text-heading", recent ? "font-semibold" : "font-medium")}
          >
            {props.bot.name}
          </AppText>
        </View>
        {line ? (
          <AppText
            numberOfLines={1}
            className={cn("text-sm", recent ? "text-foreground" : "text-muted-foreground")}
          >
            {line}
          </AppText>
        ) : null}
      </View>
    </Pressable>
  );
}
