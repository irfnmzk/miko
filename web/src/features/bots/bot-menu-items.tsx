import { EyeIcon, EyeOffIcon, PencilIcon, PinIcon, PinOffIcon, Trash2Icon } from "lucide-react";

import type { Bot } from "~/api/types";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuSeparator } from "~/components/ui/menu-separator";
import { toggleHidden, togglePinned } from "~/features/bots/bot-updates";
import { openDeleteBotDialog, openRenameBotDialog } from "~/state/bot-dialogs-store";

export function BotMenuItems({ bot }: { bot: Bot }) {
  return (
    <>
      <MenuItem onClick={() => openRenameBotDialog(bot)}>
        <PencilIcon />
        Rename
      </MenuItem>
      <MenuItem onClick={() => togglePinned(bot)}>
        {bot.pinned ? <PinOffIcon /> : <PinIcon />}
        {bot.pinned ? "Unpin" : "Pin"}
      </MenuItem>
      <MenuItem onClick={() => toggleHidden(bot)}>
        {bot.hidden ? <EyeIcon /> : <EyeOffIcon />}
        {bot.hidden ? "Show in sidebar" : "Hide from sidebar"}
      </MenuItem>
      <MenuSeparator />
      <MenuItem variant="destructive" onClick={() => openDeleteBotDialog(bot)}>
        <Trash2Icon />
        Delete
      </MenuItem>
    </>
  );
}
