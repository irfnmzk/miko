import type { Bot } from "~/api/types";
import { moodOfBot } from "~/features/bots/mascot-mood";
import { toMascot } from "~/features/bots/mascot-parts";

import { MascotArt } from "@/bots/mascot-art";

export function BotAvatar(props: { bot: Bot; size?: number }) {
  return (
    <MascotArt
      mascot={toMascot(props.bot.picture)}
      mood={moodOfBot(props.bot)}
      size={props.size ?? 36}
    />
  );
}
