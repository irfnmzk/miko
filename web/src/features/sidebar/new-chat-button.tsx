import { Menu } from "@base-ui/react/menu";
import { PlusIcon } from "lucide-react";

import { MenuPopup } from "~/components/ui/menu-popup";
import { NewChatMenuItems } from "~/features/sidebar/new-chat-menu-items";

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
        <NewChatMenuItems />
      </MenuPopup>
    </Menu.Root>
  );
}
