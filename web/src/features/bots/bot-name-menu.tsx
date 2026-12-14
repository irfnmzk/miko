import { Menu } from "@base-ui/react/menu";
import { ChevronDownIcon, SettingsIcon } from "lucide-react";

import type { Bot } from "~/api/types";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { MenuSeparator } from "~/components/ui/menu-separator";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { BotMenuItems } from "~/features/bots/bot-menu-items";
import { openBotSettingsDialog } from "~/state/bot-dialogs-store";

export function BotNameMenu({ bot }: { bot: Bot }) {
  return (
    <Menu.Root>
      <Menu.Trigger
        aria-label={`${bot.name} menu`}
        className="pointer-events-auto flex max-w-full min-w-0 cursor-pointer items-center gap-2.5 rounded-lg py-1.5 pr-2 pl-1.5 outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring data-popup-open:bg-accent"
      >
        <BotAvatar bot={bot} className="size-7" />
        <h2 className="min-w-0 truncate text-base font-semibold text-foreground" dir="auto">
          {bot.name}
        </h2>
        <ChevronDownIcon className="size-4 shrink-0 text-muted-foreground" />
      </Menu.Trigger>
      <MenuPopup align="center">
        <MenuItem onClick={() => openBotSettingsDialog(bot.id)}>
          <SettingsIcon />
          Settings
        </MenuItem>
        <MenuSeparator />
        <BotMenuItems bot={bot} />
      </MenuPopup>
    </Menu.Root>
  );
}
