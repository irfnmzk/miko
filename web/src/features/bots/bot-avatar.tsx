import type { Bot } from "~/api/types";
import { MascotArt } from "~/features/bots/mascot-art";
import type { MascotMood } from "~/features/bots/mascot-mood";
import { toMascot } from "~/features/bots/mascot-parts";

export function BotAvatar({
  bot,
  mood,
  className,
}: {
  bot: Bot;
  mood?: MascotMood;
  className?: string;
}) {
  return <MascotArt mascot={toMascot(bot.picture)} mood={mood} className={className} />;
}
