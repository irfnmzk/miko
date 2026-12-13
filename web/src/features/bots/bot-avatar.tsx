import type { Bot } from "~/api/types";
import { MascotArt } from "~/features/bots/mascot-art";
import { toMascot } from "~/features/bots/mascot-parts";

export function BotAvatar({ bot, className }: { bot: Bot; className?: string }) {
  return <MascotArt mascot={toMascot(bot.picture)} className={className} />;
}
