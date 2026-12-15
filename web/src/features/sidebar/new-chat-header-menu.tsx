import { Menu } from "@base-ui/react/menu";
import { PlusIcon } from "lucide-react";

import { MenuPopup } from "~/components/ui/menu-popup";
import { SidebarMenuButton } from "~/components/ui/sidebar-menu-button";
import { NewChatMenuItems } from "~/features/sidebar/new-chat-menu-items";

export function NewChatHeaderMenu() {
  return (
    <Menu.Root>
      <Menu.Trigger
        render={<SidebarMenuButton size="icon" type="button" />}
        aria-label="New chat"
        title="New chat"
        className="size-7 shrink-0 max-md:hidden"
      >
        <PlusIcon />
      </Menu.Trigger>
      <MenuPopup align="start" side="bottom">
        <NewChatMenuItems />
      </MenuPopup>
    </Menu.Root>
  );
}
