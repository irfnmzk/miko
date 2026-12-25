import { View } from "react-native";

import type { Bot } from "~/api/types";
import { rowBadgeOf } from "~/features/bots/row-badge";

import { BotAvatar } from "@/bots/bot-avatar";
import { BotRowBadge } from "@/bots/bot-row-badge";

export function BotRowAvatar(props: { bot: Bot; recent: boolean; size?: number }) {
  const size = props.size ?? 36;
  const badge = rowBadgeOf({
    running: props.bot.running,
    unread: props.recent,
    needsYou: props.bot.needsYou,
  });
  return (
    <View className="relative shrink-0" style={{ width: size, height: size }}>
      <BotAvatar bot={props.bot} size={size} />
      {badge ? <BotRowBadge badge={badge} /> : null}
    </View>
  );
}
