import { BotIcon } from "lucide-react";

import { MenuItem } from "~/components/ui/menu-item";
import { startNewBot } from "~/state/new-chat-store";

export function NewChatMenuItems() {
  return (
    <MenuItem onClick={startNewBot}>
      <BotIcon />
      New bot
    </MenuItem>
  );
}
