import { Menu } from "@base-ui/react/menu";
import { EllipsisIcon } from "lucide-react";

import type { Bot } from "~/api/types";
import { Button } from "~/components/ui/button";
import { MenuPopup } from "~/components/ui/menu-popup";
import { BotMenuItems } from "~/features/bots/bot-menu-items";

export function BotRowMenu({ bot }: { bot: Bot }) {
  return (
    <Menu.Root>
      <Menu.Trigger
        render={<Button size="icon-xs" variant="ghost-muted" />}
        aria-label={`More actions for ${bot.name}`}
        className="absolute top-1/2 right-1.5 z-20 -translate-y-1/2 opacity-0 transition-opacity group-hover/bot-row:opacity-100 focus-visible:opacity-100 data-popup-open:opacity-100 pointer-coarse:opacity-100 max-md:hidden"
      >
        <EllipsisIcon />
      </Menu.Trigger>
      <MenuPopup align="start">
        <BotMenuItems bot={bot} />
      </MenuPopup>
    </Menu.Root>
  );
}
