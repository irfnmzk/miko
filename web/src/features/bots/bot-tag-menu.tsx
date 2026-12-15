import { Menu } from "@base-ui/react/menu";
import { CheckIcon, TagIcon } from "lucide-react";

import type { Bot } from "~/api/types";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { MenuSeparator } from "~/components/ui/menu-separator";
import { MenuSubmenuTrigger } from "~/components/ui/menu-submenu-trigger";
import { setBotTag } from "~/features/chats/chat-actions";
import { tagsInUse } from "~/features/chats/chat-list";
import { useBotsStore } from "~/state/bots-store";
import { openBotSettingsDialog } from "~/state/bot-dialogs-store";

function isCurrentTag(bot: Bot, tag: string): boolean {
  return bot.label.trim().toLowerCase() === tag.toLowerCase();
}

export function BotTagMenu({ bot }: { bot: Bot }) {
  const bots = useBotsStore((state) => state.bots);
  const tags = tagsInUse(bots);

  return (
    <Menu.SubmenuRoot>
      <MenuSubmenuTrigger>
        <TagIcon />
        Tag
      </MenuSubmenuTrigger>
      <MenuPopup side="inline-end" align="start" sideOffset={0}>
        {tags.map((tag) => (
          <MenuItem key={tag} onClick={() => setBotTag(bot.id, tag)}>
            <span className="min-w-0 flex-1 truncate">{tag}</span>
            {isCurrentTag(bot, tag) ? <CheckIcon /> : null}
          </MenuItem>
        ))}
        {tags.length > 0 ? <MenuSeparator /> : null}
        <MenuItem onClick={() => openBotSettingsDialog(bot.id)}>New tag…</MenuItem>
        {bot.label.trim() !== "" ? (
          <MenuItem onClick={() => setBotTag(bot.id, "")}>No tag</MenuItem>
        ) : null}
      </MenuPopup>
    </Menu.SubmenuRoot>
  );
}
