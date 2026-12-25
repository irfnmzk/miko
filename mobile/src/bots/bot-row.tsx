import { Pressable, View } from "react-native";

import type { Bot } from "~/api/types";

import { BotAvatar } from "@/bots/bot-avatar";
import type { MoveAction } from "@/bots/bot-order";
import { botLine, botStatus } from "@/bots/bot-status";
import { AppText } from "@/ui/app-text";
import { cn } from "@/ui/cn";
import { useTokenColor } from "@/ui/use-token-color";

interface BotRowProps {
  bot: Bot;
  onPress?: () => void;
  moves?: MoveAction[];
  onMoveAction?: (action: string) => void;
}

export function BotRow(props: BotRowProps) {
  const ripple = useTokenColor("bg-accent");
  const status = botStatus(props.bot);
  const line = botLine(props.bot);
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={[props.bot.name, status?.label, line].filter(Boolean).join(", ")}
      accessibilityActions={props.moves}
      onAccessibilityAction={({ nativeEvent }) => props.onMoveAction?.(nativeEvent.actionName)}
      onPress={props.onPress}
      android_ripple={{ color: ripple }}
      className="flex-row items-center gap-3 px-4 py-3"
    >
      <BotAvatar bot={props.bot} />
      <View className="min-w-0 flex-1 gap-0.5">
        <View className="flex-row items-center gap-2">
          <AppText numberOfLines={1} className="shrink text-sm font-semibold">
            {props.bot.name}
          </AppText>
          {status ? (
            <AppText className={cn("text-xs font-medium", status.className)}>
              {status.label}
            </AppText>
          ) : null}
        </View>
        {line ? (
          <AppText numberOfLines={1} className="text-xs text-muted-foreground">
            {line}
          </AppText>
        ) : null}
      </View>
    </Pressable>
  );
}
