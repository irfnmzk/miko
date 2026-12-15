import { useNavigate } from "@tanstack/react-router";
import { BotIcon, UsersIcon } from "lucide-react";

import { MenuItem } from "~/components/ui/menu-item";
import { startNewBot } from "~/state/new-chat-store";

export function NewChatMenuItems() {
  const navigate = useNavigate();
  return (
    <>
      <MenuItem onClick={startNewBot}>
        <BotIcon />
        New bot
      </MenuItem>
      <MenuItem onClick={() => void navigate({ to: "/groups/new" })}>
        <UsersIcon />
        New group
      </MenuItem>
    </>
  );
}
