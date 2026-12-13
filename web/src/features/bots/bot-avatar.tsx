import type { Bot } from "~/api/types";
import { BotPicture } from "~/features/bots/bot-picture";
import { botPictureColor } from "~/features/bots/bot-picture-options";

export function BotAvatar({ bot, className }: { bot: Bot; className?: string }) {
  return (
    <BotPicture
      name={bot.name}
      shape={bot.pictureShape}
      color={botPictureColor(bot)}
      className={className}
    />
  );
}
