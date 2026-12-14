import { Menu } from "@base-ui/react/menu";
import { BotIcon, PlusIcon, UsersIcon } from "lucide-react";

import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { openCreateBotDialog } from "~/state/bot-dialogs-store";
import { openCreateGroupDialog } from "~/state/group-dialogs-store";

export function NewChatButton() {
  return (
    <Menu.Root>
      <Menu.Trigger
        aria-label="New chat"
        className="flex size-10 cursor-pointer items-center justify-center rounded-full text-sidebar-foreground outline-none hover:bg-sidebar-row-hover focus-visible:ring-2 focus-visible:ring-ring active:bg-sidebar-row-hover"
      >
        <PlusIcon className="size-5" />
      </Menu.Trigger>
      <MenuPopup align="end" side="bottom">
        <MenuItem onClick={openCreateBotDialog}>
          <BotIcon />
          New bot
        </MenuItem>
        <MenuItem onClick={openCreateGroupDialog}>
          <UsersIcon />
          New group
        </MenuItem>
      </MenuPopup>
    </Menu.Root>
  );
}
