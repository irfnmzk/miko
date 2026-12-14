import { Menu } from "@base-ui/react/menu";
import { PlusIcon } from "lucide-react";

import type { Bot } from "~/api/types";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { BotAvatar } from "~/features/bots/bot-avatar";

export function AddMemberMenu({
  candidates,
  onAdd,
}: {
  candidates: Bot[];
  onAdd: (botId: string) => void;
}) {
  return (
    <Menu.Root>
      <Menu.Trigger className="-mx-2 flex h-10 w-[calc(100%+1rem)] cursor-pointer items-center gap-2.5 rounded-md px-2 text-sm text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring">
        <span className="flex size-8 items-center justify-center">
          <PlusIcon className="size-4" />
        </span>
        Add bot
      </Menu.Trigger>
      <MenuPopup align="start">
        {candidates.map((bot) => (
          <MenuItem key={bot.id} onClick={() => onAdd(bot.id)}>
            <BotAvatar bot={bot} className="size-5" />
            {bot.name}
          </MenuItem>
        ))}
      </MenuPopup>
    </Menu.Root>
  );
}
