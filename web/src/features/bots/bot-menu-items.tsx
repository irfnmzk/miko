import {
  EyeIcon,
  EyeOffIcon,
  MessageSquarePlusIcon,
  PencilIcon,
  PinIcon,
  PinOffIcon,
  Trash2Icon,
} from "lucide-react";

import type { Bot } from "~/api/types";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuSeparator } from "~/components/ui/menu-separator";
import { BotTagMenu } from "~/features/bots/bot-tag-menu";
import { toggleHidden, togglePinned } from "~/features/bots/bot-updates";
import { MoveToSectionMenu } from "~/features/chats/move-to-section-menu";
import { useStartThread } from "~/features/threads/use-start-thread";
import { openDeleteBotDialog, openRenameBotDialog } from "~/state/bot-dialogs-store";

export function BotMenuItems({ bot }: { bot: Bot }) {
  const startThread = useStartThread();

  return (
    <>
      <MenuItem onClick={() => void startThread(bot.id)}>
        <MessageSquarePlusIcon />
        New thread
      </MenuItem>
      <MenuSeparator />
      <MenuItem onClick={() => togglePinned(bot)}>
        {bot.pinned ? <PinOffIcon /> : <PinIcon />}
        {bot.pinned ? "Unpin" : "Pin"}
      </MenuItem>
      {bot.hidden ? null : <MoveToSectionMenu entry={{ kind: "bot", bot }} />}
      <BotTagMenu bot={bot} />
      <MenuSeparator />
      <MenuItem onClick={() => openRenameBotDialog(bot)}>
        <PencilIcon />
        Rename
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
